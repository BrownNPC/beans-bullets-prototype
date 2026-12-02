package p2p_test

import (
	"context"
	"errors"
	"fmt"
	"net"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"

	"game/net/p2p"
)

// Helpers here are prefixed "client" / suffixed distinctively so this file can
// live next to debug_signaling_server_test.go in the same p2p_test package.

type clientWireMsg struct {
	NetworkID string `json:"network_id"`
	SDP       string `json:"sdp"`
}

var clientRoomIDRe = regexp.MustCompile(`^[A-Z2-7]{6}$`)

// startClientTestServer runs a signaling server until the test ends (or until
// the returned stop func is called).
func startClientTestServer(t *testing.T) (addr string, stop func()) {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr = l.Addr().String()
	l.Close()

	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)

	srv := &p2p.DebugSignalingServer{}
	go func() { _ = srv.ServeContext(ctx, addr) }()

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		c, err := net.DialTimeout("tcp", addr, 100*time.Millisecond)
		if err == nil {
			c.Close()
			return addr, cancel
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("server did not start in time")
	return "", nil
}

func newTestAnswerer(t *testing.T, addr string) p2p.Answerer {
	t.Helper()
	ans, err := p2p.DebugHostRoom(addr)
	if err != nil {
		t.Fatalf("DebugHostRoom: %v", err)
	}
	t.Cleanup(func() { _ = ans.Close() })
	return ans
}

func newTestOfferer(t *testing.T, addr, roomID string) p2p.Offerer {
	t.Helper()
	off, err := p2p.DebugJoinRoomOfferer(addr, roomID)
	if err != nil {
		t.Fatalf("DebugJoinRoomOfferer: %v", err)
	}
	return off
}

// dialClientRawHost connects a raw websocket host (bypassing DebugHostRoom).
func dialClientRawHost(t *testing.T, addr string) (*websocket.Conn, string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	conn, _, err := websocket.Dial(ctx, "ws://"+addr+"/host", nil)
	if err != nil {
		t.Fatalf("dial raw host: %v", err)
	}
	t.Cleanup(func() { conn.CloseNow() })
	_, msg, err := conn.Read(ctx)
	if err != nil {
		t.Fatalf("read room id: %v", err)
	}
	return conn, string(msg)
}

type offerResult struct {
	sdp string
	err error
}

func offerAsync(off p2p.Offerer, sdp string, id string) <-chan offerResult {
	ch := make(chan offerResult, 1)
	go func() {
		ans, err := off.Offer(sdp, p2p.NetworkID(id))
		ch <- offerResult{ans, err}
	}()
	return ch
}

func awaitOffer(t *testing.T, ch <-chan offerResult, d time.Duration) offerResult {
	t.Helper()
	select {
	case r := <-ch:
		return r
	case <-time.After(d):
		t.Fatalf("Offer did not return within %v", d)
		return offerResult{}
	}
}

type answerResult struct {
	offer p2p.IncomingOffer
	err   error
}

func answerAsync(ans p2p.Answerer) <-chan answerResult {
	ch := make(chan answerResult, 1)
	go func() {
		o, err := ans.Answer()
		ch <- answerResult{o, err}
	}()
	return ch
}

func awaitAnswer(t *testing.T, ch <-chan answerResult, d time.Duration) answerResult {
	t.Helper()
	select {
	case r := <-ch:
		return r
	case <-time.After(d):
		t.Fatalf("Answer did not return within %v", d)
		return answerResult{}
	}
}

// ---------------------------------------------------------------------------
// DebugHostRoom / Answerer
// ---------------------------------------------------------------------------

func TestDebugHostRoom_IdentityAndClose(t *testing.T) {
	addr, _ := startClientTestServer(t)

	ans, err := p2p.DebugHostRoom(addr)
	if err != nil {
		t.Fatal(err)
	}
	if !clientRoomIDRe.MatchString(ans.Identity()) {
		t.Fatalf("Identity() = %q, want 6 char room id", ans.Identity())
	}
	if err := ans.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
}

