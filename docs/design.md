# Design: OpenStint to AMB RC-4 text bridge

## Purpose
Let timing software that only reads the AMB RC-4 text stream (older RC timing apps, small clubs) use an
[OpenStint](https://openstint.org) decoder, with no change to that software. It is separate from
RCTimingControl, which already reads OpenStint directly.

Scope rule: **RC-4 text only.** The AMB/MyLaps binary protocol is proprietary, is not implemented and
must not be reverse engineered or documented here. The OpenStint side is written from its published
protocol page; no code from the GPL-3.0 OpenStint project is copied.

## Shape
```
OpenStint (ZeroMQ PUB :5556) -> bridge (SUB) -> TCP server :5100 -> RC-4 clients
```
One small Go binary. The bridge listens like a real decoder; clients connect and just read.

## Input (OpenStint, text over ZeroMQ PUB)
- `P ts_ms type id rssi hits pass_us mer` passing. `ts_ms` is a steady clock since the OpenStint process started.
- `S ts_ms noise_dBFS ...` status, about once a second.
- `T` and `L` are ignored. Unknown trailing fields are tolerated.
- Pub-sub has no sequence numbers or buffering: a passing sent while the bridge is down is lost and cannot be detected.

## Output (RC-4 text, TCP 5100)
Lines are `SOH type TAB fields TAB crc CR LF` (same format RCTimingControl documents and parses):
- `@ decoder TAB seq TAB id TAB seconds TAB hits TAB strength TAB 2 TAB crc`
- `# decoder TAB seq TAB noise TAB 0 TAB crc`, every 5 s, so clients see a live heartbeat.

Mapping:
| RC-4 field | Source |
|---|---|
| decoder id | flag, default 20 |
| seq | one counter shared by `@` and `#`, per bridge run |
| transponder | OpenStint id as a number; type (OPN/AMB) is dropped, so overlapping ranges would clash |
| time (s) | `ts_ms / 1000`. If OpenStint restarts (clock goes back) the output carries on from the last value, never backwards |
| hits | `hit_count` |
| strength 0-255 | RSSI dB mapped floor to 0 ... 0 dB to 255; floor is `-strength-floor-db`, default -100 (tunable guess, not an AMB calibration) |
| passing status | always 2 |
| noise | noise dBFS, floor `-noise-floor-db`, default -100 |

## Decisions
- Reliability: the subscriber is rebuilt after a lost link or 10 s with no data (OpenStint sends status about every second). The TCP hub allows 32 clients and drops one that stops reading.
- The user-facing docs are `README.md`, `docs/user-guide.md` and `docs/protocol.md`; this page is the why.
- The bridge opens no decoder-side connection to AMB hardware and takes no commands: clients are read-only, as with RC-4.
- A client that falls behind is dropped, so one slow client cannot stall the rest.
- Accuracy is OpenStint's own (about 0.5 to 3 ms on RTL-SDR, worse on HackRF under Windows); output has 1 ms resolution.

## Open questions
1. **CRC.** The RC-4 CRC algorithm is not documented in RCTimingControl's notes, and RCTC does not check it. The bridge writes a placeholder (`x0000`). If a target app checks the CRC we need to learn the algorithm from RC-4 text captures, not from any proprietary source.
2. Strength and noise scaling against real RC-4 captures.
3. Which apps are the first real targets, and do they accept a decoder on a non-default host and port.
4. Transponder id clashes between OPN and AMB types in one club.
