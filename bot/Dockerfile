FROM golang:1.24 as builder

WORKDIR /build
COPY . .

RUN CGO_ENABLED=0 go build -o /bin/bot  -v  cmd/main.go 

##########################
FROM alpine:3.15
WORKDIR /bin
COPY --from=builder /bin/bot /bin
CMD "bot"