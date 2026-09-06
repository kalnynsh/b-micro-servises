FROM golang:1.25-alpine3.24 AS build
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o app ./cmd

FROM alpine:3.24
WORKDIR /app

COPY --from=build /app/app .

CMD ["./app"]
