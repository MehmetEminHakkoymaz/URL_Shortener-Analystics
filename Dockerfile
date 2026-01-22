FROM golang:1.21-alpine AS builder

WORKDIR /app

# Copy only go.mod initially to cache dependencies
COPY go.mod ./
# If you have go.sum, copy it too: COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o shortener-app cmd/server/main.go

# Final Stage
FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/shortener-app .

EXPOSE 8080

CMD ["./shortener-app"]
