# --- Стадия сборки ---
FROM golang:1.26 AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/scheduler .

# --- Стадия запуска ---
FROM ubuntu:latest
WORKDIR /app

COPY --from=build /out/scheduler .
COPY --from=build /src/web ./web

EXPOSE 7540
ENV TODO_PORT=7540
ENV TODO_DBFILE=/data/scheduler.db

CMD ["./scheduler"]