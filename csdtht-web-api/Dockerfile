FROM golang:1.25-alpine AS build_base
WORKDIR /src

COPY go.mod ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/csdtht-web-api ./cmd/main.go

FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app

COPY --from=build_base /out/csdtht-web-api /app/csdtht-web-api

ENV PORT=8080 \
    DATA_DIR=/app/data \
    TZ=Asia/Ho_Chi_Minh

VOLUME ["/app/data"]
EXPOSE 8080
CMD ["/app/csdtht-web-api"]
