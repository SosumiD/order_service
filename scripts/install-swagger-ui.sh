#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../docs/vendor"
version=5.17.14
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
curl -fsSL --retry 3 "https://registry.npmjs.org/swagger-ui-dist/-/swagger-ui-dist-${version}.tgz" -o "$tmp/swagger.tgz"
tar -xzf "$tmp/swagger.tgz" -C "$tmp"
cp "$tmp/package/swagger-ui-bundle.js" "$tmp/package/swagger-ui.css" "$tmp/package/LICENSE" .
for file in NOTICE swagger-ui-bundle.js.LICENSE.txt; do
  if [[ -f "$tmp/package/$file" ]]; then cp "$tmp/package/$file" .; fi
done
