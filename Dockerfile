FROM golang:alpine AS build

WORKDIR /crud-mock
COPY go.mod go.sum ./
COPY . .

RUN go build -o app ./cmd


FROM alpine:3.20
WORKDIR /usr/bin
COPY --from=build /crud-mock/app .
CMD [ "app" ]