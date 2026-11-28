FROM golang:1.24-trixie AS builder

WORKDIR /src

COPY go.mod ./
RUN go mod download
COPY . ./
RUN CGO_ENABLED=0 go build -trimpath -o /out/app .

FROM debian:trixie-slim

RUN apt-get update \
    && apt-get install -y --no-install-recommends alsa-utils \
    && rm -rf /var/lib/apt/lists/*

RUN mkdir -p /app/storage

COPY --from=builder /out/app /usr/local/bin/app

CMD ["/usr/local/bin/app"]
