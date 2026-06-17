FROM --platform=$BUILDPLATFORM golang:1.26-bookworm AS build

ARG TARGETOS
ARG TARGETARCH
ARG VERSION=dev

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags "-X main.version=$VERSION" -o /out/berichtsheft .

FROM debian:bookworm-slim

ENV DEBIAN_FRONTEND=noninteractive
RUN apt-get update && apt-get install -y --no-install-recommends \
    chromium \
    ca-certificates \
    tzdata \
    fonts-liberation \
 && rm -rf /var/lib/apt/lists/*

ENV CHROME_PATH=/usr/bin/chromium \
    TZ=Europe/Berlin

COPY --from=build /out/berichtsheft /usr/local/bin/berichtsheft

HEALTHCHECK --interval=6h --timeout=30s --start-period=30s \
    CMD ["/usr/local/bin/berichtsheft", "--check"]

ENTRYPOINT ["/usr/local/bin/berichtsheft"]
