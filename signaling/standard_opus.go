package signaling

import (
	"github.com/rs/zerolog"
	waBinary "go.mau.fi/whatsmeow/binary"
	"go.mau.fi/whatsmeow/types"
)

// lugwave: standard (native) Opus negotiation for 1:1 audio calls.
//
// WhatsApp gates MLow on capability index 31 (use_mlow_codec_v1). The official client
// keeps MLow only when the local device AND every peer announce that index, so a client
// that clears it moves the whole call onto standard Opus: PT 120, a 16 kHz RTP clock and
// 60 ms packets, the same RTP framing MLow uses. Clearing the bit only switches the
// peer's ENCODER, though; an Android peer keeps decoding MLow until the <accept> also
// carries the voip_settings overlay below.
//
// Reference (MIT, read only, never a dependency): oxidezap/whatsapp-rust,
// wacore/src/stanza/call.rs (CAPABILITY_INDEX_MLOW_V1, without_mlow_capability,
// standard_opus_voip_settings) and voip_control/signaling_plan.rs
// (build_answer_signaling), validated there with a live Android call (PR #1050).

// CapabilityIndexMlowV1 is the capability index the client consults for
// use_mlow_codec_v1.
const CapabilityIndexMlowV1 = 31

// capabilityHeaderLen is the [version][len] header ahead of the bitmask.
const capabilityHeaderLen = 2

// WithoutMlowCapability returns a copy of a ver=1 capability blob with index 31
// cleared: byte 2+31/8 of the blob, bit 1<<(31%8). The input is not modified.
func WithoutMlowCapability(capability []byte) []byte {
	out := append([]byte(nil), capability...)
	i := capabilityHeaderLen + CapabilityIndexMlowV1/8
	if i < len(out) {
		out[i] &^= 1 << (CapabilityIndexMlowV1 % 8)
	}
	return out
}

// CapabilityHasMlow reports whether a ver=1 capability blob announces index 31. A
// blob too short to carry it does not announce it.
func CapabilityHasMlow(capability []byte) bool {
	i := capabilityHeaderLen + CapabilityIndexMlowV1/8
	if len(capability) <= i || capability[0] != 1 || int(capability[1]) < CapabilityIndexMlowV1/8+1 {
		return false
	}
	return capability[i]&(1<<(CapabilityIndexMlowV1%8)) != 0
}

// CapabilityStandardOpusOffer is CapabilityOffer without MLow, for an audio <offer>
// and <accept> that select standard Opus.
var CapabilityStandardOpusOffer = WithoutMlowCapability(CapabilityOffer)

// CapabilityStandardOpusPreaccept is CapabilityPreaccept without MLow, for an audio
// <preaccept> that selects standard Opus.
var CapabilityStandardOpusPreaccept = WithoutMlowCapability(CapabilityPreaccept)

// StandardOpusVoipSettings is the <voip_settings uncompressed="1"> overlay an audio
// <accept> carries to move the peer's DECODER off MLow, on the PT 120 / 16 kHz clock
// profile. Android overlays these fields on its own defaults.
var StandardOpusVoipSettings = []byte(`{"encode":{"use_mlow_codec_v1":"false"},"options":{"enable_48khz_rtp_clock":"false"}}`)

// BuildPreacceptWithCapability is BuildPreaccept with the capability blob chosen by
// the caller (for example CapabilityStandardOpusPreaccept).
func BuildPreacceptWithCapability(callID string, to, callCreator types.JID, wrapperID string, audioRates []string, video bool, capability []byte, log ...zerolog.Logger) waBinary.Node {
	node := BuildPreaccept(callID, to, callCreator, wrapperID, audioRates, video, log...)
	if len(node.GetChildren()) == 0 {
		return node
	}
	action := node.GetChildren()[0]
	kids := action.GetChildren()
	for i := range kids {
		if kids[i].Tag == "capability" {
			kids[i].Content = append([]byte(nil), capability...)
		}
	}
	action.Content = kids
	node.Content = []waBinary.Node{action}
	return node
}
