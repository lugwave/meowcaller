package meowcaller

import (
	"context"
	"errors"
	"net"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// goroutinesIn counts the live goroutines with fn in their stack.
func goroutinesIn(fn string) int {
	buf := make([]byte, 1<<20)
	n := 0
	for _, g := range strings.Split(string(buf[:runtime.Stack(buf, true)]), "\n\n") {
		if strings.Contains(g, fn) {
			n++
		}
	}
	return n
}

func waitGone(t *testing.T, what, fn string, d time.Duration) {
	t.Helper()
	deadline := time.Now().Add(d)
	for goroutinesIn(fn) > 0 {
		if time.Now().After(deadline) {
			t.Fatalf("%s: %d goroutine(s) still in %s %s after the call ended", what, goroutinesIn(fn), fn, d)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// The relay stays up and says nothing after the call ends: the media loop and
// the per-relay reader must still go away, answered or not.
func TestMediaReleasesAQuietRelayWhenTheCallEnds(t *testing.T) {
	for _, answered := range []bool{false, true} {
		name := "ringing"
		if answered {
			name = "answered"
		}
		t.Run(name, func(t *testing.T) {
			fr := startFakeRelay(t)
			stop := make(chan struct{})
			defer close(stop)
			tl := tallyRelay(fr, stop)
			eng, call := earlyMediaEngine(t, fr, EarlyMediaHoldAudio)
			eng.maybeStartMedia("CID")
			deadline := time.Now().Add(5 * time.Second)
			for {
				if stun, _, _ := tl.snapshot(); stun > 0 {
					break
				}
				if time.Now().After(deadline) {
					t.Fatal("media never reached the relay")
				}
				time.Sleep(10 * time.Millisecond)
			}
			if answered {
				if err := eng.answer(call); err != nil {
					t.Fatalf("answer: %v", err)
				}
			}
			time.Sleep(200 * time.Millisecond)
			eng.finishCall("CID", "timeout")
			waitGone(t, "media loop", ".runMedia(", 3*time.Second)
			waitGone(t, "relay reader", ".guardedReadLoop(", 3*time.Second)
		})
	}
}

// slowRelay forwards UDP to a fake relay only after open is closed, so the
// connect outlives the call that asked for it.
func slowRelay(t *testing.T, fr *fakeRelay, open <-chan struct{}) *net.UDPAddr {
	t.Helper()
	front, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	back, err := net.DialUDP("udp", nil, fr.addr)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = front.Close(); _ = back.Close() })
	var client atomic.Pointer[net.UDPAddr]
	go func() {
		buf := make([]byte, 2048)
		for {
			n, from, err := front.ReadFromUDP(buf)
			if err != nil {
				return
			}
			client.Store(from)
			<-open
			_, _ = back.Write(buf[:n])
		}
	}()
	go func() {
		buf := make([]byte, 2048)
		for {
			n, err := back.Read(buf)
			if errors.Is(err, net.ErrClosed) {
				return
			}
			if to := client.Load(); err == nil && to != nil {
				_, _ = front.WriteToUDP(buf[:n], to)
			}
		}
	}()
	return front.LocalAddr().(*net.UDPAddr)
}

// A call that ends while a relay is still connecting closes that connection
// when it completes.
func TestRelayThatConnectsAfterTheCallEndedIsClosed(t *testing.T) {
	fr := startFakeRelay(t)
	open := make(chan struct{})
	addr := slowRelay(t, fr, open)
	eng, _, _ := testEngineWithIncomingCall()
	rd := &relayData{relayKeyASCII: []byte("k"), relayTokens: [][]byte{[]byte("t")}}
	ep := &relayEndpoint{relayName: "slow", addresses: []relayAddress{{ipv4: "127.0.0.1", port: uint16(addr.Port)}}}
	ctx, cancel := context.WithCancel(context.Background())
	errc := make(chan error, 1)
	go func() {
		_, _, err := eng.connectOneRelay(ctx, rd, ep, [9]uint32{})
		errc <- err
	}()
	time.Sleep(200 * time.Millisecond)
	cancel()
	if err := <-errc; !errors.Is(err, context.Canceled) {
		t.Fatalf("connect returned %v, want context canceled", err)
	}
	close(open)
	select {
	case <-fr.ready:
	case <-time.After(10 * time.Second):
		t.Fatal("the late connect never completed")
	}
	select {
	case <-fr.gone:
	case <-time.After(3 * time.Second):
		t.Fatal("the late connection is still open")
	}
}

type panickingCloser struct{}

func (panickingCloser) Close() error { panic("boom") }

func TestPanicWhileClosingTheRelayIsRecovered(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	release := closeRelayWhenDone(ctx, panickingCloser{})
	cancel()
	time.Sleep(20 * time.Millisecond)
	release()
}
