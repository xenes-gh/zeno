#!/usr/bin/env bash
# Помощник для запуска частей Zeno при разработке.
# Работает из любого терминала, не только из редактора.
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
ENV_FILE="$ROOT_DIR/.env"
DEFAULT_API_PORT="8080"

usage() {
	cat <<'TEXT'
Использование: scripts/dev.sh <команда>

  db     поднять PostgreSQL в Docker (остаётся работать в фоне)
  api    запустить Go-сервис (миграции применяются автоматически)
  web    запустить фронтенд на Vite
  test   прогнать тесты бэкенда, включая сценарии с базой
TEXT
}

require_env_file() {
	if [[ ! -f "$ENV_FILE" ]]; then
		echo "Не найден $ENV_FILE" >&2
		echo "Скопируй шаблон и заполни значения: cp .env.example .env" >&2
		exit 1
	fi
}

load_env() {
	require_env_file

	set -a
	# shellcheck disable=SC1090
	source "$ENV_FILE"
	set +a

	if [[ -z "${POSTGRES_PASSWORD:-}" || -z "${JWT_SECRET:-}" ]]; then
		echo "В .env должны быть заполнены POSTGRES_PASSWORD и JWT_SECRET" >&2
		exit 1
	fi
}

# Внутри контейнеров база называется postgres, с хоста — 127.0.0.1.
database_url() {
	echo "postgres://${POSTGRES_USER:-zeno}:${POSTGRES_PASSWORD}@127.0.0.1:5432/${POSTGRES_DB:-zeno}?sslmode=disable"
}

case "${1:-}" in
db)
	require_env_file
	cd "$ROOT_DIR"
	docker compose --profile full up -d postgres
	echo "PostgreSQL поднят и слушает 127.0.0.1:5432"
	;;
api)
	load_env
	cd "$ROOT_DIR/zeno_back"
	DATABASE_URL="$(database_url)" HTTP_ADDR=":${API_PORT:-$DEFAULT_API_PORT}" exec go run ./cmd/api
	;;
web)
	cd "$ROOT_DIR/zeno_front"
	exec npm run dev
	;;
test)
	load_env
	cd "$ROOT_DIR/zeno_back"
	TEST_DATABASE_URL="$(database_url)" exec go test ./... -count=1
	;;
*)
	usage
	exit 1
	;;
esac
