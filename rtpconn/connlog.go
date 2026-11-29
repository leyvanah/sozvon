package rtpconn

// An anonymous log of connection events, so that a call that kept breaking
// can be explained afterwards.  (Sozvon)
//
// Without it the server says nothing about why a participant dropped out: a
// websocket closed by a page reload counts as a normal close and is not
// logged, and ICE failures are acted upon silently.  Each line here tells
// what happened to whom and when -- and nothing about who that is.
//
// A participant is a short tag, a hash of their client id salted with a value
// drawn when the server starts.  Lines about the same person in one call can
// be put together; lines from different server runs cannot, and nothing leads
// back to a name.  There are no addresses, no usernames and no group names;
// candidate pairs are logged as their type and protocol only.

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"net"
	"strings"
	"time"

	"github.com/gorilla/websocket"
	"github.com/pion/webrtc/v4"

	"github.com/leyvanah/sozvon/group"
)

// LogConnections turns the connection log on.
var LogConnections bool

var connLogSalt = func() []byte {
	b := make([]byte, 16)
	rand.Read(b)
	return b
}()

// connTag returns the anonymous tag for an id.
func connTag(id string) string {
	h := sha256.New()
	h.Write(connLogSalt)
	h.Write([]byte(id))
	return hex.EncodeToString(h.Sum(nil)[:3])
}

func connLogf(format string, args ...interface{}) {
	if !LogConnections {
		return
	}
	log.Printf("conn: "+format, args...)
}

// since formats the time elapsed since t, rounded for reading.
func since(t time.Time) time.Duration {
	d := time.Since(t)
	if d < time.Minute {
		return d.Round(100 * time.Millisecond)
	}
	return d.Round(time.Second)
}

// closeReason describes why a client's session ended, without anything
// that could identify the client: network errors carry addresses in their
// text, so only their kind is kept.
func closeReason(err error) string {
	if err == nil {
		return "closed"
	}
	var ce *websocket.CloseError
	if errors.As(err, &ce) {
		switch ce.Code {
		case websocket.CloseNormalClosure:
			return "close 1000 (normal)"
		case websocket.CloseGoingAway:
			return "close 1001 (going away: page closed or reloaded)"
		case websocket.CloseAbnormalClosure:
			return "close 1006 (abnormal: connection lost)"
		default:
			return fmt.Sprintf("close %d", ce.Code)
		}
	}
	var kick group.KickError
	if errors.As(err, &kick) {
		return "kicked"
	}
	if errors.Is(err, errClientDead) {
		return "timeout (nothing received for 45s)"
	}
	if errors.Is(err, errNoSignalling) {
		return "timeout (no signalling, media gone)"
	}
	if errors.Is(err, errResumeExpired) {
		return fmt.Sprintf("timeout (signalling not back within %v)",
			resumeGrace)
	}
	if errors.Is(err, errResumeGap) {
		return "resume failed (messages lost)"
	}
	var ne net.Error
	if errors.As(err, &ne) && ne.Timeout() {
		return "timeout"
	}
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		return "connection lost (eof)"
	}
	if strings.Contains(err.Error(), "connection reset") {
		return "connection lost (reset)"
	}
	var pe group.ProtocolError
	if errors.As(err, &pe) {
		return "protocol error"
	}
	return fmt.Sprintf("error (%T)", err)
}

// logICE installs a handler that logs the ICE states of pc for the
// connection id of client c.  The previous handler, if any, is still
// called.  kind is "up" or "down".
func logICE(c *webClient, kind, id string, pc *webrtc.PeerConnection,
	next func(webrtc.ICEConnectionState)) {
	start := time.Now()
	client := connTag(c.id)
	conn := connTag(id)
	pc.OnICEConnectionStateChange(func(state webrtc.ICEConnectionState) {
		if LogConnections {
			if state == webrtc.ICEConnectionStateConnected {
				// the selected pair is read through the ICE
				// agent, which must not be called from its own
				// callback
				go connLogf("c=%v %v=%v ice %v +%v %v",
					client, kind, conn, state, since(start),
					selectedPair(pc))
			} else {
				connLogf("c=%v %v=%v ice %v +%v",
					client, kind, conn, state, since(start))
			}
		}
		if next != nil {
			next(state)
		}
	})
}

