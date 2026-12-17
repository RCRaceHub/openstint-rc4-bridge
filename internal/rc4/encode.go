// Package rc4 writes the AMB RC-4 text protocol ("AmbRc", port 5100): SOH,
// record type, tab separated fields, CRC, CRLF. Only this text protocol is
// implemented; the decoder's binary protocol is out of scope by design.
package rc4

import (
	"fmt"
	"math"
)

// Encoder turns decoded OpenStint events into RC-4 lines. Not safe for
// concurrent use: callers must serialise (main does, with a mutex).
type Encoder struct {
	DecoderID uint32
	CRC       string // placeholder CRC field, see docs/design.md (open question)
	// StrengthFloorDB and NoiseFloorDB are the dB readings that map to raw 0
	// (0 dB always maps to 255). Negative numbers; tune per club.
	StrengthFloorDB float64
	NoiseFloorDB    float64
	seq             uint32

	haveBase bool
	baseMs   uint64 // OpenStint reading that maps to carryMs
	carryMs  float64
	lastMs   uint64
}

// NewEncoder returns an encoder with decoder id 20 (the id seen on real units).
func NewEncoder() *Encoder {
	return &Encoder{DecoderID: 20, CRC: "x0000", StrengthFloorDB: -100, NoiseFloorDB: -100}
}

// seconds converts an OpenStint steady-clock reading to RC-4 "seconds since
// power-on". OpenStint's clock restarts at zero when its process restarts; the
// RC-4 time must never go backwards, so on a regression the output carries on
// from where it was.
func (e *Encoder) seconds(ms uint64) float64 {
	if !e.haveBase {
		e.haveBase, e.baseMs, e.lastMs, e.carryMs = true, ms, ms, float64(ms)
		return float64(ms) / 1000
	}
	if ms < e.lastMs {
		e.carryMs += float64(e.lastMs - e.baseMs)
		e.baseMs = ms
	}
	e.lastMs = ms
	return (e.carryMs + float64(ms-e.baseMs)) / 1000
}

// Scale maps dB onto the raw 0..255 range RC-4 uses: floorDB (or lower) is 0
// and 0 dB is 255. Not an AMB calibration. A floor of zero or above gives 255.
func Scale(db, floorDB float64) int {
	if floorDB >= 0 {
		return 255
	}
	return int(math.Max(0, math.Min(255, math.Round(255+db*255/-floorDB))))
}

// Passing renders an "@" record.
func (e *Encoder) Passing(tsMs uint64, id uint32, rssi float64, hits uint32) string {
	e.seq++
	return fmt.Sprintf("\x01@\t%d\t%d\t%d\t%.3f\t%d\t%d\t2\t%s\r\n",
		e.DecoderID, e.seq, id, e.seconds(tsMs), hits, Scale(rssi, e.StrengthFloorDB), e.CRC)
}

// Status renders a "#" heartbeat record (about every 5 s on a real decoder).
func (e *Encoder) Status(noiseDBFS float64) string {
	e.seq++
	return fmt.Sprintf("\x01#\t%d\t%d\t%d\t0\t%s\r\n", e.DecoderID, e.seq, Scale(noiseDBFS, e.NoiseFloorDB), e.CRC)
}
