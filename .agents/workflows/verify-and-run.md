# Workflow: Verify and Run

1. Run full verification (FE lint/build, `golangci-lint`, Go tests, `CGO_ENABLED=0` single-binary build):
   ```sh
   ./.agents/scripts/verify.sh
   ```
2. Run the unified embedded binary:
   ```sh
   ./bin/lifetime
   ```
3. Verify endpoints:
   - App UI: `http://localhost:3000/`
   - Health: `http://localhost:3000/api/v1/health`
