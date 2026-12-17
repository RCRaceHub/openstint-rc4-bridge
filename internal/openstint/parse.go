// Package openstint parses the text messages an OpenStint decoder publishes
// on its ZeroMQ PUB socket. It is written from OpenStint's published protocol
// page only (no code from the GPL-3.0 project is used).
package openstint

import (
	"errors"
	"math"
	"strconv"
	"strings"
)

// Passing is one loop crossing (message type "P").
type Passing struct {
	TimestampMs    uint64  // steady clock since the decoder process started
	Type           string  // "OPN" or "AMB"
	TransponderID  uint32  // non-negative, up to 7 digits today
	RSSI           float64 // dB, 0 = full scale, normally negative
	Hits           uint32
	PassDurationUs uint32
	MER            float64
}

// Status is a decoder health line (message type "S").
type Status struct {
	TimestampMs uint64
	NoisePower  float64 // dBFS
}

// ErrSkip means the line is well formed but not one the bridge uses (T, L).
var ErrSkip = errors.New("message type not used")

// Parse parses one message. It returns *Passing or *Status. Extra trailing
// fields are tolerated because the protocol reserves them for future use.
func Parse(line string) (any, error) {
	f := strings.Fields(line)
	if len(f) == 0 {
		return nil, errors.New("empty line")
	}
	switch f[0] {
	case "P":
		if len(f) < 8 {
			return nil, errors.New("passing: too few fields")
		}
		ts, e1 := strconv.ParseUint(f[1], 10, 64)
		id, e2 := strconv.ParseUint(f[3], 10, 32)
		rssi, e3 := strconv.ParseFloat(f[4], 64)
		hits, e4 := strconv.ParseUint(f[5], 10, 32)
		dur, e5 := strconv.ParseUint(f[6], 10, 32)
		mer, e6 := strconv.ParseFloat(f[7], 64)
		if err := errors.Join(e1, e2, e3, e4, e5, e6); err != nil {
			return nil, err
		}
		if math.IsNaN(rssi) || math.IsInf(rssi, 0) {
			return nil, errors.New("passing: rssi not a finite number")
		}
		return &Passing{ts, f[2], uint32(id), rssi, uint32(hits), uint32(dur), mer}, nil
	case "S":
		if len(f) < 3 {
			return nil, errors.New("status: too few fields")
		}
		ts, e1 := strconv.ParseUint(f[1], 10, 64)
		n, e2 := strconv.ParseFloat(f[2], 64)
		if err := errors.Join(e1, e2); err != nil {
			return nil, err
		}
		if math.IsNaN(n) || math.IsInf(n, 0) {
			return nil, errors.New("status: noise not a finite number")
		}
		return &Status{ts, n}, nil
	case "T", "L":
		return nil, ErrSkip
	}
	return nil, errors.New("unknown message type " + f[0])
}
