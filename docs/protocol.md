# Protocol mapping

Both formats are written down from their public descriptions: OpenStint's protocol page for the input, and
the RC-4 text format as RCTimingControl documents and parses it. The proprietary AMB binary protocol is not
involved.

## Input: OpenStint (ZeroMQ PUB, one text line per message, space separated)
| Line | Fields | Used? |
|---|---|---|
| `P` passing | `ts_ms type id rssi_dB hits pass_us mer_dB` | yes |
| `S` status | `ts_ms noise_dBFS dc_offset frames_in frames_ok jitter_ms` | noise only, for the heartbeat |
| `T` time sync, `L` learning | | ignored |

Example passing: `P 1618706341 OPN 1615544 3.50 64 89113 24.3`. `ts_ms` is a steady clock in milliseconds
since the OpenStint process started. Extra trailing fields are accepted. Lines with a missing or non-numeric
field, or a NaN or infinite signal reading, are skipped and logged.

## Output: RC-4 text (TCP)
The bridge listens, like a real decoder; clients connect and read. No handshake, nothing is sent from client to
bridge (anything they send is ignored). Every line is
`SOH type TAB fields... TAB crc CR LF` (`SOH` is byte 0x01).

Passing (`@`):
```
^A@ <TAB> decoder <TAB> seq <TAB> transponder <TAB> seconds <TAB> hits <TAB> strength <TAB> 2 <TAB> crc
^A@	20	5	1001	6.587	54	234	2	x0000
```
Heartbeat (`#`), every 5 seconds even when nothing is passing:
```
^A# <TAB> decoder <TAB> seq <TAB> noise <TAB> 0 <TAB> crc
^A#	20	6	150	0	x0000
```

| RC-4 field | Comes from |
|---|---|
| decoder | `-decoder-id` (default 20) |
| seq | one counter shared by `@` and `#`, starting at 1 when the bridge starts |
| transponder | OpenStint `id` as a plain number (the `OPN`/`AMB` type is dropped) |
| seconds | `ts_ms / 1000`, three decimals. Never goes backwards: if OpenStint's clock restarts, counting continues from the last value |
| hits | `hit_count` |
| strength 0-255 | `rssi_dB`: `-strength-floor-db` (or lower) maps to 0, 0 dB to 255, linear, clamped |
| status | always 2 ("valid passing", as seen on real decoders) |
| noise | `noise_dBFS` with `-noise-floor-db`, same scaling |
| crc | the placeholder `x0000` (see below) |

## Known gaps
- **CRC.** Real decoders write a CRC; the bridge does not know the algorithm and sends `x0000`. RCTimingControl
  ignores it. Software that checks it will not accept the stream until the real algorithm is found from
  RC-4 text captures.
- **Strength and noise** are scaled, not calibrated against an AMB decoder.
- OpenStint's `pass_us` (pass duration) and `mer` (signal quality) have no place in RC-4 and are not forwarded.
