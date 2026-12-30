# Develop BrewRag

Read `AGENTS.md` and directory-specific guidance. The Go module is `brewrag`; the Python client is `brewrag_sdk` and its entry point is `BrewRag`. Build outputs are `bin/brewrag_server` and `bin/brewrag-cli`.

```sh
# Frontend (separate terminal, backend on port 9380)
cd web
npm ci
npm run dev
# Verification
npm run lint
npm run build
npx jest --runInBand
```

From the repository root, install native dependencies as described in [installation](installation.md), then:

```sh
./build.sh --go
./bin/brewrag_server --help
# Supply relevant package paths for focused tests.
BREWRAG_GO_TAGS=test_dep ./build.sh --test ./internal/common/...
python3 scripts/check_branding.py
```

Backend builds use CGO and pinned Office/PDF/ONNX/Infinity dependencies. Direct `go build` without the native setup is insufficient. Integration tests need the configured external services and models. Desktop builds use `desktop/build.sh`; read its platform prerequisites before packaging.

Install the SDK locally with `pip install ./sdk/python`; it is not assumed to be published under the new package name. Existing upstream installation names, environment variable prefixes, module imports, volumes and API examples have been renamed. Existing upstream deployments require a planned data/configuration migration before using this independent distribution.

Choose a new Git remote with `git remote add origin <your-repository-url>` when ready. No upstream workflows publish releases or contact upstream maintainers.
