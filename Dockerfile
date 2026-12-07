FROM golang:1.23-bookworm AS build
WORKDIR /src
RUN apt-get update && apt-get install -y --no-install-recommends protobuf-compiler curl ca-certificates && rm -rf /var/lib/apt/lists/*
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN bash scripts/install-swagger-ui.sh && bash scripts/generate-proto.sh && go mod tidy
RUN CGO_ENABLED=0 go build -o /out/api ./cmd/api && CGO_ENABLED=0 go build -o /out/status ./cmd/status && CGO_ENABLED=0 go build -o /out/migrate ./cmd/migrate
FROM alpine:3.21
RUN adduser -D -u 10001 app
COPY --from=build /out/ /app/
USER app
ENTRYPOINT ["/app/api"]
