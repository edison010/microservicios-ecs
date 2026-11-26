# --- Etapa 1: compilar el programa Go ---
FROM golang:1.24-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /out/orders-api .

# --- Etapa 2: imagen final, solo con el ejecutable ---
FROM alpine:3.21
ENV DB_PATH=/data/orders.db
COPY --from=build /out/orders-api /usr/local/bin/orders-api

# Carpeta /data para la base SQLite (volumen). Se usa un usuario sin permisos de root.
RUN adduser -S -u 10001 appuser && mkdir /data && chown appuser /data
USER appuser
VOLUME ["/data"]

EXPOSE 8002
CMD ["orders-api"]
