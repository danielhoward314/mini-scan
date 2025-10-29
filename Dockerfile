FROM golang:1.25.3 AS gobase

WORKDIR /app

# Download Go modules
COPY go.mod go.sum ./
RUN go mod download

# Copy all .go files
COPY . .

# Build the cli binary
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /mini-scan-cli ./cmd/cli/main.go

# Build the scanner binary
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /mini-scan-scanner ./cmd/scanner/main.go

# Build the ingester binary
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /mini-scan-ingester ./cmd/ingester/main.go

############################################
# cli
############################################
FROM ubuntu:latest AS cli
COPY --from=gobase /mini-scan-cli /bin/cli
RUN chmod +x /bin/cli
ENTRYPOINT ["/bin/cli"]

############################################
# scanner
############################################
FROM scratch AS scanner
COPY --from=gobase /mini-scan-scanner /bin/scanner
EXPOSE 8080
CMD ["/bin/scanner"]

############################################
# ingester
############################################
FROM scratch AS ingester
COPY --from=gobase /mini-scan-ingester /bin/ingester
EXPOSE 50051
CMD ["/bin/ingester"]
