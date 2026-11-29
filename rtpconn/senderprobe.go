package rtpconn

import (
	"fmt"
	"math"
	"sync/atomic"
	"time"
)

const senderProbeInterval = 6 * time.Second

var senderProbeSequence atomic.Uint64

type senderProbe struct {
	id   uint64
	sent time.Time
}

// Ask only the publisher of the reported stream. Use the async writer
// without waiting for space, so diagnostics cannot hold up the receiver.
func requestSenderTiming(down *rtpDownConnection, now time.Time) uint64 {
	if down == nil {
		return 0
	}
	up, ok := down.remote.(*rtpUpConnection)
	if !ok || up.label != "camera" {
		return 0
	}
	publisher, ok := up.client.(*webClient)
	if !ok {
		return 0
	}
	up.mu.Lock()
	defer up.mu.Unlock()
	if up.closed || now.Sub(up.senderProbe.sent) < senderProbeInterval {
		return 0
	}
	id := senderProbeSequence.Add(1)
	select {
	case publisher.writeCh <- clientMessage{Type: "sozvon-sender-timing", Id: up.id, Value: id}:
		up.senderProbe = senderProbe{id: id, sent: now}
		return id
	default:
		return 0
	}
}

func senderTimingLine(c *webClient, stream string, v map[string]interface{}, now time.Time) string {
	up := getUpConn(c, stream)
	if up == nil {
		return ""
	}
	fields := [...]string{"window", "sample_age", "poll_gap", "packet_gap", "packet_gap_age",
		"encoded_gap", "encoded_gap_age"}
	var sizes [len(fields)]int
	for i, field := range fields {
		n, ok := v[field].(float64)
		if !ok || n < 0 || n > 5000 || n != math.Trunc(n) {
			return ""
		}
		sizes[i] = int(n)
	}
	probe, ok := v["probe"].(float64)
	hidden, hiddenOK := v["hidden"].(bool)
	if !ok || !hiddenOK || sizes[0] == 0 {
		return ""
	}
	up.mu.Lock()
	defer up.mu.Unlock()
	pending := up.senderProbe
	elapsed := now.Sub(pending.sent)
	if pending.id == 0 || probe != float64(pending.id) || elapsed > senderProbeInterval {
		return ""
	}
	up.senderProbe.id = 0
	return fmt.Sprintf("c=%s up=%s sender timing sender_probe=%d probe_rtt=%dms hidden=%t "+
		"window=%dms sample_age=%dms poll_gap=%dms packet_gap=%dms packet_gap_age=%dms "+
		"encoded_gap=%dms encoded_gap_age=%dms",
		connTag(c.id), connTag(stream), pending.id, elapsed.Milliseconds(), hidden,
		sizes[0], sizes[1], sizes[2], sizes[3], sizes[4], sizes[5], sizes[6])
}
