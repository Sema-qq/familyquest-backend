FROM golang:1.26.6-alpine AS builder

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/familyquest-api ./cmd

FROM alpine:3.22

RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=builder /out/familyquest-api ./familyquest-api

EXPOSE 8080
ENTRYPOINT ["/app/familyquest-api"]
