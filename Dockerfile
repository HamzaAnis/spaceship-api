FROM golang:latest

ARG ENV

ENV ENV=${ENV}

RUN mkdir /golang

RUN go install github.com/cosmtrek/air@latest

ADD . /golang/

WORKDIR /golang

ENV GIN_MODE=release

RUN go mod download

CMD ["air", "-c", ".air.toml"]