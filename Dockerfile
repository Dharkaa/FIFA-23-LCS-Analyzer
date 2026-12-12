FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

FROM alpine:3.20
WORKDIR /app
COPY --from=build /out/server /app/server
COPY templates /app/templates
COPY static /app/static
COPY dataset/raw/FIFA23_official_data.csv /app/dataset/raw/FIFA23_official_data.csv
ENV PORT=8080
EXPOSE 8080
# Batas lebih kecil agar aman di instance gratis (RAM 512 MB).
CMD ["/app/server", "-max-population", "3000", "-max-benchmark", "2000"]
