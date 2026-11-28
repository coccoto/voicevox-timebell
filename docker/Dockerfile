FROM golang:1.24-trixie AS builder

WORKDIR /src

COPY ./server/go.mod ./
RUN go mod download
COPY ./server ./
RUN CGO_ENABLED=0 go build -trimpath -o /out/app .

FROM debian:trixie-slim

RUN apt-get update \
    && apt-get install -y --no-install-recommends alsa-utils cron curl \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app

COPY ./docker/start.sh /app/start.sh
COPY ./docker/crontab /etc/cron.d/voicevox-timebell-cron
COPY --from=builder /out/app /app/dist/app

RUN chmod 0644 /etc/cron.d/voicevox-timebell-cron
RUN crontab /etc/cron.d/voicevox-timebell-cron

RUN mkdir -p /app/storage

RUN chmod 744 /app/start.sh

CMD ["/app/start.sh"]
