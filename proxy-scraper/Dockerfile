FROM golang:1.27-alpine AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -o /proxy-service ./cmd/server

FROM alpine:3

COPY --from=build /proxy-service /proxy-service

CMD ["/proxy-service"]
