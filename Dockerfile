FROM golang:1.26-alpine AS build

RUN apk add --no-cache git

WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o /revue .
RUN GOARCH=wasm GOOS=js go build -o /app/web/app.wasm .
RUN cp web/app.css /app/web/app.css

FROM alpine:3.21

RUN apk add --no-cache git

COPY --from=build /revue /usr/local/bin/revue
COPY --from=build /app/web /app/web

ENV REVUE_RESOURCES_DIR=/app

WORKDIR /src

EXPOSE 8080

ENTRYPOINT ["revue"]
