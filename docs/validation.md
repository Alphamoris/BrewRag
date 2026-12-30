# BrewRag validation — 2026-12-30

Validated in this source checkout:

- Frontend production build: passed with `VITE_BUILD_SOURCEMAP=false VITE_MINIFY=esbuild npm run build`. Vite reports existing large-chunk and Tailwind plugin warnings.
- TypeScript: `tsc --noEmit` passed.
- Frontend formatting: `oxfmt --check src vite.config.ts` passed.
- Frontend lint: `oxlint src` passed with warnings in the inherited application code.
- Jest: 3 suites, 17 tests passed covering local Help, the home banner carousel and user preferences.
- Go: `go test -tags test_dep ./tools/buildguard ./tools/licensecheck ./tools/weblicensecheck` passed using the declared Go toolchain with its correct GOROOT and offline module access.
- Go source license audit: `go run ./tools/licensecheck --all` passed.
- Python: 171 source files parsed successfully; TOML configuration parsed successfully. The renamed SDK imports, constructs a client and lists datasets against a mocked transport successfully.
- Compose: `docker compose --profile cpu config --quiet` passed.
- Branding: `python3 scripts/check_branding.py` passed. The audit explicitly lists 24 retained source matches for legal provenance, legal-owner detection, native dependency releases, external provider endpoints and external test fixtures. There are no other contiguous old-product-name matches in audited source or file paths. Required notices are included with the SDK and production container.
- Legal preservation: root LICENSE is byte-for-byte unchanged. All 6,890 original copyright/SPDX lines in retained files were checked against the source snapshot and preserved.

## Validation limits

The complete backend build was attempted with `build.sh --go` and stopped because `uv` is unavailable. Native libraries and model resources are not prepared in this environment. No further tools or dependencies were installed after the instruction to avoid installations. Live ingestion, retrieval, chat, databases, provider integration, desktop packaging and SDK integration suites were not run; runtime functionality is not certified by the static and mocked checks above. Python pytest is also unavailable.

`make lint-code-fast` does not exist in this repository; it belongs to the surrounding Temporal workspace. BrewRag's own lint and guard commands above were used. The surrounding Temporal source was not modified.

## Repository checks

The source was obtained with `gh repo clone`. The cloned Git database was discarded and replaced with a new repository on `main`, with no remote or inherited refs. The initial commit uses Dhanush Kumar S <alphamoris45@gmail.com>, with author and committer dates on 2026-12-30 UTC. Verify with:

```sh
git rev-list --count HEAD
git log --format=fuller
git remote -v
git status --short
```

The expected state is one root commit, no remotes and a clean working tree. Source provenance is retained in NOTICE, independently of Git history.