func TestDebugHostRoom_DistinctRoomIDs(t *testing.T) {
	addr, _ := startClientTestServer(t)
	seen := map[string]bool{}
	for i := 0; i < 10; i++ {
		id := newTestAnswerer(t, addr).Identity()
		if seen[id] {
			t.Fatalf("duplicate room id %q", id)
		}
		seen[id] = true
	}
}

func TestDebugHostRoom_UnreachableServer(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	l.Close()

	ans, err := p2p.DebugHostRoom(addr)
	if err == nil {
		ans.Close()
		t.Fatal("expected error dialing a dead server")
	}
	if ans != nil {
		t.Fatalf("expected nil Answerer on error, got %v", ans)
	}
}

func TestDebugHostRoom_AnswerReceivesOfferAndSendsAnswer(t *testing.T) {
	addr, _ := startClientTestServer(t)
	ans := newTestAnswerer(t, addr)
	off := newTestOfferer(t, addr, ans.Identity())

	res := offerAsync(off, "v0 client-offer", "net-1")

	r := awaitAnswer(t, answerAsync(ans), 5*time.Second)
	if r.err != nil {
		t.Fatalf("Answer: %v", r.err)
	}
	if string(r.offer.NetworkID) != "net-1" {
		t.Fatalf("NetworkID = %q, want net-1", r.offer.NetworkID)
	}
	if r.offer.Offer != "v0 client-offer" {
		t.Fatalf("Offer = %q", r.offer.Offer)
	}
	if err := r.offer.SendAnswer("v0 host-answer"); err != nil {
		t.Fatalf("SendAnswer: %v", err)
	}

	got := awaitOffer(t, res, 5*time.Second)
	if got.err != nil {
		t.Fatalf("Offer: %v", got.err)
	}
	if got.sdp != "v0 host-answer" {
		t.Fatalf("answer = %q", got.sdp)
	}
}

func TestDebugHostRoom_AnswerBlocksUntilOffer(t *testing.T) {
	addr, _ := startClientTestServer(t)
	ans := newTestAnswerer(t, addr)

	ansCh := answerAsync(ans)
	select {
	case r := <-ansCh:
		t.Fatalf("Answer returned before any offer: %+v", r)
	case <-time.After(150 * time.Millisecond):
	}

	off := newTestOfferer(t, addr, ans.Identity())
	_ = offerAsync(off, "late-offer", "net-1")

	r := awaitAnswer(t, ansCh, 5*time.Second)
	if r.err != nil {
		t.Fatalf("Answer: %v", r.err)
	}
	if r.offer.Offer != "late-offer" {
		t.Fatalf("Offer = %q", r.offer.Offer)
	}
}

func TestDebugHostRoom_QueuedOffersAreDeliveredInOrder(t *testing.T) {
	addr, _ := startClientTestServer(t)
	ans := newTestAnswerer(t, addr)
	off := newTestOfferer(t, addr, ans.Identity())

	// Offers arrive before anyone calls Answer; they must be buffered.
	_ = offerAsync(off, "offer-a", "net-a")
	time.Sleep(100 * time.Millisecond)
	_ = offerAsync(off, "offer-b", "net-b")
	time.Sleep(100 * time.Millisecond)

	for _, want := range []string{"offer-a", "offer-b"} {
		r := awaitAnswer(t, answerAsync(ans), 5*time.Second)
		if r.err != nil {
			t.Fatalf("Answer: %v", r.err)
		}
		if r.offer.Offer != want {
			t.Fatalf("Offer = %q, want %q", r.offer.Offer, want)
		}
	}
}

func TestDebugHostRoom_CloseUnblocksAnswer(t *testing.T) {
	addr, _ := startClientTestServer(t)
	ans := newTestAnswerer(t, addr)

	ansCh := answerAsync(ans)
	time.Sleep(100 * time.Millisecond)
	if err := ans.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	r := awaitAnswer(t, ansCh, 3*time.Second)
	if !errors.Is(r.err, net.ErrClosed) {
		t.Fatalf("Answer err = %v, want net.ErrClosed", r.err)
	}
}

