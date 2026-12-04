package service

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

type MessageKind int

const (
	// Requests
	PlaceBid MessageKind = iota

	// Ok / Success
	SuccessfullyPlaceBid

	// Errors
	FailedToPlaceBid
	InvalidJSON

	// Info
	NewBidPlaced
	AuctionFinished
)

type Message struct {
	Message string      `json:"message,omitempty"`
	Amount  int         `json:"amount,omitempty"`
	Kind    MessageKind `json:"kind"`
	UserId  uuid.UUID   `json:"user_id,omitempty"`
}

type AuctionLobby struct {
	sync.Mutex
	Rooms map[uuid.UUID]*AuctionRoom
}

type AuctionRoom struct {
	Id         uuid.UUID
	Context    context.Context
	Broadcast  chan Message
	Register   chan *Client
	Unregister chan *Client
	Clients    map[uuid.UUID]*Client

	BidsService BidsService
}

func (r *AuctionRoom) registerClient(c *Client) {
	slog.Info("New user Connected", "Client", c)
	r.Clients[c.UserId] = c
}

func (r *AuctionRoom) unregisterClient(c *Client) {
	slog.Info("New user Disconnected", "Client", c)
	delete(r.Clients, c.UserId)
}

func (r *AuctionRoom) broadcastMessage(m Message) {
	slog.Info("New message received", "RoomId", r.Id, "message", m.Message, "user_id", m.UserId)

	switch m.Kind {
	case PlaceBid:
		bid, err := r.BidsService.PlaceBid(r.Context, r.Id, m.UserId, m.Amount)

		if err != nil {
			if errors.Is(err, ErrBidIsTooLow) {
				if client, ok := r.Clients[m.UserId]; ok {
					client.Send <- Message{Kind: FailedToPlaceBid, Message: ErrBidIsTooLow.Error(), UserId: m.UserId}
				}
			}

			return
		}

		if client, ok := r.Clients[m.UserId]; ok {
			client.Send <- Message{Kind: SuccessfullyPlaceBid, Message: "Your bid was successfully placed."}
		}

		newBidMessage := Message{Kind: NewBidPlaced, Message: "A new bid was placed.", Amount: int(bid.BidAmount), UserId: m.UserId}

		for id, client := range r.Clients {
			if id == m.UserId {
				continue
			}

			client.Send <- newBidMessage
		}
	case InvalidJSON:
		client, ok := r.Clients[m.UserId]

		if !ok {
			slog.Info("client not found in hashmap", "user_id", m.UserId)
			return
		}

		client.Send <- m
	}
}

func (r *AuctionRoom) Run() {
	defer func() {
		close(r.Broadcast)
		close(r.Register)
		close(r.Unregister)
	}()

	for {
		select {
		case client := <-r.Register:
			r.registerClient(client)
		case client := <-r.Unregister:
			r.unregisterClient(client)
		case message := <-r.Broadcast:
			r.broadcastMessage(message)
		case <-r.Context.Done():
			slog.Info("Auction has ended.", "auctionId", r.Id)
			newBidMessage := Message{Kind: AuctionFinished, Message: "Auction has been finished."}
			for _, client := range r.Clients {
				client.Send <- newBidMessage
			}
			return
		}
	}
}

func NewAuctionRoom(ctx context.Context, id uuid.UUID, bidsService BidsService) *AuctionRoom {
	return &AuctionRoom{
		Id:          id,
		Broadcast:   make(chan Message),
		Register:    make(chan *Client),
		Unregister:  make(chan *Client),
		Clients:     make(map[uuid.UUID]*Client),
		Context:     ctx,
		BidsService: bidsService,
	}
}

type Client struct {
	Room   *AuctionRoom
	Coon   *websocket.Conn
	Send   chan Message
	UserId uuid.UUID
}

func NewClient(room *AuctionRoom, conn *websocket.Conn, userId uuid.UUID) *Client {
	return &Client{
		Room:   room,
		Coon:   conn,
		Send:   make(chan Message, 512),
		UserId: userId,
	}
}

const (
	maxMessagesSize = 512
	readDeadline    = 60 * time.Second
	writeWait       = 10 * time.Second
	pingPeriod      = (readDeadline * 9) / 10
)

func (c *Client) ReadEventLoop() {
	defer func() {
		c.Room.Unregister <- c
		c.Coon.Close()
	}()

	c.Coon.SetReadLimit(maxMessagesSize)
	c.Coon.SetReadDeadline(time.Now().Add(readDeadline))
	c.Coon.SetPongHandler(func(string) error {
		c.Coon.SetReadDeadline(time.Now().Add(readDeadline))
		return nil
	})

	for {
		var m Message
		m.UserId = c.UserId
		err := c.Coon.ReadJSON(&m)

		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				slog.Error("Unexpected Close error", "error", err)
				return
			}

			c.Room.Broadcast <- Message{
				Kind:    InvalidJSON,
				Message: "this message must be a valid json.",
				UserId:  m.UserId,
			}
			continue
		}

		c.Room.Broadcast <- m
	}
}

func (c *Client) WriteEventLoop() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.Coon.Close()
	}()

	for {
		select {
		case message, ok := <-c.Send:
			if !ok {
				c.Coon.WriteJSON(Message{
					Kind:    websocket.CloseMessage,
					Message: "closing websocket conn.",
				})
				return
			}

			if message.Kind == AuctionFinished {
				close(c.Send)
				return
			}

			c.Coon.SetWriteDeadline(time.Now().Add(writeWait))

			err := c.Coon.WriteJSON(message)

			if err != nil {
				c.Room.Unregister <- c
				return
			}

		case <-ticker.C:
			c.Coon.SetWriteDeadline(time.Now().Add(writeWait))

			if err := c.Coon.WriteMessage(websocket.PingMessage, nil); err != nil {
				slog.Error("Unexpected write error.", "error", err)
			}

			c.Coon.Close()

		}
	}
}
