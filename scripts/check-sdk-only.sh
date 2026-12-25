#!/bin/sh
# Фронтенд обращается к API только через сгенерированный SDK (web/src/sdk/).
# Ручные обращения вне SDK ломают границу контракта, поэтому ищем их механически.
set -eu

cd "$(dirname "$0")/.."

pattern='fetch\(|XMLHttpRequest|axios|/api/'

if grep -rnE "$pattern" web/src --exclude-dir=sdk; then
  echo "ОШИБКА: найдено ручное обращение к API вне web/src/sdk/ — используйте DefaultService из SDK" >&2
  exit 1
fi

if ! grep -rqE 'DefaultService\.' web/src --exclude-dir=sdk; then
  echo "ОШИБКА: фронтенд не использует сгенерированный SDK (DefaultService)" >&2
  exit 1
fi

echo "OK: вне web/src/sdk/ нет ручных обращений к API, SDK используется"
