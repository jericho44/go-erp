# Stage 1: Development
FROM golang:1.24-alpine AS development

WORKDIR /app

# Install build dependencies
RUN apk add --no-cache git build-base curl

COPY go.mod go.sum* ./
RUN go mod tidy && go mod download

COPY . .

# Build temporary statically-linked binary
RUN CGO_ENABLED=0 GOOS=linux go build -o /main cmd/api/main.go

EXPOSE 8080

CMD ["/main"]

# Stage 2: Production builder
FROM development AS builder
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /main cmd/api/main.go

# Stage 3: Production runtime
FROM alpine:latest AS production

RUN apk --no-cache add ca-certificates tzdata curl

WORKDIR /app

COPY --from=builder /main /main
COPY --from=builder /app/config.yaml ./config.yaml
COPY --from=builder /app/.env.example ./config.env.example

EXPOSE 8080

CMD ["/main"]
