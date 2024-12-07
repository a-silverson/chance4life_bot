FROM golang:1.22 as builder

WORKDIR /build
COPY . .

RUN CGO_ENABLED=0 go build -o /bin/bot  -v  cmd/main.go 

FROM alpine:3.15
COPY --from=builder /bin ./bin/
CMD "/bin/bot"