// selectedPair describes the candidate pair in use as local/remote type and
// protocol, e.g. "relay/udp-srflx/udp".  A relay candidate's protocol is that
// of the relayed address, which is always UDP; how this server reaches the
// relay is added after it, e.g. "relay/udp(via tls)".
func selectedPair(pc *webrtc.PeerConnection) string {
	var t *webrtc.DTLSTransport
	for _, r := range pc.GetReceivers() {
		if t = r.Transport(); t != nil {
			break
		}
	}
	if t == nil {
		for _, s := range pc.GetSenders() {
			if t = s.Transport(); t != nil {
				break
			}
		}
	}
	if t == nil || t.ICETransport() == nil {
		return "pair unknown"
	}
	p, err := t.ICETransport().GetSelectedCandidatePair()
	if err != nil || p == nil || p.Local == nil || p.Remote == nil {
		return "pair unknown"
	}
	via := ""
	if p.Local.Typ == webrtc.ICECandidateTypeRelay {
		if ps, ok := t.ICETransport().GetSelectedCandidatePairStats(); ok {
			if s, ok := pc.GetStats()[ps.LocalCandidateID].(webrtc.ICECandidateStats); ok && s.RelayProtocol != "" {
				via = "(via " + s.RelayProtocol + ")"
			}
		}
	}
	return fmt.Sprintf("%v/%v%v-%v/%v",
		p.Local.Typ, p.Local.Protocol, via, p.Remote.Typ, p.Remote.Protocol)
}

// Quality reports.  (Sozvon)
//
// The client grades every stream it sends or receives (connection-quality.js)
// and runs the receiver-driven bitrate caps (bitrate-control.js); the server
// sees neither.  So the client reports each change -- a settled level, a cap
// asked for, a cap applied -- and it is logged next to the ICE lines of the
// same connection.  A client could send anything here, so every field is
// checked, numbers are bounded and the rate is limited: at worst a hostile
// client adds a few lines of well-formed nonsense to the log.

// qualityBurst reports are accepted at once, then one every
// qualityRefill.  A bad call changes level a few times a minute.
const (
	qualityBurst        = 20
	qualityRefill       = 3 * time.Second
	mediaIncidentBurst  = 20
	mediaIncidentRefill = time.Second
)

var qualityLevels = map[string]bool{
	"good": true, "weak": true, "bad": true, "lost": true,
}

var candidateTypes = map[string]bool{
	"host": true, "srflx": true, "prflx": true, "relay": true,
}

var relayProtocols = map[string]bool{"udp": true, "tcp": true, "tls": true}

var fallbackReasons = map[string]bool{
	"failed": true, "disconnected": true, "loss": true,
}

// why a client restarted ICE early (static/ice-recovery.js)
var restartReasons = map[string]string{
	"resumed":      "after the signalling resumed",
	"disconnected": "after staying disconnected",
}

// how far a published camera's picture got (static/camera-diag.js)
var cameraOSes = map[string]bool{
	"android": true, "ios": true, "windows": true, "mac": true,
	"other": true,
}

var cameraApps = map[string]bool{"android": true, "desktop": true}

var cameraBrowsers = map[string]bool{
	"edge": true, "yandex": true, "samsung": true, "opera": true,
	"firefox": true, "chrome": true, "safari": true, "webview": true,
	"other": true,
}

var cameraCanvases = map[string]bool{
	"none": true, "orientation": true, "filter": true,
}

var cameraTracks = map[string]bool{"live": true, "ended": true}

var cameraPlays = map[string]bool{
	"ok": true, "pending": true, "NotAllowedError": true,
	"AbortError": true, "NotSupportedError": true, "error": true,
}

var cameraLimits = map[string]bool{
	"none": true, "cpu": true, "bandwidth": true, "other": true,
}

var iceStates = map[string]bool{
	"new": true, "checking": true, "connected": true, "completed": true,
	"disconnected": true, "failed": true, "closed": true,
}

var mediaIncidentEvents = map[string]bool{
	"ice-down": true, "ice-up": true, "freeze": true, "stalled": true, "resumed": true,
	"gray-on": true, "gray-off": true, // reports from clients predating the indicator-only UI
}

