# openstint-rc4-bridge

Reads passings from an [OpenStint](https://openstint.org) lap timing decoder and re-serves them as **AMB RC-4
text** on a TCP port, so older timing software that only understands that format can use OpenStint hardware
without any change.

```
OpenStint decoder (ZeroMQ, :5556)  ->  bridge  ->  RC-4 text on TCP :5100  ->  your timing software
```

Status: early prototype. The unit tests pass and it has been run end to end against the built-in fake
decoder, but it is **untried on real OpenStint hardware**. The RC-4 CRC field is a placeholder (`x0000`),
so software that validates the CRC will reject the stream (RCTimingControl does not check it).

Only the RC-4 text format is supported. AMB's binary protocol is proprietary and deliberately out of scope.

## Documentation
| Page | For |
|---|---|
| [User guide](docs/user-guide.md) | install, run, flags, Docker, point your timing software at it, troubleshooting |
| [Protocol mapping](docs/protocol.md) | exactly what goes in and what comes out, field by field |
| [Design](docs/design.md) | why it works this way, decisions and open questions |
| [Development](docs/development.md) | code layout, tests, CI, releases, Docker image |

## Quick start (no hardware)
```
docker compose up --build
```
starts a fake OpenStint plus the bridge; RC-4 text appears on port 5100. Or without Docker:
```
go run ./cmd/openstint-fake                 # terminal 1: made-up passings on :5556
go run ./cmd/openstint-rc4-bridge           # terminal 2: RC-4 text on :5100
```

## Real decoder
```
openstint-rc4-bridge -openstint tcp://<openstint-host>:5556 -listen :5100
```
Then give your timing software the bridge machine's address and port 5100 as its decoder. See the
[user guide](docs/user-guide.md) for details.

## Releases
Binaries for Windows, Linux (amd64, arm64, armv7 for Raspberry Pi) and macOS are attached to each
[GitHub release](../../releases) with `SHA256SUMS`. Check a build with `openstint-rc4-bridge -version`.

## Licence
MIT. The OpenStint side is written from OpenStint's published protocol page only; no code from the GPL-3.0
OpenStint project is used.
