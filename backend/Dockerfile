# Multi-stage: build the Go binary separately from the runtime image.
FROM golang:1.27-alpine AS builder

WORKDIR /app

# Download deps first for better layer caching.
COPY go.mod go.sum ./
RUN go mod download

# Build the binary.
COPY . .
RUN CGO_ENABLED=0 go build -o /tmp/newdawnboard-backend .

FROM gcr.io/distroless/static-debian12:nonroot

WORKDIR /app

COPY --from=builder /tmp/newdawnboard-backend ./newdawnboard-backend

USER 65532:65532

EXPOSE 8080

ENTRYPOINT ["/app/newdawnboard-backend"]
