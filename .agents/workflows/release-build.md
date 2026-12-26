# Workflow: Release Build (`curl | bash` & Docker)

1. Build cross-platform single binaries (`linux/amd64`, `linux/arm64`, `darwin/amd64`, `darwin/arm64`) and `checksums.txt`:
   ```sh
   ./.agents/scripts/build_release.sh v0.1.0
   ```
2. Verify Docker image build locally:
   ```sh
   docker build -t swcs/lifetime:latest .
   ```
3. Test container startup with persistent SQLite volume:
   ```sh
   docker run --rm -p 3000:3000 -v "$(pwd)/storage:/app/storage" swcs/lifetime:latest
   ```
