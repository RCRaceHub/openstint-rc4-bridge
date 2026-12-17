package server

import (
	"bufio"
	"net"
	"testing"
	"time"
)

func TestBroadcastReachesClient(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	h := New()
	go h.Serve(l)
	conn, err := net.Dial("tcp", l.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	deadline := time.Now().Add(2 * time.Second)
	for h.Clients() == 0 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	h.Broadcast("\x01#\thello\r\n")
	conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	got, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil || got != "\x01#\thello\r\n" {
		t.Fatalf("%q %v", got, err)
	}
}

func TestSlowClientIsDropped(t *testing.T) {
	h := New()
	c := make(chan string, 1)
	h.clients[c] = struct{}{}
	h.Broadcast("a")
	h.Broadcast("b") // buffer of 1 is full, client is dropped
	if h.Clients() != 0 {
		t.Fatal("slow client not dropped")
	}
}
