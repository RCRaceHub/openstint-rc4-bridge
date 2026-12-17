# Bare-bones image: both programs in one static image, bridge by default.
FROM golang:1.24 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ENV CGO_ENABLED=0
RUN go build -trimpath -ldflags "-s -w" -o /out/openstint-rc4-bridge ./cmd/openstint-rc4-bridge \
 && go build -trimpath -ldflags "-s -w" -o /out/openstint-fake ./cmd/openstint-fake

FROM scratch
COPY --from=build /out/ /
EXPOSE 5100
ENTRYPOINT ["/openstint-rc4-bridge"]
CMD ["-openstint", "tcp://host.docker.internal:5556", "-listen", ":5100"]
