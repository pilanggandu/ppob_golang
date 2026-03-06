FROM golang:1.21-alpine AS build
WORKDIR /app
COPY . .
RUN CGO_ENABLED=0 go build -o /ppob

FROM alpine:latest
COPY --from=build /ppob /ppob
EXPOSE 8080
ENTRYPOINT ["/ppob"]