FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/eventbus ./cmd/eventbus

FROM alpine:3.22
WORKDIR /app
COPY --from=build /out/eventbus /app/eventbus
EXPOSE 8080
ENTRYPOINT ["/app/eventbus"]
