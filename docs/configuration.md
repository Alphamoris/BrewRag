# Configure BrewRag

- `docker/.env`: deployment profiles, local image, database/storage credentials and exposed ports.
- `docker/service_conf.yaml.template`: runtime settings rendered by the entrypoint.
- `conf/service_conf.yaml`: source-development settings.
- `conf/llm_factories.json`: provider definitions; third-party endpoint identifiers remain unchanged.
- `web/src/conf.json`: application name, BrewRag.
- `web/.env*`: frontend API URL, base path, build target and bundling options.
- `desktop/src-tauri/tauri.conf.json`: desktop identity `app.brewrag.desktop`.

Use the `BREWRAG_` environment variable names shown in the templates and build scripts. Source builds default to a native library cache at `~/brewrag-native-libs`. External model providers need credentials configured in the application; never commit real API keys. Persist storage volumes and back up all backing services together.

For detailed option descriptions, see [deployment reference](../docker/README.md) and the guides in `administrator/` and `guides/`. Some provider or model names refer to independent third parties, as do preserved copyright notices.
