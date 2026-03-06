FROM golang:1.25.5-alpine AS build

WORKDIR /src

# Install git for fetching modules if needed
RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build statically for small final image
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags='-s -w' -o /ppob .

FROM alpine:3.18
RUN apk add --no-cache ca-certificates

COPY --from=build /ppob /ppob

EXPOSE 8080
ENTRYPOINT ["/ppob"]
FROM golang:1.21-alpine AS build
WORKDIR /app
COPY . .
RUN CGO_ENABLED=0 go build -o /ppob

FROM alpine:latest
COPY --from=build /ppob /ppob
EXPOSE 8080
ENTRYPOINT ["/ppob"]