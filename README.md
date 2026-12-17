# openstint-rc4-bridge
Reads passings from an [OpenStint](https://openstint.org) decoder (ZeroMQ) and re-serves them as AMB RC-4 text
on TCP port 5100, so older timing systems can use OpenStint hardware without changes.

Early prototype, untried on real hardware. See [docs/design.md](docs/design.md).

```
go run ./cmd/openstint-rc4-bridge -openstint tcp://127.0.0.1:5556 -listen :5100
go test ./...
```
RC-4 text only; the proprietary binary protocol is deliberately not supported.
