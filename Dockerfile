FROM golang:1.25.3-trixie AS builder

ENV CGO_ENABLED=0 \
    GOOS=linux \
    GOARCH=amd64

WORKDIR /build

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN go build -o /server ./cmd/server

FROM alpine:3.22 AS final

COPY --from=builder /server /bin/server

ENV INSIDER_PORT=8888 \
    INSIDER_SENDER_WEBHOOK=https://webhook.site/a6404e10-1c43-46e3-ac2e-3993e3349b2c

EXPOSE 8888

CMD ["bin/server"]
