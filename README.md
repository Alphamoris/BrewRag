<!-- Modified for BrewRag on 2026-12-30; see MODIFICATIONS.md. -->
# BrewRag

BrewRag is a document intelligence and retrieval augmented generation workspace. It combines document ingestion, citations, model integrations, datasets, chat and agent workflows.

This independent source distribution contains a Go backend, React/Vite frontend, Tauri desktop shell and Python SDK. Product identifiers, services, packages and configuration use BrewRag. There is no public BrewRag container registry or source remote configured; build images locally.

- [Installation and deployment](docs/installation.md)
- [Development and validation](docs/development.md)
- [Configuration](docs/configuration.md)
- [Documentation index](docs/README.md)
- [Modification record](MODIFICATIONS.md)

Start with the installation guide. A complete deployment needs a supported document engine, SQL database, object storage, Redis and configured model providers. Review development credentials in `docker/.env` before exposing a deployment.

## License

Distributed under Apache License 2.0. See [LICENSE](LICENSE) and [NOTICE](NOTICE) for required attribution and provenance. Third-party dependencies, models and native libraries retain their own licenses. No upstream commit or contributor history is included in this Git repository.