var mediaIncidentPaths = map[string]bool{
	"udp": true, "tcp": true, "tls": true, "unknown": true,
}

// connLogLimiter is a token bucket kept in the client.  It is only used
// from the client's own loop.
type connLogLimiter struct {
	tokens float64
	at     time.Time
}

func (limit *connLogLimiter) allow(now time.Time, burst float64, refill time.Duration) bool {
	if limit.at.IsZero() {
		limit.tokens = burst
	} else {
		limit.tokens = min(burst, limit.tokens+float64(now.Sub(limit.at))/float64(refill))
	}
	limit.at = now
	if limit.tokens < 1 {
		return false
	}
	limit.tokens--
	return true
}

// number returns v as a finite number within [0, max].
func number(v interface{}, max float64) (float64, bool) {
	f, ok := v.(float64)
	if !ok || f != f || f < 0 || f > max {
		return 0, false
	}
	return f, true
}

func word(v interface{}, allowed map[string]bool) (string, bool) {
	s, ok := v.(string)
	if !ok || !allowed[s] {
		return "", false
	}
	return s, true
}

// streamKind says whether id is one of c's up or down connections.
func streamKind(c *webClient, id string) (string, bool) {
	if id == "" {
		return "", false
	}
	if getUpConn(c, id) != nil {
		return "up", true
	}
	if getDownConn(c, id) != nil {
		return "down", true
	}
	return "", false
}

// kbps formats a bitrate in bits per second; null means no cap.
func kbps(v interface{}) (string, bool) {
	if v == nil {
		return "no cap", true
	}
	f, ok := number(v, 1e10)
	if !ok {
		return "", false
	}
	return fmt.Sprintf("%d kbit/s", int64(f/1000)), true
}

// millis formats a duration given in seconds, as the client sends them.
func millis(f float64) string {
	return fmt.Sprintf("%dms", int64(f*1000))
}

// playout lists, as "audio delay 300ms audio target 290ms audio minimum
// 40ms", one kind's playout delay with what its jitter buffer aimed for
// and what it would aim for with constraints from outside it taken away,
// mainly audio/video synchronisation.  Each figure is left out unless it
// is a sane number.
func playout(v map[string]interface{}, kind string) []string {
	var parts []string
	for _, f := range []struct{ key, name string }{
		{kind + "Delay", kind + " delay"},
		{kind + "Target", kind + " target"},
		{kind + "Minimum", kind + " minimum"},
	} {
		if x, ok := number(v[f.key], 3600); ok {
			parts = append(parts, f.name+" "+millis(x))
		}
	}
	return parts
}

// askEvidence formats what a receiver's bitrate decision rested on: the
// playout delays, the audio arrival jitter, the time from a video frame's
// first packet to its decoding, freezes, concealment and the path's own
// delay, then the decoding alone and what each jitter buffer aimed for.
// Jitter points at the network, decoding time at a receiver too busy to
// keep up -- the controller cannot tell the two apart yet, and this is
// what will tell (Sozvon).  The later figures come last so that the
// earlier ones keep their places in the line.  Each figure is optional
// and shown only if it is a sane number.
func askEvidence(v map[string]interface{}) string {
	var parts []string
	ms := func(key, name string) {
		if f, ok := number(v[key], 3600); ok {
			parts = append(parts, name+" "+millis(f))
		}
	}
	ms("audioDelay", "audio delay")
	ms("videoDelay", "video delay")
	ms("jitter", "jitter")
	ms("processing", "processing")
	if f, ok := number(v["freeze"], 3600); ok {
		parts = append(parts, fmt.Sprintf("freeze %.1fs", f))
	}
	if f, ok := number(v["concealed"], 1); ok {
		parts = append(parts, fmt.Sprintf("concealed %.1f%%", f*100))
	}
	// what the receiver takes to be the path's own delay (static/bitrate-control.js)
	ms("pathAudio", "path audio")
	ms("pathVideo", "path video")
	ms("decode", "decode")
	ms("audioTarget", "audio target")
	ms("audioMinimum", "audio minimum")
	ms("videoTarget", "video target")
	ms("videoMinimum", "video minimum")
	if len(parts) == 0 {
		return ""
	}
	return ": " + strings.Join(parts, " ")
}

