#!/bin/sh
set -eu

cd "$(dirname "$0")/.."
export COMPOSE_PROJECT_NAME="xec-check-$$"
export WEB_PORT=0
export APP_PORT=0

# Production-стек из compose.prod.yaml — в отдельном compose-проекте.
prod() {
  docker compose -f compose.prod.yaml -p "${COMPOSE_PROJECT_NAME}-prod" "$@"
}

# Профиль нужен, чтобы down увидел сервис e2e и удалил его том с зависимостями.
trap 'docker compose --profile "*" down --volumes; prod --profile "*" down --volumes' EXIT

docker compose up -d --wait --wait-timeout 300 || {
  docker compose logs
  exit 1
}
docker compose exec -T api go vet ./...
docker compose exec -T api go test ./...
docker compose exec -T web npm run generate
docker compose exec -T web npm run lint
docker compose exec -T web npm run check:sdk-only
docker compose exec -T web npm run build
docker compose exec -T web npm run test:smoke
docker compose run --rm e2e || {
  docker compose logs --tail 50 web
  exit 1
}

# Production-образ из Dockerfile. Приложение в контейнере слушает PORT=3000 — не порт
# по умолчанию, — а браузерные сценарии из e2e/ идут против готового образа без dev-сервера.
prod up -d --build --wait --wait-timeout 300 || {
  prod logs
  exit 1
}
prod run --rm e2e || {
  prod logs --tail 50 app
  exit 1
}
