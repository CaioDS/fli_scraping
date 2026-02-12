FROM golang:1.24-alpine AS builder

ENV CGO_ENABLED=0 \
    GOOS=linux \
    GOARCH=amd64 

WORKDIR /fli_scraping

COPY go.mod go.sum ./

RUN go mod download

COPY . .

# Build the Go binary
RUN go build -o /fli-app cmd/main.go

# Final lightweight stage
FROM alpine:3.21 AS final

# Copy the compiled binary from the builder stage
COPY --from=builder /fli_scraping /fli_scraping
COPY --from=builder /fli-app /fli_scraping/fli-app

# Expose the application's port
EXPOSE 8000

# Run the application
CMD ["fli_scraping/fli-app", "--config=/fli_scraping/.env"]
