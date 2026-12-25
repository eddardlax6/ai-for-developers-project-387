# Production-образ приложения: Go-сервер с API и собранным фронтендом в одном
# бинарнике. Контекст сборки — корень репозитория; всё лишнее отсекает .dockerignore.

# --- Фронтенд: зависимости, генерация SDK из api/main.tsp и сборка страниц ---
FROM node:22.16.0-bookworm-slim AS frontend
WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci
COPY api ./api
COPY web ./web
RUN npm run build

# --- Сервер: статический бинарник без CGO ---
FROM golang:1.26.0-alpine AS backend
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/calendar ./cmd/calendar

# --- Приложение: минимальный образ с бинарником и статикой, непривилегированный пользователь ---
FROM alpine:3.22
RUN adduser -D -u 10001 app
COPY --from=backend /out/calendar /app/calendar
COPY --from=frontend /src/web/dist /app/static
ENV PORT=8080 \
    STATIC_DIR=/app/static
EXPOSE 8080
USER app
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s \
  CMD wget -q -O /dev/null http://127.0.0.1:$PORT/api/health || exit 1
ENTRYPOINT ["/app/calendar"]