// cameraLine formats a camera report: each step from the camera to the
// wire with its own count, so the first zero is where the picture stopped.
// A count the browser does not report is left out, never shown as zero; so
// is a field that is not well-formed, as for the evidence of a cap.
func cameraLine(who, id string, v map[string]interface{}) string {
	after, ok1 := number(v["after"], 3600)
	system, ok2 := word(v["os"], cameraOSes)
	browser, ok3 := word(v["browser"], cameraBrowsers)
	canvas, ok4 := word(v["canvas"], cameraCanvases)
	track, ok5 := word(v["track"], cameraTracks)
	if !ok1 || !ok2 || !ok3 || !ok4 || !ok5 {
		return ""
	}
	num := func(k string, max float64) (int64, bool) {
		f, ok := number(v[k], max)
		return int64(f), ok
	}
	flag := func(k string) (bool, bool) {
		b, ok := v[k].(bool)
		return b, ok
	}

	platform := system + "/" + browser
	if app, ok := word(v["app"], cameraApps); ok {
		platform += " app " + app
	}
	if touch, _ := flag("touch"); touch {
		platform += " touch"
	}

	cam := "track " + track
	if muted, _ := flag("muted"); muted {
		cam += " muted"
	}
	if enabled, ok := flag("enabled"); ok && !enabled {
		cam += " disabled"
	}
	w, okw := num("width", 100000)
	h, okh := num("height", 100000)
	if okw && okh {
		cam += fmt.Sprintf(" %dx%d", w, h)
	}
	if fps, ok := num("fps", 1000); ok {
		cam += fmt.Sprintf(" %dfps", fps)
	}
	if n, ok := num("delivered", 1e9); ok {
		cam += fmt.Sprintf(", delivered %d frames", n)
	}

	el := "no canvas"
	if canvas != "none" {
		el = "canvas " + canvas
		if paused, ok := flag("paused"); ok {
			if paused {
				el += ", element paused"
			} else {
				el += ", element playing"
			}
		}
		if n, ok := num("ready", 4); ok {
			el += fmt.Sprintf(" ready %d", n)
		}
		ew, okw := num("elementWidth", 100000)
		eh, okh := num("elementHeight", 100000)
		if okw && okh {
			el += fmt.Sprintf(" %dx%d", ew, eh)
		}
		if play, ok := word(v["play"], cameraPlays); ok {
			el += ", play " + play
		}
		if n, ok := num("drawn", 1e9); ok {
			el += fmt.Sprintf(", drawn %d", n)
		}
	}

	var sender []string
	if n, ok := num("source", 1e9); ok {
		sender = append(sender, fmt.Sprintf("sender got %d frames", n))
	}
	if n, ok := num("encoded", 1e9); ok {
		sender = append(sender, fmt.Sprintf("encoded %d", n))
	}
	if n, ok := num("sent", 1e10); ok {
		sender = append(sender, fmt.Sprintf("sent %d packets", n))
	}
	if limit, ok := word(v["limit"], cameraLimits); ok && limit != "none" {
		sender = append(sender, "limited by "+limit)
	}

	parts := []string{platform, cam, el}
	if len(sender) > 0 {
		parts = append(parts, strings.Join(sender, ", "))
	}
	if n, ok := num("preview", 1e9); ok {
		parts = append(parts, fmt.Sprintf("preview %d frames", n))
	}
	return fmt.Sprintf("%v up=%v camera after %ds: %v",
		who, connTag(id), int64(after), strings.Join(parts, "; "))
}

