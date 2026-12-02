package p2p

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/labstack/echo/v5"
	csmap "github.com/mhmtszr/concurrent-swiss-map"
)

const (
	debugHandshakeTimeout = 10 * time.Second
	debugHostWriteTimeout = 5 * time.Second
	debugRoomIDTimeout    = 5 * time.Second
)

// DebugSignalingServer is a server that runs on a remote box somewhere,
// and both clients and hosts talk to it.
//
// It is barebones, but is good for development purposes.
//
// It generates a 6 character room ID that can be shared with clients who want to join.
type DebugSignalingServer struct {
	rooms *csmap.CsMap[string, *debugsrvRoom]
}

type debugsrvMsg struct {
	NetworkID string `json:"network_id"`
	SDP       string `json:"sdp"`
}

type debugsrvRoom struct {
	ctx  context.Context
	host *websocket.Conn

	// offers waiting to be forwarded to the host.
	offers chan debugsrvMsg

	// clients waiting for an answer, keyed by network id.
	mu      sync.Mutex
	pending map[string]chan debugsrvMsg
}

// addPending registers a reply channel for networkID. It returns false if
// another client is already waiting with the same network id.
func (r *debugsrvRoom) addPending(networkID string, ch chan debugsrvMsg) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.pending[networkID]; exists {
		return false
	}
	r.pending[networkID] = ch
	return true
}

// removePending removes networkID, but only if it still maps to ch.
func (r *debugsrvRoom) removePending(networkID string, ch chan debugsrvMsg) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.pending[networkID] == ch {
		delete(r.pending, networkID)
	}
}

// takePending removes and returns the reply channel for networkID.
func (r *debugsrvRoom) takePending(networkID string) (chan debugsrvMsg, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	ch, ok := r.pending[networkID]
	if ok {
		delete(r.pending, networkID)
	}
	return ch, ok
}

func (s *DebugSignalingServer) roomExists(roomID string) bool { return s.rooms.Has(roomID) }

func (s *DebugSignalingServer) generateRoomID() string { return rand.Text()[:6] }

func (s *DebugSignalingServer) registerHandlers(e *echo.Echo) {

	e.POST("/:roomId/join/:networkId", func(c *echo.Context) error {
		roomID, networkID := c.Param("roomId"), c.Param("networkId")
		// read SDP offer
		sdp, err := io.ReadAll(c.Request().Body)
		if err != nil {
			return c.NoContent(http.StatusBadRequest)
		}
		// check if room exists
		room, ok := s.rooms.Load(roomID)
		if !ok {
			return c.String(http.StatusNotFound, "room not found")
		}
		// register a reply channel so the host can send us an answer.
		replyCh := make(chan debugsrvMsg, 1)
		if !room.addPending(networkID, replyCh) {
			return c.String(http.StatusConflict, "network id already in use")
		}
		defer room.removePending(networkID, replyCh)

		timeout := time.NewTimer(debugHandshakeTimeout)
		defer timeout.Stop()

		// hand the offer to the host.
		select {
		case room.offers <- debugsrvMsg{NetworkID: networkID, SDP: string(sdp)}:
		case <-room.ctx.Done():
			return c.String(http.StatusForbidden, "room shutdown")
		case <-timeout.C:
			return c.String(http.StatusRequestTimeout, "handshake took too long")
		}

		// wait for answer or timeout.
		select {
		case response := <-replyCh:
			return c.Blob(http.StatusOK, "application/sdp", []byte(response.SDP))
		case <-timeout.C:
			return c.String(http.StatusRequestTimeout, "handshake took too long")
		case <-room.ctx.Done():
			return c.String(http.StatusForbidden, "room shutdown")
		}
	})

	e.GET("/host", func(c *echo.Context) error {
		conn, err := websocket.Accept(c.Response(), c.Request(), nil)
		if err != nil {
			return err
		}
		defer conn.CloseNow()
		// create room context.
		ctx, cancel := context.WithCancel(c.Request().Context())
		defer cancel()

		// create and store room, retrying on the (unlikely) id collision.
		r := &debugsrvRoom{
			host:    conn,
			ctx:     ctx,
			offers:  make(chan debugsrvMsg, 1),
			pending: map[string]chan debugsrvMsg{},
		}
		var roomID string
		for {
			roomID = s.generateRoomID()
			if !s.rooms.Has(roomID) {
				break
			}
		}
		s.rooms.Store(roomID, r)
		defer s.rooms.Delete(roomID)

		// send the room id to host
		{
			wctx, wcancel := context.WithTimeout(ctx, 2*time.Second)
			err := conn.Write(wctx, websocket.MessageText, []byte(roomID))
			wcancel()
			if err != nil {
				return nil
			}
		}

		// forward incoming offers to the host. This is the only writer
		// after the room id was sent. Note r.offers is never closed, since
		// join handlers may still be sending on it.
		go func() {
			for {
				select {
				case <-ctx.Done():
					return
				case offer := <-r.offers:
					wctx, wcancel := context.WithTimeout(ctx, debugHostWriteTimeout)
					err := wsjson.Write(wctx, conn, offer)
					wcancel()
					if err != nil {
						cancel() // host is unreachable: shut the room down.
						return
					}
				}
			}
		}()

		// read incoming answers from host and send them to the waiting client.
		for {
			var message debugsrvMsg
			if err := wsjson.Read(ctx, conn, &message); err != nil {
				return err
			}
			reply, ok := r.takePending(message.NetworkID)
			if !ok {
				// unknown or already-timed-out client: ignore.
				continue
			}
			reply <- message // buffered (1) and only ever sent to once.
		}
	})
}

