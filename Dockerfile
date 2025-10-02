FROM golang:1.25-alpine AS build

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -o /app/api ./cmd/api
RUN CGO_ENABLED=0 go build -o /app/seed ./cmd/seed

FROM debian:12-slim
WORKDIR /

COPY --from=build /app/api .
COPY --from=build /app/seed .

# Set the entrypoint script as the command to run
CMD ["sh", "-c", "./seed && ./api"]