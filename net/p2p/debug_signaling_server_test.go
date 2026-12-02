package p2p_test

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"

	"game/net/p2p" 
)

type wireMsg struct {
	NetworkID string `json:"network_id"`
	SDP       string `json:"sdp"`
}

var roomIDRe = regexp.MustCompile(`^[A-Z2-7]{6}$`)

// startServer starts a DebugSignalingServer on a free port and waits until it
// accepts connections. Serve has no shutdown method, so it lives until the
// test process exits.
func startServer(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	l.Close()

	srv := &p2p.DebugSignalingServer{}
	go func() { _ = srv.Serve(addr) }()

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		c, err := net.DialTimeout("tcp", addr, 100*time.Millisecond)
		if err == nil {
			c.Close()
			return addr
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("server did not start in time")
	return ""
}

// dialHost connects a raw websocket host and returns it with its room ID.
func dialHost(t *testing.T, addr string) (*websocket.Conn, string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	conn, _, err := websocket.Dial(ctx, "ws://"+addr+"/host", nil)
	if err != nil {
		t.Fatalf("dial host: %v", err)
	}
	t.Cleanup(func() { conn.CloseNow() })

	typ, msg, err := conn.Read(ctx)
	if err != nil {
		t.Fatalf("read room id: %v", err)
	}
	if typ != websocket.MessageText {
		t.Fatalf("room id frame type = %v, want text", typ)
	}
	return conn, string(msg)
}

type joinResult struct {
	status      int
	contentType string
	body        string
	err         error
}

func postJoin(addr, roomID, networkID, sdp string) joinResult {
	url := fmt.Sprintf("http://%s/%s/join/%s", addr, roomID, networkID)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, strings.NewReader(sdp))
	if err != nil {
		return joinResult{err: err}
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return joinResult{err: err}
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	return joinResult{
		status:      resp.StatusCode,
		contentType: resp.Header.Get("Content-Type"),
		body:        string(b),
		err:         err,
	}
}

func TestServer_HostReceivesRoomID(t *testing.T) {
	addr := startServer(t)
	_, roomID := dialHost(t, addr)
	if !roomIDRe.MatchString(roomID) {
		t.Fatalf("room id %q does not match %v", roomID, roomIDRe)
	}
}

func TestServer_RoomIDsAreUnique(t *testing.T) {
	addr := startServer(t)
	seen := map[string]bool{}
	for i := 0; i < 20; i++ {
		_, id := dialHost(t, addr)
		if seen[id] {
			t.Fatalf("duplicate room id %q", id)
		}
		seen[id] = true
	}
}

func TestServer_JoinUnknownRoom(t *testing.T) {
	addr := startServer(t)
	res := postJoin(addr, "NOROOM", "net-1", "offer")
	if res.err != nil {
		t.Fatal(res.err)
	}
	if res.status != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", res.status)
	}
	if !strings.Contains(res.body, "room not found") {
		t.Fatalf("body = %q, want it to mention 'room not found'", res.body)
	}
}

