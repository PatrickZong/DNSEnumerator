# Build stage
FROM golang:1.24.2-alpine3.20 AS builder

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the binary
RUN CGO_ENABLED=0 GOOS=linux go build -o dnsenumerator .

# Runtime stage
FROM chainguard/static:latest

COPY --from=builder /app/dnsenumerator /dnsenumerator

ENTRYPOINT [ "/dnsenumerator" ]

