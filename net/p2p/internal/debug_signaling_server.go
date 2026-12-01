package p2p

import (
	"context"
	"crypto/rand"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/labstack/echo/v5"
	csmap "github.com/mhmtszr/concurrent-swiss-map"
)

// DebugSignalingServer is a server that runs on a remote box somewhere,
// and both clients and hosts talk to it.
//
// It is barebones, but is good for development purposes.
//
// It generates a 6 character room ID that can be shared with clients who want to join.
type DebugSignalingServer struct {
	rooms *csmap.CsMap[string, *room]
}
type Message struct {
	NetworkID string `json:"network_id"`
	SDP       string `json:"sdp"`
}
type Client struct {
	Offer Message
	reply chan<- Message
}
type room struct {
	ctx  context.Context
	host *websocket.Conn

	clients chan Client
}

func (s *DebugSignalingServer) roomExists(roomID string) bool { return s.rooms.Has(roomID) }

func (s *DebugSignalingServer) generateRoomID() string { return rand.Text()[:6] }

func (s *DebugSignalingServer) registerHandlers(e *echo.Echo) {

	e.POST("/{roomId}/join/{networkId}", func(c *echo.Context) error {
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
		// create reply channel so host can send us an answer.
		replyCh := make(chan Message, 1)
		room.clients <- Client{Offer: Message{NetworkID: networkID, SDP: string(sdp)}, reply: replyCh}

		// wait for answer or timeout.
		select {
		// host replied in time.
		case response := <-replyCh:
			return c.Blob(http.StatusOK, "application/sdp", []byte(response.SDP))
		// host took too long or the room closed.
		case <-time.After(time.Second * 10):
			return c.NoContent(http.StatusRequestTimeout)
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

		// create room.
		r := &room{
			host:    conn,
			ctx:     ctx,
			clients: make(chan Client, 1),
		}
		// make sure the reader goroutine doesn't leak.
		defer close(r.clients)
		// store room.
		roomID := s.generateRoomID()
		s.rooms.Store(roomID, r)
		defer s.rooms.Delete(roomID)

		// send the room id to host
		{
			ctx, cancel := context.WithTimeout(ctx, time.Second*2)
			err := conn.Write(ctx, websocket.MessageText, []byte(roomID))
			cancel()
			if err != nil {
				return nil
			}
		}

		// cache from network id to client.
		var mu sync.Mutex
		toReply := map[string]chan<- Message{}

		// read incoming offers, and send them to host while
		// caching the reply channel so we can send the reply
		// to the client.
		go func() {
			for client := range r.clients {
				// cache the reply channel first
				mu.Lock()
				toReply[client.Offer.NetworkID] = client.reply
				mu.Unlock()
				// write send the offer to the host.
				ctx, cancel := context.WithTimeout(ctx, time.Second*5)
				err := wsjson.Write(ctx, conn, client.Offer)
				cancel()
				if err != nil {
					return
				}
			}
		}()
		// read incoming answers from host and send them to client,
		// using cached reply channel.
		for {
			// read incoming answer.
			var message Message
			if err := wsjson.Read(ctx, conn, &message); err != nil {
				return err
			}
			// get the cached reply channel.
			mu.Lock()
			reply, ok := toReply[message.NetworkID]
			mu.Unlock()
			if !ok {
				panic("host: sent invalid NetworkID of a client that does not exist in toReply map " + message.NetworkID)
			}
			//send the answer to client
			reply <- message
		}
	})
}

func (s *DebugSignalingServer) Serve(addr string) error {
	e := echo.New()
	s.rooms = csmap.New[string, *room]()
	s.registerHandlers(e)
	return e.Start(addr)
}

// host a room on a debug signaling server
func DebugHostRoom(url string) {
	ctx, cancel := context.WithCancel(context.Background())
	websocket.Dial(ctx, url, nil)
	
}
