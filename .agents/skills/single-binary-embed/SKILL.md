---
name: single-binary-embed
description: Pattern for embedding the built Vue.js frontend (web/dist) into the GoFiber v2 single binary via go:embed and fs.Sub.
---

# Skill: Single-Binary Embedded Frontend (`main.go` + Fiber)

Modeled after `sawang-template/main.go`, Lifetime compiles into a single self-contained binary with zero external asset directories.

## 1. `main.go` Embed Pattern

```go
package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
)

//go:embed all:web/dist
var embeddedFrontend embed.FS

func loadWebFS() fs.FS {
	webFS, err := fs.Sub(embeddedFrontend, "web/dist")
	if err != nil {
		log.Fatalf("failed to load embedded frontend: %v", err)
	}
	return webFS
}
```

## 2. GoFiber v2 Static + SPA Fallback

In `server/router/router.go`:
1. Register `/health` and `/api/v1/*` routes **first**.
2. Serve static files from `http.FS(webFS)` using `github.com/gofiber/fiber/v2/middleware/filesystem`:
   ```go
   app.Use("/", filesystem.New(filesystem.Config{
       Root:         http.FS(webFS),
       Browse:       false,
       Index:        "index.html",
       NotFoundFile: "index.html",
   }))
   ```
3. Ensure `/api/*` requests never fall back to `index.html` (register API 404 handler on `/api/*` before the SPA middleware).

## 3. Build Requirement
`//go:embed all:web/dist` requires `web/dist/` to exist at compile time. Always run `(cd web && npm run build)` before `go build`.
