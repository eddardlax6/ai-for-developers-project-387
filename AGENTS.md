# Календарь звонков

- Для бекенда используем Go.
- Для этого курса храним `AGENTS.md` в корне репозитория. Для остальных проектов рабочие инструкции храним только в `/Users/edd/codex`.
- Оформляем сообщения коммитов по Conventional Commits, например `feat: добавить календарь`.
- Коммит реализации ссылается на тикет, который закрывает: номер тикета ставим в конце заголовка в скобках, например `feat: запись на свободный слот (#12)`.
- Релизы собирает release-please из коммитов в `main` (`.github/workflows/release-please.yml`): Release PR с `CHANGELOG.md`, после вливания — тег и GitHub Release.
- Создаём коммиты и выполняем `git push` только по отдельной явной просьбе пользователя для каждого действия.
- Генерируемые пути — `generated/` (OpenAPI из TypeSpec) и `web/src/sdk/` (клиентский SDK). Их не правим руками: меняем контракт в `api/main.tsp`, затем запускаем генерацию. Фронтенд обращается к API только через сгенерированный SDK.

## Команды

- Локальный запуск — `docker compose up -d`. Фронтенд открывается на `http://localhost:5173`, API доступен через него по пути `/api/health`. При старте фронтенд устанавливает зависимости и генерирует SDK из `api/main.tsp`. Сервис `e2e` при этом не запускается — он работает по отдельной команде.
- Логи — `docker compose logs -f`. Остановка — `docker compose down`.
- Production-образ — `docker build -t calendar .` и `docker run --rm -p 3000:3000 -e PORT=3000 calendar`: приложение открывается на `http://localhost:3000`, страницы и API раздаёт сам Go-сервер (порт внутри контейнера — переменная `PORT`). Стек с образом и браузерными тестами против него — `docker compose -f compose.prod.yaml up -d --build`, затем `docker compose -f compose.prod.yaml run --rm e2e`.
- Генерация OpenAPI и SDK одной командой — `npm run generate`, в работающем контейнере — `docker compose exec web npm run generate`.
- Ручная проверка ответа API — `docker compose exec api wget -qO- http://127.0.0.1:8080/api/event-types` (в контейнере `api` нет `curl`, а `wget` уже используется в healthcheck).
- Все проверки локально и в GitHub Actions — `sh scripts/check.sh`. Команда поднимает временные контейнеры и запускает по порядку: `go vet` и Go-тесты API (HTTP-тесты на настоящий роутер), генерацию OpenAPI и SDK из `api/main.tsp`, линтеры (biome), проверку `check:sdk-only` (вне `web/src/sdk/` нет ручных обращений к API, а SDK используется), сборку с проверкой типов, дымовой HTTP-тест `test:smoke` и браузерный тест `test:e2e` на Playwright. Затем она собирает production-образ по `Dockerfile`, поднимает его в отдельном compose-проекте (`compose.prod.yaml`) с нестандартным `PORT` и прогоняет те же сценарии из `e2e/` против готового образа без dev-сервера. После прогона все временные контейнеры и тома удаляются.
- Браузерный тест отдельно — `docker compose run --rm e2e`: поднимает `api` и `web` как зависимости, ставит зависимости Node в отдельный том и запускает сценарии из `e2e/` против настоящего стека (без подмены ответов API). Трейс упавшего теста лежит в `test-results/`.
- Отдельно в работающих контейнерах — `docker compose exec api go test ./...`, `docker compose exec api go vet ./...`, `docker compose exec web npm run lint`, `docker compose exec web npm run check:sdk-only`, `docker compose exec web npm run build` и `docker compose exec web npm run test:smoke`.

## Agent skills

В Codex вызывайте скилл по имени, например «Запусти скилл wayfinder». Установленные инструкции находятся в `.agents/skills/`.

- Карты решений, спецификации и тикеты ведём в [GitHub Issues проекта](docs/agents/issue-tracker.md).
- Для разбора задач используем [пять стандартных меток](docs/agents/triage-labels.md).
- Термины и архитектурные решения записываем по [правилам предметной области](docs/agents/domain.md).

## Автоматизация в GitHub

- Проверить автоматизацию — `node --test scripts/*.test.mjs`, синтаксис workflows — `actionlint`. Полная проверка приложения — `sh scripts/check.sh`.
- Команды владельца описаны в [README](README.md#команды-владельца). При работе в Actions команда implement-spec разрешает коммиты в выделенную ветку и публикацию PR после проверки согласования. Команда исправления в PR разрешает коммит и отправку в ту же ветку. Push и создание PR выполняет отдельный шаг workflow.
- Для реализации проверьте список утверждённых тикетов и их зависимости. При изменении объёма верните вопрос владельцу. Для ревью используйте REVIEW.md. Слияние остаётся за человеком.
