FROM golang:alpine3.18 as buildbase

RUN apk add git build-base

WORKDIR /go/src/github.com/it-lab2/backend

COPY vendor .
COPY . .

RUN CGO_ENABLED=0 GOOS=linux GO111MODULE=off go build  -o /usr/local/bin/backend main.go

FROM alpine:3.18

COPY --from=buildbase /usr/local/bin/backend /usr/local/bin/backend
RUN apk add --no-cache ca-certificates

ENTRYPOINT ["backend"]
