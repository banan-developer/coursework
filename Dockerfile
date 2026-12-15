FROM golang:1.25-alpine AS build
WORKDIR /go/src/messenger_v2

RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
COPY pkg ./pkg

# Собираем (CGO отключаем для Alpine)
RUN CGO_ENABLED=0 go build -o /out/messenger ./cmd/server
RUN CGO_ENABLED=0 go build -o /out/seed ./cmd/seed

FROM alpine:3.19
WORKDIR /app

RUN apk add --no-cache ca-certificates

COPY --from=build /out/messenger /app/messenger
COPY --from=build /out/seed /app/seed
COPY web /app/web
COPY db/lab4 /app/db/lab4

RUN mkdir -p /app/web/static/uploads/avatars /app/web/static/uploads/posts /app/web/static/uploads/files /app/web/static/uploads/images

EXPOSE 8020


ENTRYPOINT ["/app/messenger"]
