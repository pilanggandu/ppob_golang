FROM golang:1.25.5-alpine AS build

WORKDIR /src

# Reproducible module fetching
ENV GOPROXY=https://proxy.golang.org
ENV GOSUMDB=sum.golang.org

# Install git for fetching modules if needed, and ca-certificates to copy into final image
RUN apk add --no-cache git ca-certificates

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build statically for small final image
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags='-s -w' -o /ppob .

FROM gcr.io/distroless/static-debian12

# copy CA certs from build stage for TLS
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /ppob /ppob

EXPOSE 8080
# run as non-root user for better security
USER 65532
ENTRYPOINT ["/ppob"]
FROM golang:1.21-alpine AS build
WORKDIR /app
COPY . .
RUN CGO_ENABLED=0 go build -o /ppob

FROM alpine:latest
COPY --from=build /ppob /ppob
EXPOSE 8080
ENTRYPOINT ["/ppob"]