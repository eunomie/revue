# Stage 1: build the React frontend (Vite) into ui/dist
FROM node:22-alpine AS ui

WORKDIR /ui
COPY ui/package.json ui/package-lock.json ./
RUN npm ci
COPY ui/ ./
RUN npm run build:fast

# Stage 2: build the Go server, embedding the built frontend
FROM golang:1.26-alpine AS build

RUN apk add --no-cache git
WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

COPY . .
COPY --from=ui /ui/dist ./ui/dist
RUN go build -o /revue .

# Stage 3: minimal runtime
FROM alpine:3.21

RUN apk add --no-cache git
COPY --from=build /revue /usr/local/bin/revue

WORKDIR /src
EXPOSE 8080

ENTRYPOINT ["revue"]
