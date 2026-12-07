package docs

import "embed"

//go:embed index.html openapi.json local.js local.css vendor
var Files embed.FS
