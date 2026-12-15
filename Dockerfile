FROM golang:1.27-alpine AS builder

WORKDIR /app

# Copy only the module files first, so the dependencies stay in the build cache
COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -o shortener-app ./cmd/server

# Final Stage
FROM alpine:3.22

WORKDIR /app

COPY --from=builder /app/shortener-app .

USER nobody

EXPOSE 8080

CMD ["./shortener-app"]
