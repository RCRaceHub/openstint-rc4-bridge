# User guide

## What you need
- An OpenStint decoder running and publishing on its ZeroMQ port (5556 by default). It can be on the same
  computer as the bridge or on another machine on the network.
- A machine to run the bridge (a laptop, a Raspberry Pi, a small server). It must be reachable from your timing
  software on TCP port 5100 (or the port you choose).

## Install
Pick one.

**Download a release** from the GitHub releases page, unpack it, and run the `openstint-rc4-bridge` program
(`openstint-rc4-bridge.exe` on Windows). Choose the build for your machine: `windows-amd64`, `linux-amd64`,
`linux-arm64` (Raspberry Pi 3 or newer with a 64-bit OS), `linux-armv7` (32-bit Raspberry Pi OS),
`macos-arm64` (Apple silicon) or `macos-amd64`. Check it with `-version`. Compare its checksum with `SHA256SUMS`.

**Build from source** (Go 1.24 or newer): `go build ./cmd/openstint-rc4-bridge`.

**Docker**: see [Docker](#docker) below.

## Run
```
openstint-rc4-bridge -openstint tcp://192.168.1.50:5556 -listen :5100
```
The bridge logs one line when it starts and one each time the OpenStint link is lost. It keeps running if
OpenStint restarts or the network drops: it reconnects every 2 seconds.

### Flags
| Flag | Default | Meaning |
|---|---|---|
| `-openstint` | `tcp://127.0.0.1:5556` | The OpenStint decoder's ZeroMQ publisher. |
| `-listen` | `:5100` | Where to serve RC-4 text. `:5100` is every network interface; use `127.0.0.1:5100` to keep it on this machine. |
| `-decoder-id` | `20` | Decoder number written in every record. Real decoders seen on club hardware use 20. |
| `-strength-floor-db` | `-100` | Signal in dB that maps to RC-4 strength 0. 0 dB is always 255. |
| `-noise-floor-db` | `-100` | Same, for the noise reading in the heartbeat. |
| `-version` | | Print the version and exit. |

The strength scaling is a guess, not an AMB calibration. Most software uses strength loosely; if yours cares,
move the floor (for example `-strength-floor-db -60`) until the numbers look like those from your old decoder.

## Point your timing software at it
In the software's decoder settings choose the AMB/MyLaps **RC-4 text** (sometimes called AmbRc, P98 or
Enhanced), TCP/IP, host = the machine running the bridge, port = 5100. No handshake or login is needed.

RCTimingControl: Decoder settings, protocol RC-4, then Test connection. (It can also read OpenStint directly,
without this bridge.)

Up to 32 programs can connect at once. A program that stops reading is disconnected after about 5 seconds
of failed writes.

## Docker
Compose, with a fake OpenStint, for trying things out:
```
docker compose up --build
```
Only the bridge, against a real decoder:
```
docker build -t openstint-rc4-bridge .
docker run --rm -p 5100:5100 openstint-rc4-bridge -openstint tcp://192.168.1.50:5556 -listen :5100
```
If OpenStint runs on the Docker host itself, use `--add-host=host.docker.internal:host-gateway` on Linux and
`-openstint tcp://host.docker.internal:5556`. The image contains only the two static programs.

## Trying it without hardware
`openstint-fake` publishes made-up passings and status lines in OpenStint's format:
```
openstint-fake -cars 6 -lap 9s
```
Flags: `-listen` (default `tcp://*:5556`), `-cars` (6), `-first-id` (1001), `-lap` (9s), `-type OPN|AMB`
(OPN), `-seed` (1). Every car has its own pace; ids count up from `-first-id`. Anyone on your network can
connect to it, so use it for testing only.

To look at the stream by hand: `nc 127.0.0.1 5100 | cat -v` (the leading `^A` is the SOH byte).

## Things to know
- **Missed passings cannot be detected.** OpenStint publishes without sequence numbers or buffering. If the
  bridge (or the link) is down, passings in that time are lost. Use your timing software's manual lap
  correction to recover.
- **Transponder numbers**: only the number is sent, not OpenStint's `OPN` or `AMB` type. If a club mixes
  both kinds and the numbers overlap, they clash.
- **Time**: RC-4 reports seconds since power-on. The bridge uses OpenStint's own clock, and if OpenStint
  restarts it carries on counting up from where it was, so lap times across a restart are only approximate.
- **No authentication.** Anyone who can reach port 5100 can read the stream (as with a real decoder); it is
  read-only. Bind to a specific interface with `-listen` if that matters.

## Troubleshooting
| Symptom | Likely cause |
|---|---|
| Software connects but shows no passings | The bridge has not heard OpenStint. Check `-openstint`, that OpenStint is running, and its firewall allows port 5556. The log says `link lost` when it hears nothing for 10 seconds. |
| Software cannot connect | Wrong host or port, or a firewall blocking 5100. Try `nc <host> 5100`. |
| Software rejects the data | It probably checks the CRC (the bridge sends a placeholder). Tell us which software: it needs the real CRC. |
| Strength looks too high or low | Change `-strength-floor-db`. |
| `skipped:` lines in the log | OpenStint sent a line the bridge did not understand; harmless. |
