FROM golang:alpine

WORKDIR /app

ENV CGO_ENABLED 1

RUN apk upgrade
RUN apk add gcc libc-dev

COPY go.mod ./
COPY go.sum ./

RUN go mod download

COPY src ./src
COPY templates ./templates
COPY static ./static

RUN go build -o webapp ./src

EXPOSE 8080

CMD ["/app/webapp"]