func TestDebugHostRoom_AnswerAfterClose(t *testing.T) {
	addr, _ := startClientTestServer(t)
	ans := newTestAnswerer(t, addr)
	if err := ans.Close(); err != nil {
		t.Fatal(err)
	}
	r := awaitAnswer(t, answerAsync(ans), 3*time.Second)
	if r.err == nil {
		t.Fatal("Answer after Close should return an error")
	}
}

func TestDebugHostRoom_ServerShutdownUnblocksAnswer(t *testing.T) {
	addr, stop := startClientTestServer(t)
	ans := newTestAnswerer(t, addr)

	ansCh := answerAsync(ans)
	time.Sleep(100 * time.Millisecond)
	stop() // server goes away

	r := awaitAnswer(t, ansCh, 5*time.Second)
	if r.err == nil {
		t.Fatal("Answer should fail once the signaling server is gone")
	}
}

func TestDebugHostRoom_CloseRemovesRoom(t *testing.T) {
	addr, _ := startClientTestServer(t)
	ans, err := p2p.DebugHostRoom(addr)
	if err != nil {
		t.Fatal(err)
	}
	off := newTestOfferer(t, addr, ans.Identity())
	_ = ans.Close()

	deadline := time.Now().Add(3 * time.Second)
	var last error
	for time.Now().Before(deadline) {
		_, last = off.Offer("offer", "net-1")
		if last != nil && strings.Contains(last.Error(), "room not found") {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("room still joinable after Close; last err = %v", last)
}

func TestDebugHostRoom_ConcurrentOffersGetOwnAnswers(t *testing.T) {
	addr, _ := startClientTestServer(t)
	ans := newTestAnswerer(t, addr)
	off := newTestOfferer(t, addr, ans.Identity())

	const n = 8

	// Host side: answer each offer with "answer:<offer>".
	go func() {
		for i := 0; i < n; i++ {
			in, err := ans.Answer()
			if err != nil {
				return
			}
			go func() { _ = in.SendAnswer("answer:" + in.Offer) }()
		}
	}()

	var wg sync.WaitGroup
	errs := make(chan error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			offer := fmt.Sprintf("offer-%d", i)
			res := awaitOffer(t, offerAsync(off, offer, fmt.Sprintf("net-%d", i)), 8*time.Second)
			switch {
			case res.err != nil:
				errs <- fmt.Errorf("client %d: %w", i, res.err)
			case res.sdp != "answer:"+offer:
				errs <- fmt.Errorf("client %d: got %q, answers were crossed", i, res.sdp)
			}
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
}

func TestDebugHostRoom_UnansweredOfferTimesOut(t *testing.T) {
	if testing.Short() {
		t.Skip("takes ~10s")
	}
	addr, _ := startClientTestServer(t)
	ans := newTestAnswerer(t, addr)
	off := newTestOfferer(t, addr, ans.Identity())

	// Host receives the offer but never calls SendAnswer.
	_ = offerAsync(off, "offer", "net-1")
	_ = awaitAnswer(t, answerAsync(ans), 5*time.Second)

	res := awaitOffer(t, offerAsync(off, "offer-2", "net-2"), 15*time.Second)
	if res.err == nil || !strings.Contains(res.err.Error(), "took too long") {
		t.Fatalf("err = %v, want handshake timeout", res.err)
	}
}

// ---------------------------------------------------------------------------
// DebugJoinRoomOfferer / Offerer
// ---------------------------------------------------------------------------

func TestDebugJoinRoomOfferer_InvalidAddress(t *testing.T) {
	for _, addr := range []string{"", "bad host:80", "%zz"} {
		if _, err := p2p.DebugJoinRoomOfferer(addr, "ABC234"); err == nil {
			t.Errorf("DebugJoinRoomOfferer(%q): expected error", addr)
		}
	}
}

func TestDebugJoinRoomOfferer_UnknownRoom(t *testing.T) {
	addr, _ := startClientTestServer(t)
	off := newTestOfferer(t, addr, "NOROOM")

	_, err := off.Offer("offer", "net-1")
	if err == nil || !strings.Contains(err.Error(), "room not found") {
		t.Fatalf("err = %v, want 'room not found'", err)
	}
}

func TestDebugJoinRoomOfferer_ServerDown(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	l.Close()

	off := newTestOfferer(t, addr, "ABC234")
	if _, err := off.Offer("offer", "net-1"); err == nil {
		t.Fatal("expected error when server is unreachable")
	}
}

// Each Offer call must send the NetworkID it was given.
func TestDebugJoinRoomOfferer_UsesPerCallNetworkID(t *testing.T) {
	addr, _ := startClientTestServer(t)
	host, roomID := dialClientRawHost(t, addr)
	off := newTestOfferer(t, addr, roomID)

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()

	for _, tc := range []struct{ id, sdp string }{
		{"id-one", "offer-1"},
		{"id-two", "offer-2"},
	} {
		res := offerAsync(off, tc.sdp, tc.id)

		var in clientWireMsg
		if err := wsjson.Read(ctx, host, &in); err != nil {
			t.Fatalf("host read: %v", err)
		}
		if in.NetworkID != tc.id || in.SDP != tc.sdp {
			t.Fatalf("host saw %+v, want id=%q sdp=%q", in, tc.id, tc.sdp)
		}
		if err := wsjson.Write(ctx, host, clientWireMsg{NetworkID: in.NetworkID, SDP: "ans-" + tc.id}); err != nil {
			t.Fatal(err)
		}
		got := awaitOffer(t, res, 5*time.Second)
		if got.err != nil || got.sdp != "ans-"+tc.id {
			t.Fatalf("got (%q, %v)", got.sdp, got.err)
		}
	}
}

func TestDebugJoinRoomOfferer_ReusableWithSameNetworkID(t *testing.T) {
	addr, _ := startClientTestServer(t)
	ans := newTestAnswerer(t, addr)
	off := newTestOfferer(t, addr, ans.Identity())

	go func() {
		for {
			in, err := ans.Answer()
			if err != nil {
				return
			}
			_ = in.SendAnswer("answer:" + in.Offer)
		}
	}()

	// Reusing a network id after its handshake completed must not hit "in use".
	for i := 0; i < 3; i++ {
		offer := fmt.Sprintf("offer-%d", i)
		res := awaitOffer(t, offerAsync(off, offer, "net-1"), 5*time.Second)
		if res.err != nil {
			t.Fatalf("handshake %d: %v", i, res.err)
		}
		if res.sdp != "answer:"+offer {
			t.Fatalf("handshake %d: got %q", i, res.sdp)
		}
	}
}

func TestDebugJoinRoomOfferer_DuplicateNetworkIDRejected(t *testing.T) {
	addr, _ := startClientTestServer(t)
	host, roomID := dialClientRawHost(t, addr)
	off := newTestOfferer(t, addr, roomID)

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()

	first := offerAsync(off, "offer-1", "dup")
	var in clientWireMsg
	if err := wsjson.Read(ctx, host, &in); err != nil {
		t.Fatalf("host read: %v", err)
	}

	// First handshake is still in flight, so the id is taken.
	_, err := off.Offer("offer-2", "dup")
	if err == nil || !strings.Contains(err.Error(), "already in use") {
		t.Fatalf("err = %v, want 'already in use'", err)
	}

	// The original handshake must be unaffected.
	if err := wsjson.Write(ctx, host, clientWireMsg{NetworkID: "dup", SDP: "ans"}); err != nil {
		t.Fatal(err)
	}
	got := awaitOffer(t, first, 5*time.Second)
	if got.err != nil || got.sdp != "ans" {
		t.Fatalf("first handshake got (%q, %v)", got.sdp, got.err)
	}
}

func TestDebugJoinRoomOfferer_HostDisconnectFailsOffer(t *testing.T) {
	addr, _ := startClientTestServer(t)
	host, roomID := dialClientRawHost(t, addr)
	off := newTestOfferer(t, addr, roomID)

	res := offerAsync(off, "offer", "net-1")

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	var in clientWireMsg
	if err := wsjson.Read(ctx, host, &in); err != nil {
		t.Fatal(err)
	}
	host.Close(websocket.StatusNormalClosure, "bye")

	got := awaitOffer(t, res, 5*time.Second)
	if got.err == nil || !strings.Contains(got.err.Error(), "room shutdown") {
		t.Fatalf("err = %v, want 'room shutdown'", got.err)
	}
}
