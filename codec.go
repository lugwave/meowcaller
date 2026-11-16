package meowcaller

import (
	"go.mau.fi/whatsmeow/types"

	"github.com/purpshell/meowcaller/signaling"
)

// AudioCodec identifies the wire audio codec negotiated for a call. WhatsApp 1:1
// audio is carried in RTP payload type 120 regardless of codec; the codec itself
// is chosen by signaling (the server's voip_settings), not the RTP payload type.
type AudioCodec int8

const (
	// AudioCodecMlow is Meta's 16 kHz MLow codec (the default).
	AudioCodecMlow AudioCodec = iota
	// AudioCodecOpus is RFC 6716 Opus.
	AudioCodecOpus
)

// String renders the codec name for logs.
func (c AudioCodec) String() string {
	switch c {
	case AudioCodecOpus:
		return "opus"
	default:
		return "mlow"
	}
}

// selectAudioCodec maps parsed voip_settings to the codec the media loop should
// use. Absent settings or an explicit MLow selection keep the call on MLow; only
// use_mlow_codec_v1=false switches it to Opus.
func selectAudioCodec(vs *signaling.VoipSettings) AudioCodec {
	if vs == nil || !vs.Present || vs.UseMlowCodecV1 {
		return AudioCodecMlow
	}
	return AudioCodecOpus
}

// lugwave: the codec this client negotiates and puts on the wire.

// AudioCodecRequest is what WithAudioCodec is told about a 1:1 audio call before
// anything about it is sent.
type AudioCodecRequest struct {
	CallID string
	// Peer is the other side: the call-creator of an inbound call, the callee of an
	// outbound one.
	Peer types.JID
	// Outbound reports a call this client places (Client.Call).
	Outbound bool
}

// WithAudioCodec chooses, per 1:1 audio call, the codec this client negotiates:
// AudioCodecMlow (the default) or AudioCodecOpus, WhatsApp's standard Opus on PT 120
// with a 16 kHz RTP clock and 60 ms packets. Opus is negotiated by clearing the MLow
// capability (index 31) in the <offer>, <preaccept> and <accept>, plus the
// voip_settings overlay in the <accept> that moves the peer's decoder off MLow. The
// choice is fixed before any stanza goes out and holds for the whole call.
//
// fn runs on whatsmeow's event dispatch for inbound calls (after the offer gate) and
// in Client.Call for outbound ones: keep it short. Group calls, call links and video
// calls always stay on MLow; without this option every call does.
func WithAudioCodec(fn func(AudioCodecRequest) AudioCodec) Option {
	return func(c *config) { c.audioCodec = fn }
}

// wireCodecFor resolves WithAudioCodec for one 1:1 call. Video calls keep MLow: the
// standard-Opus video blob is not validated here. Anything but AudioCodecOpus is MLow.
func (e *engine) wireCodecFor(req AudioCodecRequest, video bool) AudioCodec {
	if video || e == nil || e.c == nil || e.c.audioCodec == nil {
		return AudioCodecMlow
	}
	if e.c.audioCodec(req) == AudioCodecOpus {
		return AudioCodecOpus
	}
	return AudioCodecMlow
}

// offerCapabilityFor is the capability of an audio <offer>/<accept> for codec.
func offerCapabilityFor(codec AudioCodec) []byte {
	if codec == AudioCodecOpus {
		return signaling.CapabilityStandardOpusOffer
	}
	return signaling.CapabilityOffer
}
