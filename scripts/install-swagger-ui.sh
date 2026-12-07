#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../docs/vendor"
version=5.17.14
base="https://raw.githubusercontent.com/swagger-api/swagger-ui/v${version}"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
for file in swagger-ui-bundle.js swagger-ui.css swagger-ui-bundle.js.LICENSE.txt; do
  curl -fsSL "$base/dist/$file" -o "$tmp/$file"
done
curl -fsSL "$base/LICENSE" -o "$tmp/LICENSE.swagger-ui"
mv "$tmp"/* .
