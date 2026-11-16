package signaling

import (
	"bytes"
	"testing"
)

// The blobs whatsapp-rust derives with without_mlow_capability (call.rs): only byte 5
// changes, 0xbb -> 0x3b.
func TestStandardOpusCapabilities(t *testing.T) {
	wantOffer := []byte{0x01, 0x05, 0xf7, 0x09, 0xe0, 0x3b, 0x13}
	wantPre := []byte{0x01, 0x05, 0xf7, 0x09, 0xe0, 0x3b, 0x07}
	if !bytes.Equal(CapabilityStandardOpusOffer, wantOffer) {
		t.Fatalf("offer % x, want % x", CapabilityStandardOpusOffer, wantOffer)
	}
	if !bytes.Equal(CapabilityStandardOpusPreaccept, wantPre) {
		t.Fatalf("preaccept % x, want % x", CapabilityStandardOpusPreaccept, wantPre)
	}
	// The MLow blobs are untouched (WithoutMlowCapability copies).
	if CapabilityOffer[5] != 0xbb || CapabilityPreaccept[5] != 0xbb {
		t.Fatalf("MLow blobs were modified: % x / % x", CapabilityOffer, CapabilityPreaccept)
	}
}

func TestCapabilityHasMlow(t *testing.T) {
	cases := []struct {
		name string
		blob []byte
		want bool
	}{
		{"offer", CapabilityOffer, true},
		{"preaccept", CapabilityPreaccept, true},
		{"video offer", CapabilityVideoOffer, true},
		{"standard opus offer", CapabilityStandardOpusOffer, false},
		{"standard opus preaccept", CapabilityStandardOpusPreaccept, false},
		{"empty", nil, false},
		{"truncated", []byte{0x01, 0x05, 0xf7}, false},
		{"other version", []byte{0x00, 0x05, 0xf7, 0x09, 0xe0, 0xbb, 0x13}, false},
		{"length short of index 31", []byte{0x01, 0x03, 0xf7, 0x09, 0xe0, 0xbb}, false},
	}
	for _, c := range cases {
		if got := CapabilityHasMlow(c.blob); got != c.want {
			t.Errorf("%s: CapabilityHasMlow(% x) = %v, want %v", c.name, c.blob, got, c.want)
		}
	}
}

func TestBuildPreacceptWithCapability(t *testing.T) {
	n := BuildPreacceptWithCapability("CID", peerJID(), creatorJID(), "WID", []string{"16000"}, false, CapabilityStandardOpusPreaccept)
	plain := BuildPreaccept("CID", peerJID(), creatorJID(), "WID", []string{"16000"}, false)
	if got, want := childTags(t, n), childTags(t, plain); len(got) != len(want) {
		t.Fatalf("children %v, want %v (only the blob may change)", got, want)
	}
	action := contentNodes(t, n)[0]
	capNode, ok := getChild(t, action, "capability")
	if !ok {
		t.Fatal("no <capability>")
	}
	if capNode.Attrs["ver"] != "1" || !bytes.Equal(capNode.Content.([]byte), CapabilityStandardOpusPreaccept) {
		t.Fatalf("capability ver=%v % x", capNode.Attrs["ver"], capNode.Content)
	}
	// The default builder still sends the MLow blob.
	plainCap, _ := getChild(t, contentNodes(t, plain)[0], "capability")
	if !bytes.Equal(plainCap.Content.([]byte), CapabilityPreaccept) {
		t.Fatalf("default preaccept capability % x", plainCap.Content)
	}
}