// Serve listens on addr and blocks until the server fails.
func (s *DebugSignalingServer) Serve(addr string) error {
	return s.ServeContext(context.Background(), addr)
}

// ServeContext is like Serve, but shuts the server (and all rooms) down when
// ctx is cancelled, returning nil in that case.
func (s *DebugSignalingServer) ServeContext(ctx context.Context, addr string) error {
	e := echo.New()
	s.rooms = csmap.New[string, *debugsrvRoom]()
	s.registerHandlers(e)

	l, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	srv := &http.Server{
		Handler: e,
		// request contexts (and so room contexts) derive from ctx, which
		// closes hijacked websocket rooms on shutdown too.
		BaseContext: func(net.Listener) context.Context { return ctx },
	}
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()
	if err := srv.Serve(l); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

type offererFunc func(sdp string, networkId NetworkID) (sdpAnswer string, err error)

func (o offererFunc) Offer(sdp string, networkId NetworkID) (sdpAnswer string, err error) {
	return o(sdp, networkId)
}

// DebugJoinRoomOfferer returns an Offerer that joins roomId on the debug
// signaling server at serverAddr (host:port, no scheme).
func DebugJoinRoomOfferer(serverAddr, roomId string) (Offerer, error) {
	base, err := url.Parse("http://" + serverAddr)
	if err != nil {
		return nil, err
	}
	if base.Host == "" {
		return nil, fmt.Errorf("invalid server address %q", serverAddr)
	}

	return offererFunc(func(sdp string, networkId NetworkID) (sdpAnswer string, err error) {
		addr := fmt.Sprintf("http://%s/%s/join/%s",
			base.Host, url.PathEscape(roomId), url.PathEscape(string(networkId)))

		ctx, cancel := context.WithTimeout(context.Background(), debugHandshakeTimeout+2*time.Second)
		defer cancel()

		req, err := http.NewRequestWithContext(ctx, http.MethodPost, addr, strings.NewReader(sdp))
		if err != nil {
			return "", err
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return "", err
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return "", err
		}
		if resp.StatusCode != http.StatusOK {
			return "", errors.New(string(body))
		}
		return string(body), nil
	}), nil
}

// debugAnswerer connects to the debug signaling server.
// the Identity() method returns a 6 character room id.
type debugAnswerer struct {
	conn   *websocket.Conn
	ctx    context.Context
	cancel context.CancelFunc
	roomID string

	offers chan IncomingOffer
}

// Identity implements [Answerer].
// it return a 6 character room ID.
func (a *debugAnswerer) Identity() string { return a.roomID }

// Close implements [Answerer].
func (a *debugAnswerer) Close() error {
	defer a.cancel()
	return a.conn.Close(websocket.StatusNormalClosure, "connection closed")
}

// Answer implements [Answerer]. It blocks until an offer arrives or the
// answerer is closed.
func (a *debugAnswerer) Answer() (IncomingOffer, error) {
	select {
	case offer := <-a.offers:
		return offer, nil
	case <-a.ctx.Done():
		return IncomingOffer{}, net.ErrClosed
	}
}

// loopRead reads offers from the signaling server until the connection or
// context closes. It cancels the answerer's context on exit so that blocked
// Answer calls return.
func (a *debugAnswerer) loopRead() {
	defer a.cancel()
	for {
		var message debugsrvMsg
		if err := wsjson.Read(a.ctx, a.conn, &message); err != nil {
			return
		}
		offer := IncomingOffer{
			NetworkID: message.NetworkID,
			Offer:     message.SDP,
			SendAnswer: func(answer string) error {
				return wsjson.Write(a.ctx, a.conn, debugsrvMsg{
					NetworkID: message.NetworkID,
					SDP:       answer,
				})
			},
		}
		select {
		case a.offers <- offer:
		case <-a.ctx.Done():
			return
		}
	}
}

// DebugHostRoom hosts a room on a debug signaling server.
// the Identity() method returns a 6 character room id string
func DebugHostRoom(serverAddr string) (Answerer, error) {
	wsURL := fmt.Sprintf("ws://%s/host", serverAddr)
	ctx, cancel := context.WithCancel(context.Background())
	a := &debugAnswerer{
		ctx:    ctx,
		cancel: cancel,
		offers: make(chan IncomingOffer, 10),
	}

	// connect to signaling server as host
	conn, _, err := websocket.Dial(ctx, wsURL, nil)
	if err != nil {
		cancel()
		return nil, err
	}
	a.conn = conn

	// first message is the room id.
	rctx, rcancel := context.WithTimeout(ctx, debugRoomIDTimeout)
	defer rcancel()
	typ, msg, err := conn.Read(rctx)
	if err != nil {
		conn.CloseNow()
		cancel()
		return nil, err
	}
	if typ != websocket.MessageText {
		conn.CloseNow()
		cancel()
		return nil, errors.New("host: expected text frame containing room ID as first message")
	}
	a.roomID = string(msg)

	go a.loopRead()
	return a, nil
}
