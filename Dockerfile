FROM golang:1.26-alpine AS build

RUN apk add --no-cache git

WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build WASM first (needed for embedding)
RUN GOARCH=wasm GOOS=js go build -o web/app.wasm .
# Build server (embeds web/)
RUN go build -o /revue .

FROM alpine:3.21

RUN apk add --no-cache git

COPY --from=build /revue /usr/local/bin/revue

WORKDIR /src

EXPOSE 8080

ENTRYPOINT ["revue"]
