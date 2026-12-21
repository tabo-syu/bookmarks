#!/bin/bash
# 使い方: ./run.sh rails|go [実行するテスト名の正規表現]
set -euo pipefail
cd "$(dirname "$0")"

export E2E_TARGET=${1:?対象（rails か go）を指定する}
export RUN=${2:-.}

(cd .. && CGO_ENABLED=0 go test -c -tags e2e -o e2e/.bin/e2e.test ./e2e)

compose() { docker compose --profile "$E2E_TARGET" --progress quiet "$@"; }
trap 'compose down -v' EXIT
compose up --build --abort-on-container-exit --exit-code-from tests --attach tests --no-log-prefix