func TestServer_FullHandshake(t *testing.T) {
	addr := startServer(t)
	host, roomID := dialHost(t, addr)

	resCh := make(chan joinResult, 1)
	go func() { resCh <- postJoin(addr, roomID, "net-1", "v=0 client-offer") }()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var offer wireMsg
	if err := wsjson.Read(ctx, host, &offer); err != nil {
		t.Fatalf("host read offer: %v", err)
	}
	if offer.NetworkID != "net-1" || offer.SDP != "v=0 client-offer" {
		t.Fatalf("offer = %+v", offer)
	}

	if err := wsjson.Write(ctx, host, wireMsg{NetworkID: offer.NetworkID, SDP: "v=0 host-answer"}); err != nil {
		t.Fatalf("host write answer: %v", err)
	}

	select {
	case res := <-resCh:
		if res.err != nil {
			t.Fatal(res.err)
		}
		if res.status != http.StatusOK {
			t.Fatalf("status = %d, body = %q", res.status, res.body)
		}
		if res.body != "v=0 host-answer" {
			t.Fatalf("body = %q", res.body)
		}
		if !strings.HasPrefix(res.contentType, "application/sdp") {
			t.Fatalf("content-type = %q", res.contentType)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("client never got an answer")
	}
}

func TestServer_ConcurrentClients(t *testing.T) {
	addr := startServer(t)
	host, roomID := dialHost(t, addr)

	const n = 8

	// Host: answer every offer with "answer:<offer sdp>".
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	go func() {
		for i := 0; i < n; i++ {
			var m wireMsg
			if err := wsjson.Read(ctx, host, &m); err != nil {
				return
			}
			_ = wsjson.Write(ctx, host, wireMsg{NetworkID: m.NetworkID, SDP: "answer:" + m.SDP})
		}
	}()

	var wg sync.WaitGroup
	errs := make(chan error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			id := fmt.Sprintf("net-%d", i)
			offer := fmt.Sprintf("offer-%d", i)
			res := postJoin(addr, roomID, id, offer)
			switch {
			case res.err != nil:
				errs <- res.err
			case res.status != http.StatusOK:
				errs <- fmt.Errorf("client %d: status %d body %q", i, res.status, res.body)
			case res.body != "answer:"+offer:
				errs <- fmt.Errorf("client %d: got %q, answers were crossed", i, res.body)
			}
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
}

func TestServer_HostDisconnectWhileClientWaiting(t *testing.T) {
	addr := startServer(t)
	host, roomID := dialHost(t, addr)

	resCh := make(chan joinResult, 1)
	go func() { resCh <- postJoin(addr, roomID, "net-1", "offer") }()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var offer wireMsg
	if err := wsjson.Read(ctx, host, &offer); err != nil {
		t.Fatal(err)
	}

	// Host goes away without answering.
	host.Close(websocket.StatusNormalClosure, "bye")

	select {
	case res := <-resCh:
		if res.err != nil {
			t.Fatal(res.err)
		}
		if res.status != http.StatusForbidden {
			t.Fatalf("status = %d, want 403 (room shutdown); body %q", res.status, res.body)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("client was not released after host disconnect")
	}
}

func TestServer_RoomRemovedAfterHostDisconnect(t *testing.T) {
	addr := startServer(t)
	host, roomID := dialHost(t, addr)
	host.Close(websocket.StatusNormalClosure, "bye")

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if postJoin(addr, roomID, "net-1", "offer").status == http.StatusNotFound {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("room still joinable after host disconnected")
}

func TestServer_HandshakeTimeout(t *testing.T) {
	if testing.Short() {
		t.Skip("takes ~10s")
	}
	addr := startServer(t)
	_, roomID := dialHost(t, addr) // host connects but never answers

	res := postJoin(addr, roomID, "net-1", "offer")
	if res.err != nil {
		t.Fatal(res.err)
	}
	if res.status != http.StatusRequestTimeout {
		t.Fatalf("status = %d, want 408", res.status)
	}
}

// ---- Client helpers: DebugHostRoom / DebugJoinRoomOfferer ----

func TestDebugHostRoom_ReturnsRoomID(t *testing.T) {
	addr := startServer(t)

	ans, err := p2p.DebugHostRoom(addr)
	if err != nil {
		t.Fatalf("DebugHostRoom: %v", err)
	}
	if !roomIDRe.MatchString(ans.Identity()) {
		t.Fatalf("Identity() = %q, want 6 char room id", ans.Identity())
	}
	if err := ans.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
}


// End-to-end: Offerer -> server -> Answerer.
func TestDebug_EndToEnd(t *testing.T) {
	addr := startServer(t)

	ans, err := p2p.DebugHostRoom(addr)
	if err != nil {
		t.Fatal(err)
	}
	defer ans.Close()

	go func() {
		in, err := ans.Answer()
		if err != nil {
			return
		}
		_ = in.SendAnswer("host-answer:" + in.Offer)
	}()

	off, err := p2p.DebugJoinRoomOfferer(addr, ans.Identity())
	if err != nil {
		t.Fatal(err)
	}

	type result struct {
		sdp string
		err error
	}
	ch := make(chan result, 1)
	go func() {
		sdp, err := off.Offer("client-offer", "net-1")
		ch <- result{sdp, err}
	}()

	select {
	case r := <-ch:
		if r.err != nil {
			t.Fatal(r.err)
		}
		if r.sdp != "host-answer:client-offer" {
			t.Fatalf("answer = %q", r.sdp)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("end-to-end handshake timed out")
	}
}
