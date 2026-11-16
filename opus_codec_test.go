package meowcaller

import (
	"bytes"
	"context"
	"math"
	"testing"
	"time"

	"github.com/rs/zerolog"
	waBinary "go.mau.fi/whatsmeow/binary"

	"github.com/purpshell/meowcaller/mlow"
	"github.com/purpshell/meowcaller/rtp"
	"github.com/purpshell/meowcaller/signaling"
)

func speechFrame(phase *float64) []float32 {
	pcm := make([]float32, FrameSamples)
	step := 2 * math.Pi * 140 / SampleRate
	for i := range pcm {
		v := 0.4*math.Sin(*phase) + 0.2*math.Sin(2**phase) + 0.1*math.Sin(3**phase)
		pcm[i] = float32(v)
		*phase += step
	}
	return pcm
}

func rms(pcm []float32) float64 {
	var s float64
	for _, v := range pcm {
		s += float64(v) * float64(v)
	}
	return math.Sqrt(s / float64(len(pcm)))
}

// Opus frames go out at the MLow cadence (60 ms) and come back as audio.
func TestOpusFrameCodecRoundTrip(t *testing.T) {
	enc, err := newOpusFrameEncoder()
	if err != nil {
		t.Fatal(err)
	}
	dec, err := newOpusFrameDecoder(zerolog.Nop())
	if err != nil {
		t.Fatal(err)
	}
	phase := 0.0
	var last []float32
	for i := 0; i < 10; i++ {
		payload, err := enc.Encode(speechFrame(&phase))
		if err != nil {
			t.Fatalf("frame %d: %v", i, err)
		}
		if len(payload) < 20 || len(payload) > 400 {
			t.Fatalf("frame %d: %d bytes", i, len(payload))
		}
		// A standard-Opus speech packet must not look like DTX or priming to the RTP
		// layer: that would change its header and marker.
		if rtp.IsOpusDtxPayload(payload) || rtp.IsOpusPrimingPayload(payload) {
			t.Fatalf("frame %d: TOC 0x%02x classified as DTX/priming", i, payload[0])
		}
		// TOC duration: 60 ms in one packet (config bits 0..1 of a SILK WB/NB/MB config).
		pcm := dec.Decode(payload)
		if len(pcm) != FrameSamples {
			t.Fatalf("frame %d: decoded %d samples, want %d", i, len(pcm), FrameSamples)
		}
		last = pcm
	}
	if r := rms(last); r < 0.05 {
		t.Fatalf("decoded audio rms %.4f: near silence", r)
	}
}

func TestOpusFrameEncoderReturnsFreshSlices(t *testing.T) {
	enc, err := newOpusFrameEncoder()
	if err != nil {
		t.Fatal(err)
	}
	phase := 0.0
	a, _ := enc.Encode(speechFrame(&phase))
	keep := append([]byte(nil), a...)
	if _, err := enc.Encode(speechFrame(&phase)); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a, keep) {
		t.Fatal("the next Encode overwrote a payload already handed out")
	}
	if _, err := enc.Encode(make([]float32, 320)); err == nil {
		t.Fatal("a short frame must be refused, not padded")
	}
}

// Garbage, empty and 120 ms packets keep the playout clock moving.
func TestOpusFrameDecoderNeverFails(t *testing.T) {
	dec, err := newOpusFrameDecoder(zerolog.Nop())
	if err != nil {
		t.Fatal(err)
	}
	if n := len(dec.Decode(nil)); n != FrameSamples {
		t.Fatalf("empty: %d samples", n)
	}
	if n := len(dec.Decode([]byte{0xff, 0xff, 0xff})); n == 0 {
		t.Fatal("garbage: no samples")
	}
	// Two 60 ms frames in one code-1 packet = 120 ms (what WhatsApp Desktop sends).
	enc, _ := newOpusFrameEncoder()
	phase := 0.0
	p, _ := enc.Encode(speechFrame(&phase))
	if p[0]&0x03 != 0 {
		t.Skipf("encoder emitted a code %d packet; the 120 ms case needs code 0", p[0]&0x03)
	}
	body := p[1:]
	twice := append([]byte{p[0] | 0x01}, append(append([]byte(nil), body...), body...)...)
	if n := len(dec.Decode(twice)); n != 2*FrameSamples {
		t.Fatalf("120 ms packet: %d samples, want %d", n, 2*FrameSamples)
	}
}

func TestAudioCodecFactories(t *testing.T) {
	enc, err := newAudioEncoder(AudioCodecMlow, zerolog.Nop())
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := enc.(*mlow.MlowEncoder); !ok {
		t.Fatalf("mlow encoder is %T", enc)
	}
	enc, err = newAudioEncoder(AudioCodecOpus, zerolog.Nop())
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := enc.(*opusFrameEncoder); !ok {
		t.Fatalf("opus encoder is %T", enc)
	}
	if _, ok := newAudioDecoderFactory(AudioCodecMlow, zerolog.Nop())().(*mlow.MlowDecoder); !ok {
		t.Fatal("mlow decoder factory")
	}
	if _, ok := newAudioDecoderFactory(AudioCodecOpus, zerolog.Nop())().(*opusFrameDecoder); !ok {
		t.Fatal("opus decoder factory")
	}
}

