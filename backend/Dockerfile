FROM golang:1.26-bookworm AS build

WORKDIR /src

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN go test ./...

RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /out/framelog-api \
    ./cmd/api


FROM alpine:3

RUN apk add --no-cache ca-certificates \
    && addgroup -S app \
    && adduser -S -G app app

WORKDIR /app

COPY --from=build --chown=app:app \
    /out/framelog-api /app/framelog-api

USER app

EXPOSE 8080

ENTRYPOINT ["/app/framelog-api"]