// mediaIncidentLine only writes fields from the diagnostic schema.  The
// stream has already been checked against the reporting client's connections.
func mediaIncidentLine(who, dir, id string, v map[string]interface{}) string {
	event, eventOK := word(v["event"], mediaIncidentEvents)
	ice, iceOK := word(v["ice"], iceStates)
	hidden, hiddenOK := v["hidden"].(bool)
	if !eventOK || !iceOK || !hiddenOK {
		return ""
	}
	var line strings.Builder
	fmt.Fprintf(&line, "%s %s=%s media incident %s ice=%s hidden=%t",
		who, dir, connTag(id), event, ice, hidden)
	if path, ok := word(v["path"], mediaIncidentPaths); ok {
		fmt.Fprintf(&line, " path=%s", path)
	}
	for _, field := range []struct {
		key, name, unit string
		min, max        float64
	}{
		{"age", "age", "ms", 0, 120000},
		{"ms", "duration", "ms", 0, 120000},
		{"packets", "packets", "", 0, 1e7},
		{"lost", "lost", "", -1e7, 1e7},
		{"source", "source", "", 0, 120000},
		{"encoded", "encoded", "", 0, 120000},
		{"received", "received", "", 0, 120000},
		{"decoded", "decoded", "", 0, 120000},
		{"presented", "presented", "", 0, 120000},
	} {
		n, ok := v[field.key].(float64)
		if ok && n >= field.min && n <= field.max && n == math.Trunc(n) {
			fmt.Fprintf(&line, " %s=%d%s", field.name, int64(n), field.unit)
		}
	}
	return line.String()
}

