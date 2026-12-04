FROM golang:1.22-alpine AS builder
ENV GOOS=linux \
    GOARCH=amd64 \
    CGO_ENABLED=0

WORKDIR /go/src/app
ADD . /go/src/app

RUN go mod download && go build -o /go/bin/app

FROM gcr.io/distroless/static-debian12
COPY --from=builder /go/bin/app /
ENTRYPOINT ["/app"]
