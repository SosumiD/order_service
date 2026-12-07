#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
if [[ -f .env ]]; then
  set -a
  source .env
  set +a
fi
base="${BASE_URL:-http://localhost:8080}"
json_field() { python -c "import json,sys; print(json.load(sys.stdin)['$1'])"; }
login() {
  local data
  data=$(python -c 'import json,sys; print(json.dumps({"username":sys.argv[1],"password":sys.argv[2]}))' "$1" "$2")
  curl -fsS -X POST "$base/api/v1/auth/token" -H 'Content-Type: application/json' -d "$data" | json_field access_token
}
expect() {
  local wanted=$1; shift
  local actual
  actual=$(curl -sS -o /dev/null -w '%{http_code}' "$@")
  [[ "$actual" == "$wanted" ]] || { echo "Expected $wanted, got $actual: $*" >&2; exit 1; }
  echo "HTTP $wanted OK"
}
expect 200 "$base/health"
expect 405 -X POST "$base/health"
expect 401 "$base/api/v1/orders"
writer=$(login writer "${WRITER_PASSWORD:?set WRITER_PASSWORD}")
reader=$(login reader "${READER_PASSWORD:?set READER_PASSWORD}")
body='{"items":[{"name":"Keyboard","quantity":2,"price":500}]}'
expect 403 -X POST "$base/api/v1/orders" -H "Authorization: Bearer $reader" -H 'Content-Type: application/json' -d "$body"
created=$(curl -fsS -X POST "$base/api/v1/orders" -H "Authorization: Bearer $writer" -H 'Content-Type: application/json' -d "$body")
id=$(printf '%s' "$created" | json_field id)
printf '%s' "$created" | python -c 'import json,sys; o=json.load(sys.stdin); assert o["status"]=="new" and o["total_price"]==1000'
path="$base/api/v1/orders/$id"
expect 200 "$base/api/v1/orders" -H "Authorization: Bearer $reader"
expect 200 "$path" -H "Authorization: Bearer $reader"
expect 409 -X PATCH "$path/status" -H "Authorization: Bearer $writer" -H 'Content-Type: application/json' -d '{"status":"completed"}'
expect 200 -X PATCH "$path/status" -H "Authorization: Bearer $writer" -H 'Content-Type: application/json' -d '{"status":"processing"}'
expect 200 -X PATCH "$path/status" -H "Authorization: Bearer $writer" -H 'Content-Type: application/json' -d '{"status":"completed"}'
expect 409 -X PATCH "$path/status" -H "Authorization: Bearer $writer" -H 'Content-Type: application/json' -d '{"status":"cancelled"}'
curl -fsS "$path/history" -H "Authorization: Bearer $reader" | python -c 'import json,sys; assert [h["status"] for h in json.load(sys.stdin)]==["new","processing","completed"]'
expect 200 "$base/swagger/"
expect 200 "$base/swagger/openapi.json"
expect 200 "$base/swagger/vendor/swagger-ui-bundle.js"
docker compose stop api
api_id=$(docker compose ps -aq api)
[[ "$(docker inspect -f '{{.State.ExitCode}}' "$api_id")" == "0" ]]
docker compose up --wait --wait-timeout 60 api
curl -fsS "$path" -H "Authorization: Bearer $reader" | python -c 'import json,sys; assert json.load(sys.stdin)["status"]=="completed"'
echo 'REST, JWT, gRPC status transitions, Swagger and persistence OK'
