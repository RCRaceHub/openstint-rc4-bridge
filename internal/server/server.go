// Package server is the TCP side of the bridge. Like a real AMB decoder it
// listens, clients connect, and it streams lines with no handshake.
package server

import (
	"net"
	"sync"
)

// Hub fans each line out to every connected client. A client that cannot keep
// up (its buffer is full) is dropped rather than slowing the others.
type Hub struct {
	mu      sync.Mutex
	clients map[chan string]struct{}
}

// New returns an empty hub.
func New() *Hub { return &Hub{clients: map[chan string]struct{}{}} }

// Broadcast sends line to all clients without blocking.
func (h *Hub) Broadcast(line string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for c := range h.clients {
		select {
		case c <- line:
		default:
			delete(h.clients, c)
			close(c)
		}
	}
}

// Clients reports how many clients are connected.
func (h *Hub) Clients() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.clients)
}

// Serve accepts connections until the listener is closed.
func (h *Hub) Serve(l net.Listener) error {
	for {
		conn, err := l.Accept()
		if err != nil {
			return err
		}
		go h.handle(conn)
	}
}

func (h *Hub) handle(conn net.Conn) {
	defer conn.Close()
	c := make(chan string, 256)
	h.mu.Lock()
	h.clients[c] = struct{}{}
	h.mu.Unlock()
	defer func() {
		h.mu.Lock()
		if _, ok := h.clients[c]; ok {
			delete(h.clients, c)
			close(c)
		}
		h.mu.Unlock()
	}()
	// Clients are read-only; notice a disconnect by reading until error.
	go func() {
		buf := make([]byte, 64)
		for {
			if _, err := conn.Read(buf); err != nil {
				conn.Close()
				return
			}
		}
	}()
	for line := range c {
		if _, err := conn.Write([]byte(line)); err != nil {
			return
		}
	}
}
