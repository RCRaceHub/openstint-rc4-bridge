// Command openstint-fake publishes made-up passings in OpenStint's text
// protocol on a ZeroMQ PUB socket (default :5556), so the bridge, or any
// OpenStint client, can be tried without hardware.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"math/rand"
	"sync"
	"time"

	"github.com/go-zeromq/zmq4"
)

func main() {
	listen := flag.String("listen", "tcp://*:5556", "ZeroMQ endpoint to publish on")
	cars := flag.Int("cars", 6, "number of cars")
	first := flag.Uint("first-id", 1001, "transponder id of the first car; the rest count up")
	lap := flag.Duration("lap", 9*time.Second, "average lap time")
	typ := flag.String("type", "OPN", "transponder type to report, OPN or AMB")
	seed := flag.Int64("seed", 1, "random seed, for repeatable runs")
	flag.Parse()
	if *cars < 1 {
		log.Fatal("-cars must be at least 1")
	}
	if *typ != "OPN" && *typ != "AMB" {
		log.Fatal("-type must be OPN or AMB")
	}

	pub := zmq4.NewPub(context.Background())
	defer pub.Close()
	if err := pub.Listen(*listen); err != nil {
		log.Fatal(err)
	}
	log.Printf("fake OpenStint on %s: %d cars, about %s a lap", *listen, *cars, *lap)

	start := time.Now()
	var mu sync.Mutex // zmq sockets are not safe for concurrent sends
	send := func(s string) {
		mu.Lock()
		defer mu.Unlock()
		if err := pub.Send(zmq4.NewMsgString(s)); err != nil {
			log.Printf("send: %v", err)
		}
	}
	ms := func() int64 { return time.Since(start).Milliseconds() }

	go func() { // status about once a second, like the real decoder
		for range time.Tick(time.Second) {
			send(fmt.Sprintf("S %d -41.23 5.08 77 52 2.95", ms()))
		}
	}()

	rng := rand.New(rand.NewSource(*seed))
	var wg sync.WaitGroup
	for i := 0; i < *cars; i++ {
		wg.Add(1)
		id := uint(i) + *first
		pace := time.Duration(float64(*lap) * (0.9 + 0.2*rng.Float64())) // each car has its own pace
		go func(r *rand.Rand) {
			defer wg.Done()
			time.Sleep(time.Duration(r.Float64() * float64(pace))) // staggered start
			for {
				rssi := -3 - 12*r.Float64()
				hits := 30 + r.Intn(60)
				dur := 60000 + r.Intn(60000)
				mer := 6 + 8*r.Float64()
				send(fmt.Sprintf("P %d %s %d %.2f %d %d %.1f", ms(), *typ, id, rssi, hits, dur, mer))
				time.Sleep(time.Duration(float64(pace) * (0.97 + 0.06*r.Float64())))
			}
		}(rand.New(rand.NewSource(*seed + int64(i) + 1)))
	}
	wg.Wait()
}
