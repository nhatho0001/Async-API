FROM golang:1.25
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . ./
# Build
RUN go build -o /async_api ./cmd/async_api/main.go
CMD ["/async_api"]