func TestWireCodecFor(t *testing.T) {
	var eng *engine
	if eng.wireCodecFor(AudioCodecRequest{}, false) != AudioCodecMlow {
		t.Fatal("nil engine: MLow")
	}
	c := &Client{}
	c.eng = newEngine(c)
	if c.eng.wireCodecFor(AudioCodecRequest{}, false) != AudioCodecMlow {
		t.Fatal("no option: MLow")
	}
	var seen AudioCodecRequest
	c.audioCodec = func(r AudioCodecRequest) AudioCodec { seen = r; return AudioCodecOpus }
	req := AudioCodecRequest{CallID: "CID", Peer: peerJID(), Outbound: true}
	if c.eng.wireCodecFor(req, false) != AudioCodecOpus || seen != req {
		t.Fatalf("option asked with %+v", seen)
	}
	if c.eng.wireCodecFor(req, true) != AudioCodecMlow {
		t.Fatal("video: MLow, whatever the option says")
	}
	c.audioCodec = func(AudioCodecRequest) AudioCodec { return AudioCodec(42) }
	if c.eng.wireCodecFor(req, false) != AudioCodecMlow {
		t.Fatal("unknown codec: MLow")
	}
	if WithAudioCodec(nil) == nil {
		t.Fatal("option")
	}
	cfg := resolveConfig([]Option{WithAudioCodec(func(AudioCodecRequest) AudioCodec { return AudioCodecOpus })})
	if cfg.audioCodec == nil {
		t.Fatal("WithAudioCodec not stored")
	}
}

func actionChild(t *testing.T, call waBinary.Node, tag string) (waBinary.Node, bool) {
	t.Helper()
	action := call.GetChildren()[0]
	for _, c := range action.GetChildren() {
		if c.Tag == tag {
			return c, true
		}
	}
	return waBinary.Node{}, false
}

func TestPreacceptForCodec(t *testing.T) {
	for _, c := range []struct {
		name  string
		video bool
		wire  AudioCodec
		want  []byte
	}{
		{"mlow audio", false, AudioCodecMlow, signaling.CapabilityPreaccept},
		{"opus audio", false, AudioCodecOpus, signaling.CapabilityStandardOpusPreaccept},
		{"mlow video", true, AudioCodecMlow, signaling.CapabilityOffer},
		{"opus asked on video stays mlow", true, AudioCodecOpus, signaling.CapabilityOffer},
	} {
		n := buildPreacceptFor("CID", peerJID(), creatorJID(), "WID", c.video, c.wire)
		capNode, ok := actionChild(t, n, "capability")
		if !ok || !bytes.Equal(capNode.Content.([]byte), c.want) {
			t.Errorf("%s: capability % x, want % x", c.name, capNode.Content, c.want)
		}
		if _, hasVideo := actionChild(t, n, "video"); hasVideo != c.video {
			t.Errorf("%s: <video> present=%v", c.name, hasVideo)
		}
	}
}

// The accept that goes out on mute_v2 follows the call's codec.
func TestAcceptForCodec(t *testing.T) {
	for _, wire := range []AudioCodec{AudioCodecMlow, AudioCodecOpus} {
		eng, call, _ := testEngineWithIncomingCall()
		eng.calls["CID"].wire = wire
		var sent []waBinary.Node
		eng.sendCallNode = func(_ context.Context, node waBinary.Node) error {
			sent = append(sent, node)
			return nil
		}
		if err := eng.answer(call); err != nil {
			t.Fatalf("%s: answer: %v", wire, err)
		}
		eng.onCallRaw(muteV2Node())
		var accept *waBinary.Node
		for i := range sent {
			if _, ok := actionChildTag(sent[i], "accept"); ok {
				accept = &sent[i]
			}
		}
		if accept == nil {
			t.Fatalf("%s: no accept sent", wire)
		}
		capNode, hasCap := actionChild(t, *accept, "capability")
		vs, hasVS := actionChild(t, *accept, "voip_settings")
		switch wire {
		case AudioCodecMlow:
			if hasCap || hasVS {
				t.Fatalf("mlow accept changed: capability=%v voip_settings=%v", hasCap, hasVS)
			}
		case AudioCodecOpus:
			if !hasCap || !bytes.Equal(capNode.Content.([]byte), signaling.CapabilityStandardOpusOffer) {
				t.Fatalf("opus accept capability % x", capNode.Content)
			}
			if !hasVS || vs.Attrs["uncompressed"] != "1" || !bytes.Equal(vs.Content.([]byte), signaling.StandardOpusVoipSettings) {
				t.Fatalf("opus accept voip_settings %v %s", vs.Attrs, vs.Content)
			}
			// The server's parser and ours agree on what the overlay selects.
			parsed, err := signaling.ParseVoipSettings(vs.Content.([]byte))
			if err != nil || selectAudioCodec(parsed) != AudioCodecOpus {
				t.Fatalf("overlay parses to %+v (%v)", parsed, err)
			}
		}
	}
}

func actionChildTag(call waBinary.Node, tag string) (waBinary.Node, bool) {
	kids := call.GetChildren()
	if len(kids) == 0 || kids[0].Tag != tag {
		return waBinary.Node{}, false
	}
	return kids[0], true
}

// A 1:1 call on Opus brings media up over a local relay and sends audio RTP, like the
// MLow one (the fake relay speaks the same transport stack as WhatsApp's).
func TestOpusCallSendsAudioRTP(t *testing.T) {
	t.Parallel()
	fr := startFakeRelay(t)
	stop := make(chan struct{})
	defer close(stop)
	tl := tallyRelay(fr, stop)
	eng, _ := earlyMediaEngine(t, fr, EarlyMediaFull)
	eng.calls["CID"].wire = AudioCodecOpus

	eng.maybeStartMedia("CID")
	time.Sleep(1500 * time.Millisecond)
	_, rtpCount, _ := tl.snapshot()
	if rtpCount < 5 {
		t.Fatalf("audio RTP sent = %d in 1.5 s on Opus, want the 60 ms cadence", rtpCount)
	}
}
