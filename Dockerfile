FROM golang:1.25.6 AS build

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/chat-api ./main.go

FROM gcr.io/distroless/base-debian12

WORKDIR /app
COPY --from=build /out/chat-api /app/chat-api

EXPOSE 25565

ENTRYPOINT ["/app/chat-api"]
