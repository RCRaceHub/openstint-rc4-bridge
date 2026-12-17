# Development

## Layout
| Path | What |
|---|---|
| `cmd/openstint-rc4-bridge` | The bridge: ZeroMQ subscriber (rebuilt after a lost link or 10 s of silence), a heartbeat ticker, and the TCP hub. One mutex in `main` serialises the encoder. |
| `cmd/openstint-fake` | Fake OpenStint publisher for testing. |
| `internal/openstint` | Parser for OpenStint lines. Pure, no network. |
| `internal/rc4` | RC-4 text encoder: sequence numbers, time that never goes backwards, dB scaling. Pure. |
| `internal/server` | TCP hub: fan-out to clients, 32-client cap, drops a client whose buffer fills, 5 s write timeout. |

Dependencies: `github.com/go-zeromq/zmq4` (pure Go ZeroMQ, so the binaries are static and cross-compile with
`CGO_ENABLED=0`).

## Build and test
```
gofmt -l .          # must print nothing
go vet ./...
go test -race ./...
```

## Rules for changes
- RC-4 text only. Do not add, reverse engineer or document AMB's binary protocol.
- Write the OpenStint side from its published protocol page, never from its GPL-3.0 source.
- Keep the parser and encoder free of network code, so they stay easy to test.

## CI and releases
`.github/workflows/ci.yml` runs gofmt, vet, `go test -race`, a build, and builds the Docker image on every pull
request and push to `main`.

`.github/workflows/release.yml` runs when a tag `vX.Y.Z` is pushed: it tests, builds both programs for six
platforms, zips or tars each with the README and licence, adds `SHA256SUMS`, and publishes a GitHub release.
To release: `git tag v0.1.0 && git push origin v0.1.0`.

**SHA-256 repository.** This repository uses Git's SHA-256 object format, which `actions/checkout` cannot
fetch, so each workflow job checks out by hand with `git init --object-format=sha256` and a fetch of
`$GITHUB_REF`. Keep that step if you add a job. Tools that assume SHA-1 hashes may also trip over this.

## Docker
`Dockerfile` is a two-stage build: Go 1.24 builds static binaries, the final image is `scratch` with just
`/openstint-rc4-bridge` and `/openstint-fake`. The default command expects OpenStint on
`host.docker.internal:5556`. `docker-compose.yml` runs the fake and the bridge together.
