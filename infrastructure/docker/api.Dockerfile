FROM golang:1.26-alpine AS builder
WORKDIR /src
COPY apps/api/go.mod apps/api/go.sum ./apps/api/
RUN cd apps/api && go mod download
COPY apps/api ./apps/api
RUN cd apps/api && CGO_ENABLED=0 GOOS=linux go build -o /out/server ./cmd/server && CGO_ENABLED=0 GOOS=linux go build -o /out/worker ./cmd/worker && CGO_ENABLED=0 GOOS=linux go build -o /out/migrate ./cmd/migrate

FROM alpine:3.21
RUN adduser -D -u 10001 appuser
WORKDIR /app
COPY --from=builder /out/server /app/server
COPY --from=builder /out/worker /app/worker
COPY --from=builder /out/migrate /app/migrate
COPY database/migrations /app/database/migrations
USER appuser
EXPOSE 8090
CMD ["/app/server"]
