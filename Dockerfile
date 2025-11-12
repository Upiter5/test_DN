FROM golang:1.21-alpine
WORKDIR /app
COPY . .
RUN go build -o app ./cmd/main.go
CMD ["/app/app"]
