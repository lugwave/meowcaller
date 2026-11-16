package meowcaller

import (
	"fmt"

	"github.com/rs/zerolog"
	"github.com/thesyncim/gopus"

	"github.com/purpshell/meowcaller/mlow"
)

// lugwave: the per-call audio codec of the 1:1 media loop. MLow stays the default;
// standard Opus (WithAudioCodec) uses gopus, pure Go like the MLow port. The RTP side
// does not change: standard Opus rides the same PT 120, 16 kHz clock and 60 ms
// cadence (FrameSamples), so RTP timestamps and the playout buffer keep their math.

// audioFrameEncoder turns one FrameSamples PCM frame into one RTP payload.
type audioFrameEncoder interface {
	Encode([]float32) ([]byte, error)
}

// opusBitrate is wideband voice: 60 ms packets of ~190–200 bytes, close to MLow's
// size on the wire.
const opusBitrate = 24000

// opusMaxPacketSamples is the longest Opus packet (120 ms) at SampleRate. WhatsApp
// Desktop is known to send 120 ms frames (whatsapp-rust issue #1105).
const opusMaxPacketSamples = SampleRate * 120 / 1000

type opusFrameEncoder struct {
	enc *gopus.Encoder
	buf []byte
}

func newOpusFrameEncoder() (*opusFrameEncoder, error) {
	enc, err := gopus.NewEncoder(gopus.EncoderConfig{
		SampleRate:  SampleRate,
		Channels:    1,
		Application: gopus.ApplicationVoIP,
	})
	if err != nil {
		return nil, fmt.Errorf("meowcaller: opus encoder: %w", err)
	}
	if err := enc.SetFrameSize(FrameSamples); err != nil {
		return nil, fmt.Errorf("meowcaller: opus frame size: %w", err)
	}
	if err := enc.SetBitrate(opusBitrate); err != nil {
		return nil, fmt.Errorf("meowcaller: opus bitrate: %w", err)
	}
	return &opusFrameEncoder{enc: enc, buf: make([]byte, 1500)}, nil
}

// Encode returns a fresh slice: the caller may hold the payload after the next call.
func (o *opusFrameEncoder) Encode(pcm []float32) ([]byte, error) {
	if len(pcm) != FrameSamples {
		return nil, fmt.Errorf("meowcaller: opus encode: %d samples, want %d", len(pcm), FrameSamples)
	}
	n, err := o.enc.Encode(pcm, o.buf)
	if err != nil {
		return nil, fmt.Errorf("meowcaller: opus encode: %w", err)
	}
	return append([]byte(nil), o.buf[:n]...), nil
}

type opusFrameDecoder struct {
	dec    *gopus.Decoder
	pcm    []float32
	log    zerolog.Logger
	failed uint32
}

func newOpusFrameDecoder(log zerolog.Logger) (*opusFrameDecoder, error) {
	dec, err := gopus.NewDecoder(gopus.DefaultDecoderConfig(SampleRate, 1))
	if err != nil {
		return nil, fmt.Errorf("meowcaller: opus decoder: %w", err)
	}
	return &opusFrameDecoder{dec: dec, pcm: make([]float32, opusMaxPacketSamples), log: log}, nil
}

// Decode never fails, like the MLow decoder: a payload the codec refuses becomes one
// frame of silence, so the playout clock keeps moving.
func (o *opusFrameDecoder) Decode(payload []byte) []float32 {
	if len(payload) == 0 {
		return make([]float32, FrameSamples)
	}
	n, err := o.dec.Decode(payload, o.pcm)
	if err != nil || n <= 0 {
		o.failed++
		if o.failed == 1 || o.failed%100 == 0 {
			o.log.Warn().Err(err).Uint32("failed", o.failed).Int("bytes", len(payload)).
				Uint8("toc_byte", payload[0]).Msg("opus decode failed; emitting silence")
		}
		return make([]float32, FrameSamples)
	}
	return append([]float32(nil), o.pcm[:n]...)
}

// newAudioEncoder is the 1:1 media loop's encoder for codec.
func newAudioEncoder(codec AudioCodec, log zerolog.Logger) (audioFrameEncoder, error) {
	if codec == AudioCodecOpus {
		return newOpusFrameEncoder()
	}
	return mlow.NewMlowEncoder(mlow.WithLogger(log)), nil
}

// newAudioDecoderFactory is the 1:1 media loop's decoder factory for codec. If an
// Opus decoder cannot be built (it allocates nothing that can fail today) the
// factory falls back to MLow and says so: a silent call is worse than a logged one.
func newAudioDecoderFactory(codec AudioCodec, log zerolog.Logger) func() participantAudioDecoder {
	if codec == AudioCodecOpus {
		return func() participantAudioDecoder {
			dec, err := newOpusFrameDecoder(log)
			if err != nil {
				log.Error().Err(err).Msg("opus decoder unavailable; decoding MLow")
				return mlow.NewMlowDecoder(mlow.WithLogger(log))
			}
			return dec
		}
	}
	return func() participantAudioDecoder {
		return mlow.NewMlowDecoder(mlow.WithLogger(log))
	}
}
