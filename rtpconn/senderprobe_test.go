package rtpconn

import (
	"strings"
	"testing"
	"time"
)

func TestSenderTimingProbe(t *testing.T) {
	publisher := &webClient{id: "test-publisher", up: make(map[string]*rtpUpConnection),
		writeCh: make(chan interface{}, 1)}
	up := &rtpUpConnection{id: "stream", label: "camera", client: publisher}
	publisher.up[up.id] = up
	down := &rtpDownConnection{remote: up}
	now := time.Now()
	id := requestSenderTiming(down, now)
	if id == 0 {
		t.Fatal("probe was not sent")
	}
	m := (<-publisher.writeCh).(clientMessage)
	if m.Type != "sozvon-sender-timing" || m.Id != up.id || m.Value != id {
		t.Fatalf("unexpected request: %+v", m)
	}
	if requestSenderTiming(down, now.Add(time.Second)) != 0 {
		t.Fatal("duplicate probe was sent")
	}
	value := map[string]interface{}{
		"probe": float64(id), "hidden": false, "window": 4800.0,
		"sample_age": 20.0, "poll_gap": 170.0,
		"packet_gap": 310.0, "packet_gap_age": 400.0,
		"encoded_gap": 300.0, "encoded_gap_age": 390.0,
		"extra": "private-data",
	}
	if got := senderTimingLine(&webClient{}, up.id, value, now); got != "" {
		t.Fatal("unrelated client could answer probe")
	}
	if got := senderTimingLine(publisher, up.id, value, now.Add(8*time.Second)); got != "" {
		t.Fatal("late probe response was accepted")
	}
	got := senderTimingLine(publisher, up.id, value, now.Add(100*time.Millisecond))
	if !strings.Contains(got, "probe_rtt=100ms") ||
		!strings.Contains(got, "packet_gap=310ms") || strings.Contains(got, "private-data") {
		t.Fatalf("unexpected response log: %q", got)
	}
	if got := senderTimingLine(publisher, up.id, value, now.Add(time.Second)); got != "" {
		t.Fatal("repeated probe response was accepted")
	}
}
