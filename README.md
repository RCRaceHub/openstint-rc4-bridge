# openstint-rc4-bridge
Reads passings from an [OpenStint](https://openstint.org) decoder (ZeroMQ) and re-serves them as AMB RC-4 text
on TCP port 5100, so older timing systems can use OpenStint hardware without changes.

Early prototype, untried on real hardware. The RC-4 CRC field is a placeholder (`x0000`): clients that check it will reject the stream. See [docs/design.md](docs/design.md).

```
go run ./cmd/openstint-rc4-bridge -openstint tcp://127.0.0.1:5556 -listen :5100
go test ./...
```
RC-4 text only; the proprietary binary protocol is deliberately not supported.

## Releases
Tagging `vX.Y.Z` builds binaries for Windows, Linux (amd64, arm64 and armv7 for Raspberry Pi) and macOS,
and publishes them with `SHA256SUMS` as a GitHub release. Run `openstint-rc4-bridge -version` to check a build.

## Trying it without hardware
`openstint-fake` publishes made-up passings and status lines in OpenStint's text protocol on :5556:
```
go run ./cmd/openstint-fake -cars 6 -lap 9s          # terminal 1
go run ./cmd/openstint-rc4-bridge                    # terminal 2: serves RC-4 text on :5100
```
Flags: `-cars`, `-first-id`, `-lap`, `-type OPN|AMB`, `-seed`. The bridge reconnects by itself if the OpenStint
side restarts, and its RC-4 time keeps counting up.

## Docker
`docker compose up --build` starts the fake OpenStint and the bridge; RC-4 text is on port 5100.
For a real decoder, run just the bridge: `docker build -t openstint-rc4-bridge .` then
`docker run -p 5100:5100 openstint-rc4-bridge -openstint tcp://<decoder-host>:5556 -listen :5100`.
The image is `scratch` plus the two static binaries.
