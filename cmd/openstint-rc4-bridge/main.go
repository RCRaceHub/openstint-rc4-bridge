// Command openstint-rc4-bridge subscribes to an OpenStint decoder and
// re-serves its passings as AMB RC-4 text on a TCP port, so software that only
// speaks that format can use OpenStint hardware.
package main

import (
	"context"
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

	sub := zmq4.NewSub(context.Background()) // reconnects on its own
	defer sub.Close()
	if err := sub.Dial(*src); err != nil {
		log.Fatal(err)
	}
	if err := sub.SetOption(zmq4.OptionSubscribe, ""); err != nil {
		log.Fatal(err)
	}
	log.Printf("OpenStint %s -> RC-4 text on %s", *src, *listen)
	for {
		msg, err := sub.Recv()
		if err != nil {
			log.Fatal(err)
		}
		for _, frame := range msg.Frames {
			v, err := openstint.Parse(string(frame))
			if err != nil {
				if err != openstint.ErrSkip {
					log.Printf("skipped: %v", err)
				}
				continue
			}
			mu.Lock()
			switch m := v.(type) {
			case *openstint.Passing:
				line := enc.Passing(m.TimestampMs, m.TransponderID, m.RSSI, m.Hits)
				mu.Unlock()
				hub.Broadcast(line)
				continue
			case *openstint.Status:
				noise = m.NoisePower
			}
			mu.Unlock()
		}
	}
}
