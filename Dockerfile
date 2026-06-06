FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod ./
RUN go mod download
COPY . .
RUN go build -o /bin/api ./cmd/api/...

FROM alpine:3.19
RUN addgroup -S app && adduser -S app -G app
USER app
COPY --from=builder /bin/api /bin/api
EXPOSE 8081
ENTRYPOINT ["/bin/api"]
