# Build Stage
FROM golang:1.27.4-alpine AS builder
WORKDIR /build
ADD . /build/
RUN go get ./...
RUN go build -o oauth2 cmd/main.go


# Deploy Stage
FROM alpine:3.18.4
COPY --from=builder /build/oauth2 /usr/local/bin/oauth2
EXPOSE 8080
CMD [ "/usr/local/bin/oauth2" ]