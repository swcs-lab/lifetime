# Rule: Single-Binary Embedded Frontend

1. **Embed Directive in `main.go`**:
   - `main.go` **MUST** embed the compiled Vue.js `web/dist` directory:
     ```go
     //go:embed all:web/dist
     var embeddedFrontend embed.FS
     ```
   - Extract the sub-filesystem via `fs.Sub(embeddedFrontend, "web/dist")` before passing to the router.

2. **Build Order**:
   - `web/dist` **MUST** be built (`npm run build` / `bun run build`) before `go build` so the embedded assets are always up to date.

3. **SPA Fallback Routing**:
   - API routes (`/api/v1/*`, `/health`) take precedence.
   - Static files from `webFS` are served with appropriate MIME types and cache headers.
   - Non-API 404s fall back to `index.html` to support Vue Router HTML5 history mode.

4. **Binary Output**:
   - All compiled binaries **MUST** be written to `bin/` (e.g., `bin/lifetime`), never to the project root or `tmp/`.
