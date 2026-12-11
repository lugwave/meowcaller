package meowcaller

import (
	"context"
	"testing"

	"github.com/purpshell/meowcaller/signaling"
	waBinary "go.mau.fi/whatsmeow/binary"
)

// An offered cross-region relay is probed with xlatency. Reading only latency
// answered it as 0 ms, the best relay of the election; it is answered with the
// caller's own figure, as xlatency.
func TestRelayLatencyKeepsACrossRegionLatency(t *testing.T) {
	eng, _, _ := testEngineWithIncomingCall()
	eng.calls["CID"].relay = &relayData{endpoints: []relayEndpoint{{relayName: "gru1"}, {relayName: "bom5"}}}
	answered := map[string]waBinary.Attrs{}
	eng.sendCallNode = func(_ context.Context, n waBinary.Node) error {
		rl := n.GetChildren()[0]
		te := rl.GetChildren()[0]
		answered[te.AttrGetter().String("relay_name")] = te.Attrs
		return nil
	}

	ev := relayLatencyEvent("gru1", "bom5")
	cross := ev.Data.Content.([]waBinary.Node)[1].Attrs
	delete(cross, "latency")
	cross["xlatency"] = signaling.EncodeLatency(100)
	eng.onRelayLatency(ev)

	if got := answered["bom5"]; got["xlatency"] != signaling.EncodeLatency(100) || got["latency"] != nil {
		t.Errorf("cross-region relay answered as %v, want xlatency=%s only", got, signaling.EncodeLatency(100))
	}
	if got := answered["gru1"]; got["latency"] != "33554442" || got["xlatency"] != nil {
		t.Errorf("same-region relay answered as %v, want latency=33554442 only", got)
	}
}
