FROM golang:1.22.7-alpine AS builder

WORKDIR /src

# Download dependencies before copying the full workspace to leverage Docker layer caching.
COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /out/otp ./main.go

FROM alpine:3.20

WORKDIR /app

RUN adduser -D -g '' otp && \
    mkdir -p /app/config /app/migration

COPY --from=builder /out/otp /app/otp
COPY migration /app/migration

USER otp

EXPOSE 8080

ENTRYPOINT ["./otp"]
CMD ["start"]
