FROM golang:1.22 as builder

WORKDIR /build
COPY . .

run ls -la 
run go mod tidy
run go mod vendor
RUN CGO_ENABLED=0 go build -o /bin/crm -v  ./cmd/main.go

##########################
FROM alpine:3.15
COPY --from=builder /bin/crm /bin
COPY --from=builder /build/assets /bin/assets
EXPOSE 443
WORKDIR /bin
CMD "crm"
EXPOSE 443