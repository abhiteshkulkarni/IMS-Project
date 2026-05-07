# Build stage
FROM golang:1.24 as builder

WORKDIR /go/src/ims-project/backend

# Copy go module files
COPY go.mod ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the binary
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o ims-api ./cmd/main.go

# Final stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy the binary from builder
COPY --from=builder /go/src/ims-project/backend/ims-api .

# Environment variables with defaults
ENV MONGO_URI=mongodb://mongo:27017
ENV POSTGRES_DSN=postgres://ims:secret@postgres:5432/ims_db?sslmode=disable
ENV PORT=8080

EXPOSE $PORT

CMD ["./ims-api"]