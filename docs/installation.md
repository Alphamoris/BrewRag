# Install BrewRag

Build from this checkout; no independently published BrewRag images are assumed.

## Native prerequisites

Use Linux amd64 or arm64, Docker with BuildKit/Compose, Node.js 24, npm, Python 3.13 with uv, and the Go toolchain declared in go.mod. Native Go builds also need a C/C++ toolchain and the pinned native libraries.

From the repository root:

```sh
uv sync
uv run tools/scripts/download_dev_deps.py
uv run deps/download_deps.py
docker build -f deps/Dockerfile -t brewrag-deps:local deps
docker build --build-context native-libs="$HOME/brewrag-native-libs" -t brewrag:local .
```

Native libraries and models are substantial downloads. The dependency downloader uses third-party release repositories intentionally. Set `BREWRAG_NATIVE_LIBS_DIR` to customize its cache and pass that same directory as the Docker native-libs context.

## Start services

Review `docker/.env`, change passwords, and select a document engine and CPU/GPU profile. `BREWRAG_IMAGE=brewrag:local` uses the image you built.

```sh
cd docker
docker compose --profile cpu config
docker compose --profile cpu up -d
```

Follow `docker compose logs -f` until services are ready. Open the HTTP port configured in `.env` (default 80). Register an account, configure a chat and embedding model in settings, create a dataset, upload a small document, wait for parsing, then create a chat using the dataset and verify a cited answer.

Stop with `docker compose --profile cpu down`. Named volumes preserve data. Back up SQL, document-engine and object-store data before upgrades. Never run volume deletion commands against production without a verified backup.