// qualityLine turns a report into a log line, or "" if it is malformed.
func qualityLine(c *webClient, kind, id string, value interface{}) string {
	v, _ := value.(map[string]interface{})
	if v == nil {
		return ""
	}
	who := "c=" + connTag(c.id)
	switch kind {
	case "media-incident":
		dir, ok := streamKind(c, id)
		if !ok {
			return ""
		}
		line := mediaIncidentLine(who, dir, id, v)
		if line != "" && dir == "down" {
			line += mediaIncidentPacketGaps(getDownConn(c, id), v,
				time.Since(packetGapEpoch))
		}
		return line
	case "level":
		dir, ok := streamKind(c, id)
		if !ok {
			return ""
		}
		level, ok1 := word(v["level"], qualityLevels)
		previous, ok2 := word(v["previous"], qualityLevels)
		if !ok1 || !ok2 {
			return ""
		}
		why := ""
		rtt, ok3 := number(v["rtt"], 3600)
		jitter, ok4 := number(v["jitter"], 3600)
		loss, ok5 := number(v["loss"], 1)
		if ok3 && ok4 && ok5 {
			why = fmt.Sprintf(": rtt %dms jitter %dms loss %.1f%%",
				int64(rtt*1000), int64(jitter*1000), loss*100)
		} else if ice, ok := word(v["ice"], iceStates); ok {
			why = ": ice " + ice
		}
		return fmt.Sprintf("%v %v=%v quality %v (was %v)%v",
			who, dir, connTag(id), level, previous, why)
	case "ask":
		dir, ok := streamKind(c, id)
		if !ok || dir != "down" {
			return ""
		}
		limit, ok := kbps(v["cap"])
		if !ok {
			return ""
		}
		why := askEvidence(v)
		if v["cap"] == nil {
			return fmt.Sprintf("%v down=%v asks the sender to lift its cap%v",
				who, connTag(id), why)
		}
		return fmt.Sprintf("%v down=%v asks the sender for %v%v",
			who, connTag(id), limit, why)
	case "send":
		dir, ok := streamKind(c, id)
		if !ok || dir != "up" {
			return ""
		}
		limit, ok := kbps(v["cap"])
		if !ok {
			return ""
		}
		if v["cap"] == nil {
			return fmt.Sprintf("%v up=%v sends video without a cap",
				who, connTag(id))
		}
		return fmt.Sprintf("%v up=%v sends video at %v",
			who, connTag(id), limit)
	case "picture":
		// the picture a down stream delivered over the last minutes
		dir, ok := streamKind(c, id)
		if !ok || dir != "down" {
			return ""
		}
		w, ok1 := number(v["width"], 100000)
		h, ok2 := number(v["height"], 100000)
		fps, ok3 := number(v["fps"], 1000)
		minFps, ok4 := number(v["minFps"], 1000)
		if !ok1 || !ok2 || !ok3 || !ok4 {
			return ""
		}
		line := fmt.Sprintf("%v down=%v receives %dx%d at %.0f fps "+
			"(worst %.0f)", who, connTag(id), int64(w), int64(h),
			fps, minFps)
		if rate, ok := kbps(v["rate"]); ok && v["rate"] != nil {
			line += ", " + rate
		}
		if v["cap"] == nil {
			line += ", no cap"
		} else if limit, ok := kbps(v["cap"]); ok {
			line += ", cap " + limit
		}
		// the playout delays over the same minutes, by cause
		for _, kind := range []string{"audio", "video"} {
			if parts := playout(v, kind); len(parts) > 0 {
				line += ", " + strings.Join(parts, " ")
			}
		}
		return line
	case "path":
		// the path the client's side of a connection uses, which the
		// server cannot see: how the client reaches its relay
		dir, ok := streamKind(c, id)
		if !ok {
			return ""
		}
		typ, ok := word(v["type"], candidateTypes)
		if !ok {
			return ""
		}
		if typ != "relay" {
			// a direct path; its protocol, when the client says
			if proto, ok := word(v["relay"], relayProtocols); ok {
				return fmt.Sprintf("%v %v=%v client path %v/%v",
					who, dir, connTag(id), typ, proto)
			}
			return fmt.Sprintf("%v %v=%v client path %v",
				who, dir, connTag(id), typ)
		}
		relay, ok := word(v["relay"], relayProtocols)
		if !ok {
			relay = "unknown"
		}
		return fmt.Sprintf("%v %v=%v client path relay via %v",
			who, dir, connTag(id), relay)
	case "transport":
		// the client gave up TURN over UDP (static/turn-fallback.js),
		// or takes it up again: on a new network, or once more in the
		// same call after giving it up for loss
		udp, ok := v["udp"].(bool)
		if !ok {
			return ""
		}
		if udp {
			switch v["reason"] {
			case "network":
				return who + " tries UDP again on a new network"
			case "retry":
				return who + " tries UDP again after loss"
			}
			return ""
		}
		reason, ok := word(v["reason"], fallbackReasons)
		if !ok {
			return ""
		}
		return fmt.Sprintf("%v gives up UDP (%v), "+
			"falling back to the relay over TCP/TLS", who, reason)
	case "restart":
		dir, ok := streamKind(c, id)
		if !ok {
			return ""
		}
		reason, _ := v["reason"].(string)
		why, ok := restartReasons[reason]
		if !ok {
			return ""
		}
		return fmt.Sprintf("%v %v=%v restarts ICE %v",
			who, dir, connTag(id), why)
	case "audio-relay":
		if dir, ok := streamKind(c, id); !ok || dir != "down" {
			return ""
		}
		switch v["phase"] {
		case "trying":
			return fmt.Sprintf("%v down=%v tries TURN after audio stalled", who, connTag(id))
		case "receiving":
			return fmt.Sprintf("%v down=%v receives audio over TURN", who, connTag(id))
		case "restoring":
			return fmt.Sprintf("%v down=%v restores UDP after trying TURN", who, connTag(id))
		}
		return ""
	case "camera":
		dir, ok := streamKind(c, id)
		if !ok || dir != "up" {
			return ""
		}
		return cameraLine(who, id, v)
	case "everyone":
		degraded, ok := v["degraded"].(bool)
		if !ok {
			return ""
		}
		if degraded {
			return who + " own link degraded: every remote stream is weak or worse"
		}
		return who + " own link recovered"
	}
	return ""
}

// gotQualityReport logs a client's quality report.  Malformed or excess
// reports are dropped silently: this is a log, not a protocol a client may
// get wrong.
func gotQualityReport(c *webClient, m clientMessage) {
	if !LogConnections {
		return
	}
	now := time.Now()
	if m.Kind == "media-incident" {
		if !c.mediaIncidentLogLimit.allow(now, mediaIncidentBurst, mediaIncidentRefill) {
			return
		}
	} else if !c.qualityLogLimit.allow(now, qualityBurst, qualityRefill) {
		return
	}
	line := qualityLine(c, m.Kind, m.Id, m.Value)
	v, _ := m.Value.(map[string]interface{})
	if m.Kind == "sender-timing" {
		line = senderTimingLine(c, m.Id, v, now)
	}
	if line != "" {
		if m.Kind == "media-incident" && recentPlaybackIncident(v) &&
			m.Id != "" && getUpConn(c, m.Id) == nil {
			if probe := requestSenderTiming(getDownConn(c, m.Id), now); probe != 0 {
				line += fmt.Sprintf(" sender_probe=%d", probe)
			}
		}
		connLogf("%v", line)
	}
}
