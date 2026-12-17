// Command openstint-rc4-bridge subscribes to an OpenStint decoder and
// re-serves its passings as AMB RC-4 text on a TCP port, so software that only
// speaks that format can use OpenStint hardware.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"sync"
	"time"

	"github.com/RCRaceHub/openstint-rc4-bridge/internal/openstint"
	"github.com/RCRaceHub/openstint-rc4-bridge/internal/rc4"
	"github.com/RCRaceHub/openstint-rc4-bridge/internal/server"
	"github.com/go-zeromq/zmq4"
)

// version is set at release build time with -ldflags "-X main.version=...".
var version = "dev"

func main() {
	src := flag.String("openstint", "tcp://127.0.0.1:5556", "OpenStint ZeroMQ publisher")
	listen := flag.String("listen", ":5100", "address to serve RC-4 text on")
	id := flag.Uint("decoder-id", 20, "decoder id written in every record")
	sFloor := flag.Float64("strength-floor-db", -100, "RSSI in dB that maps to strength 0 (0 dB is 255)")
	nFloor := flag.Float64("noise-floor-db", -100, "noise in dBFS that maps to noise 0 (0 dB is 255)")
	showVersion := flag.Bool("version", false, "print the version and exit")
	flag.Parse()
	if *showVersion {
		fmt.Println(version)
		return
	}

	hub := server.New()
	l, err := net.Listen("tcp", *listen)
	if err != nil {
		log.Fatal(err)
	}
	go func() { log.Fatal(hub.Serve(l)) }()

	var mu sync.Mutex // guards enc: passings and the 5 s heartbeat both write
	enc := rc4.NewEncoder()
	enc.DecoderID = uint32(*id)
	enc.StrengthFloorDB, enc.NoiseFloorDB = *sFloor, *nFloor
	noise := -80.0 // last noise reading from OpenStint "S" messages

	go func() {
		for range time.Tick(5 * time.Second) {
			mu.Lock()
			line := enc.Status(noise)
			mu.Unlock()
			hub.Broadcast(line)
		}
	}()

	log.Printf("OpenStint %s -> RC-4 text on %s", *src, *listen)
	for { // the zmq4 subscriber does not survive a lost link, so build a new one
		err := subscribe(*src, func(frame string) {
			v, err := openstint.Parse(frame)
			if err != nil {
				if !errors.Is(err, openstint.ErrSkip) {
					log.Printf("skipped: %v", err)
				}
				return
			}
			mu.Lock()
			defer mu.Unlock()
			switch m := v.(type) {
			case *openstint.Passing:
				hub.Broadcast(enc.Passing(m.TimestampMs, m.TransponderID, m.RSSI, m.Hits))
			case *openstint.Status:
				noise = m.NoisePower
			}
		})
		log.Printf("OpenStint link lost (%v); retrying in 2s", err)
		time.Sleep(2 * time.Second)
	}
}

// silenceLimit is how long the link may be quiet before it is treated as dead.
// OpenStint sends a status line about once a second, so silence means a lost link
// (for example a pulled cable, which never sends a TCP reset).
const silenceLimit = 10 * time.Second

// subscribe connects, then calls handle for every message frame until the
// link fails or goes silent.
func subscribe(addr string, handle func(string)) error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	sub := zmq4.NewSub(ctx)
	defer sub.Close()
	if err := sub.Dial(addr); err != nil {
		return err
	}
	if err := sub.SetOption(zmq4.OptionSubscribe, ""); err != nil {
		return err
	}
	type result struct {
		msg zmq4.Msg
		err error
	}
	for {
		ch := make(chan result, 1)
		go func() { m, e := sub.Recv(); ch <- result{m, e} }()
		select {
		case r := <-ch:
			if r.err != nil {
				return r.err
			}
			for _, f := range r.msg.Frames {
				handle(string(f))
			}
		case <-time.After(silenceLimit):
			return errors.New("no data from OpenStint for 10 s")
		}
	}
}
