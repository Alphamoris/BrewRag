<!-- Modified for Operator on 2026-12-30; see MODIFICATIONS.md. -->

<div align="center">

# Operator

### Turn scattered information into evidence-backed answers and useful AI workflows.

A self-hosted workspace for document intelligence, knowledge retrieval, and agent automation.

**Ingest thoughtfully · Retrieve with context · Answer with evidence · Automate with control**

[Explore the capabilities](#what-you-can-build) · [Understand the architecture](#inside-the-system) · [Deploy locally](#run-your-first-workspace) · [Develop](#build-and-extend)

</div>

---

## Your knowledge, ready to work

Useful AI starts before the first prompt. It starts with extracting the right information, keeping it connected to its source, finding it when a question arrives, and giving applications a dependable way to use it.

**Operator brings those stages into one workspace.** Connect business information, process complex documents, organize searchable datasets, build assistants, and assemble agent workflows. Inspect the material behind an answer and tune the pipeline that produced it.

The platform combines a **Go backend**, a **React and TypeScript interface**, a **Python SDK**, and a **Tauri desktop shell**. Model providers, document engines, and data connectors sit behind dedicated integration boundaries, giving teams room to adapt the system to their infrastructure and applications.

> **Naming in this checkout:** Operator is the product name used in this README. Repository paths, executable names, SDK imports, configuration variables, and the application UI currently retain the `BrewRag` identity. The instructions below use those existing identifiers so they match the code. A complete application rename is separate from this README update.

## Navigate

- [What you can build](#what-you-can-build)
- [The knowledge-to-answer journey](#the-knowledge-to-answer-journey)
- [Capabilities in depth](#capabilities-in-depth)
- [Inside the system](#inside-the-system)
- [Engineering decisions and the challenges they address](#engineering-decisions-and-the-challenges-they-address)
- [Connectors, models, and storage](#connectors-models-and-storage)
- [Run your first workspace](#run-your-first-workspace)
- [Build and extend](#build-and-extend)
- [Operations and deployment considerations](#operations-and-deployment-considerations)
- [Validation and delivery status](#validation-and-delivery-status)
- [Documentation map](#documentation-map)

## What you can build

| Experience | How Operator supports it |
| :--- | :--- |
| **An internal knowledge assistant** | Combine selected datasets with conversational retrieval and source citations. |
| **A document research workspace** | Parse source files, inspect chunks, test retrieval, and follow evidence back to documents. |
| **A connected support assistant** | Synchronize material from support, collaboration, and documentation systems into searchable knowledge. |
| **An agent with access to organizational context** | Combine model calls, retrieval, tools, branching, and human input in a visual workflow. |
| **A knowledge exploration application** | Compile document and dataset content into structured artifacts such as wikis, graphs, and navigation trees. |
| **An embedded retrieval service** | Integrate through HTTP APIs, the Python SDK, OpenAI-compatible chat endpoints, or MCP interfaces. |
| **A desktop knowledge workspace** | Build the Tauri application with the desktop backend configuration and local folder ingestion. |

These are application patterns supported by the codebase. Their deployment requirements vary with the selected parsers, models, connectors, and storage services.

## The knowledge-to-answer journey

```mermaid
flowchart LR
    A[Files and connected sources] --> B[Parse and extract]
    B --> C[Chunk, enrich, and embed]
    C --> D[(Searchable datasets)]
    D --> E[Retrieve and rank evidence]
    E --> F[Generate a cited answer]
    D --> G[Compile structured knowledge]
    G --> E
    E --> H[Agent tools and workflows]
    H --> F
```

1. **Bring information in.** Upload documents or configure a source connector with an appropriate synchronization schedule.
2. **Make the content usable.** Select parsing and chunking behavior, extract content, and generate embeddings with the configured models.
3. **Inspect the knowledge.** Review documents, processing progress, chunks, metadata, and retrieval results before building an assistant around them.
4. **Choose the interaction.** Offer conversational answers, direct search, or a multi-step agent workflow.
5. **Keep the evidence visible.** Use references and citations to inspect the retrieved material supporting an answer.
6. **Iterate deliberately.** Adjust parsing, models, retrieval settings, and workflow structure as your collection and use case evolve.

## Capabilities in depth

### 1. Document intelligence

The ingestion layer handles the transformation from raw source material to retrieval-ready content.

- **Multiple document families:** PDFs, scanned and image-based content, Word documents, spreadsheets, presentations, HTML, Markdown, and plain text have parsing paths in the repository.
- **Layout-aware processing:** document processing includes OCR, table handling, image extraction, and PDF-specific structure and media handling.
- **Configurable parser selection:** use the available parsing backends and vision integrations according to document type and deployment resources.
- **Purposeful chunking:** choose templates and chunking behavior appropriate to the material instead of treating every collection as identical text.
- **Enrichment:** extraction components support metadata-oriented processing, keyword and question generation, and embedding preparation.
- **Operational feedback:** document and ingestion progress tracking make processing state visible to the application.

Parser coverage and extraction quality depend on the selected backend, native dependencies, model resources, language, and source quality. Review representative documents before committing to a large ingestion run.

### 2. Search and retrieval

Retrieval provides several ways to find relevant information and assemble useful context.

- **Keyword retrieval** for explicit terms and exact concepts.
- **Semantic retrieval** for related meaning beyond the wording of a query.
- **Hybrid retrieval** to combine lexical and embedding-based evidence.
- **Reranking and retrieval controls** to refine the context sent to a model.
- **Metadata filtering** to narrow searches to the intended document scope.
- **Retrieval testing** to inspect matches and tune a dataset independently of answer generation.
- **Agentic retrieval** with tools for searching chunks, listing content, reading document structure, and exploring compiled knowledge over multiple steps.

The agentic retrieval configuration separates tool selection and prompts from the core retrieval implementation. Teams can adapt the search strategy without embedding every decision in application code.

### 3. Answers with inspectable evidence

The chat experience connects model-generated responses to the retrieved material used to produce them.

- Configure assistants against selected datasets and model settings.
- Stream responses and maintain conversation sessions.
- Attach citations and source references to supported responses.
- Inspect source chunks and document context when reviewing an answer.
- Tune prompts and retrieval behavior for the needs of each assistant.
- Integrate chat into another application through API endpoints and SDK calls.

Citations make evidence easier to inspect. They do not replace human review for consequential decisions or guarantee that every generated statement is correct.

### 4. Knowledge compilation

Searchable chunks are one representation of knowledge. Compilation provides additional structures for organization and navigation.

The repository includes compilation templates and processing paths for **wikis, graphs, trees, PageIndex, mind maps, timelines, and skills**. Document and dataset artifact services support managing the resulting knowledge, while retrieval tools can use compiled graphs and navigation structures as additional context.

This supports workflows such as building a navigable overview of a collection, following relationships across extracted concepts, or narrowing a broad question through a document hierarchy before reading detailed evidence. Compilation requires the relevant templates, models, and configuration; it is an additional processing stage rather than a substitute for the source documents.

### 5. Visual agents and orchestration

The agent workspace combines a visual canvas with a component-based execution runtime.

| Building block | Purpose |
| :--- | :--- |
| **Model and agent components** | Generate responses and coordinate tool use with configured models. |
| **Retrieval components** | Bring dataset evidence into a workflow. |
| **Switching and categorization** | Route execution according to conditions or classification results. |
| **Loops and parallel branches** | Express repeated work and independent processing paths. |
| **Variables and data transformations** | Pass, aggregate, and reshape values between components. |
| **User input components** | Collect information needed to continue an interaction. |
| **Invocation and tools** | Connect supported external operations and MCP tools. |
| **Document and spreadsheet components** | Produce or process supported structured outputs and artifacts. |

Agent and ingestion components register with a shared runtime catalog. The canvas resolves component definitions and parameters into an executable graph, while individual components own their model, retrieval, or transformation behavior.

### 6. Integration surfaces

- **HTTP APIs** expose datasets, documents, chunks, chats, sessions, agents, connectors, and related application resources.
- **Python SDK** supports programmatic use of the dataset, document, chunk, chat, and agent APIs.
- **OpenAI-compatible chat endpoints** provide an integration path for clients that support configurable service endpoints.
- **MCP client and server interfaces** connect supported tools and retrieval capabilities with compatible applications.
- **External retrieval integration** includes a Dify retrieval endpoint.
- **Memory APIs and workflow components** provide configurable memory-related functionality for supported experiences.

Authentication, endpoint support, and response behavior depend on the interface. Consult the API documentation and the actual client implementation for your integration.

## Inside the system

```mermaid
flowchart TB
    Web[React and TypeScript web workspace]
    Desktop[Tauri desktop shell]
    Clients[Python SDK and HTTP clients]
    API[Go API and application services]
    Admin[Administration]
    Sync[Source synchronization]
    Ingest[Document ingestion]
    Chat[Chat and agent execution]
    SQL[(Relational metadata)]
    Objects[(Object storage)]
    Search[(Document and vector engine)]
    Runtime[(Cache, queues, and event storage)]
    Models[Configured model providers]

    Web --> API
    Desktop --> API
    Clients --> API
    API --> Admin
    API --> Sync
    API --> Ingest
    API --> Chat
    Sync --> Ingest
    Ingest --> SQL
    Ingest --> Objects
    Ingest --> Search
    Ingest --> Runtime
    Chat --> SQL
    Chat --> Search
    Chat --> Runtime
    Ingest --> Models
    Chat --> Models
```

**Application layer.** The Go server exposes the application API and coordinates administration, ingestion, synchronization, and conversational execution. Its entry point supports running the service roles together or selecting supported roles with flags.

**Processing layer.** Native document processing and parser integrations prepare content. The ingestion pipeline uses graph-based component execution; the agent runtime assembles model, tool, and retrieval operations.

**Persistence layer.** Relational metadata, original files, indexed content, caches, queues, and analytical events have separate storage responsibilities. The exact topology follows the selected configuration and build mode.

**Experience layer.** React, TypeScript, and Vite power the browser interface. Tauri packages a desktop shell. The SDK and HTTP endpoints serve applications that need direct integration.

### A codebase with clear extension points

| Area | Location | Responsibility |
| :--- | :--- | :--- |
| Server bootstrap | [`cmd/`](cmd/) | Entry points, service selection, startup, and CLI behavior. |
| API boundary | [`internal/router/`](internal/router/), [`internal/handler/`](internal/handler/) | Routes, request handling, and interface contracts. |
| Application services | [`internal/service/`](internal/service/) | Dataset, document, file, artifact, and related business operations. |
| Ingestion | [`internal/ingestion/`](internal/ingestion/) | Parsing orchestration, chunking, enrichment, and indexing. |
| Document processing | [`internal/deepdoc/`](internal/deepdoc/), [`internal/parser/`](internal/parser/) | Native processing and format-specific extraction. |
| Retrieval | [`internal/rag/`](internal/rag/), [`internal/agentic_rag/`](internal/agentic_rag/) | Context assembly and iterative evidence retrieval. |
| Agent execution | [`internal/agent/`](internal/agent/) | Canvas, components, tools, and execution runtime. |
| Source synchronization | [`internal/syncer/`](internal/syncer/) | Connector implementations and synchronization tasks. |
| Storage integrations | [`internal/engine/`](internal/engine/), [`internal/storage/`](internal/storage/) | Search, cache, queue, event, and object-storage integrations. |
| User experiences | [`web/`](web/), [`desktop/`](desktop/) | Browser application and desktop packaging. |
| Developer integration | [`sdk/python/`](sdk/python/) | Python client and API-facing models. |

## Engineering decisions and the challenges they address

The difficult part of a knowledge application is preserving useful context across extraction, storage, retrieval, and generation. These are the mechanisms in the implementation that address those boundaries.

| Engineering challenge | How the implementation addresses it | Practical benefit |
| :--- | :--- | :--- |
| **Documents differ in layout and structure.** | Format-specific parsers, OCR and vision dispatch, table utilities, and configurable chunking sit ahead of indexing. | Processing can be adapted to the document instead of flattening every input through one path. |
| **Relevant evidence may use different words from the question.** | Keyword, semantic, hybrid, and reranked retrieval are available alongside metadata filters. | Retrieval can balance explicit terminology with meaning and scope. |
| **Complex questions require several evidence-gathering steps.** | Agentic retrieval exposes search, navigation, graph, and document-reading tools through configurable templates. | A retrieval strategy can inspect additional context before composing a response. |
| **Generated text can obscure its sources.** | Citation handling and source-reference tracking connect answers with retrieved evidence. | Users can inspect supporting material rather than relying only on the answer text. |
| **Repeated processing can waste expensive model calls.** | Parser, embedding, model-result, and media caches exist at component boundaries. Ingestion tracks progress and terminal run states. | Repeated work can reuse eligible cached results and expose processing outcomes. |
| **A canvas becomes hard to extend when every node is special-cased.** | A shared component registry, factories, parameter validation, and graph compilation separate definitions from execution. | New components have an established integration path. |
| **Data sources expose inconsistent pagination and update semantics.** | Connectors implement source-specific access behind a common registration and synchronization layer. | The rest of the ingestion system can work through a consistent integration boundary. |
| **Infrastructure requirements vary between deployments.** | Document engines and runtime backends are selected through configuration and build-specific implementations. | Server and desktop builds can share application code while using different storage arrangements. |
| **Credentials must survive background task scheduling safely.** | Connector credentials are decrypted when the connector task is constructed, with failures returned through the task path. | Missing keys become task errors rather than silently producing an incorrectly configured connector. |

**Recovery is explicit.** The ingestion pipeline starts its graph from the entry node on each run. Individual components decide when cached results can be reused; arbitrary pipeline checkpoint resume is not implemented. This distinction matters when estimating recovery time and model costs.

## Connectors, models, and storage

### Bring knowledge from the systems that own it

The built-in connector registry includes the following source families. Each connector needs its own credentials, scopes, configuration, and accessible service.

| Source family | Registered integrations |
| :--- | :--- |
| **Files and object storage** | Amazon S3, S3-compatible storage, Azure Blob Storage, Google Cloud Storage, Oracle Cloud storage, Cloudflare R2, Dropbox, Box, WebDAV, Seafile. |
| **Documents and collaboration** | Google Drive, OneDrive, SharePoint, Confluence, Notion, Slack, Microsoft Teams, Discord. |
| **Engineering and work tracking** | GitHub, GitLab, Bitbucket, Azure DevOps, Jira, Asana, Taskade. |
| **Mail, support, and business systems** | Gmail, Outlook, IMAP, Zendesk, Salesforce, Airtable, Mayday. |
| **Web and specialist collections** | RSS, sitemaps, REST APIs, Moodle, Zotero, Xquik. |
| **Databases and analytics** | MySQL, PostgreSQL, Google BigQuery. |

The desktop build also has a local folder source. Connector availability does not imply that the server reproduces every source system's authorization model; review source access and dataset permissions for your deployment.

### Choose models by role

The provider catalog includes integrations such as **OpenAI, Azure OpenAI, Anthropic, Gemini, Bedrock, Cohere, Jina, HuggingFace, Ollama, vLLM, and OpenAI-compatible endpoints**.

Configure the models needed for chat, embeddings, reranking, vision, or speech according to provider support. These are separate roles: changing an embedding model may require reprocessing indexed content, while selecting a chat model changes answer generation. Local model serving is possible through supported providers, but complete offline operation depends on every selected parser, model, and connector.

### Select a storage topology

The server build links document-engine implementations for **Elasticsearch, OpenSearch, Infinity, OceanBase/SeekDB, SereneDB, Vastbase, and openGauss**. Capabilities and setup requirements differ by engine; use its matching configuration and deployment instructions.

Other integration areas include relational metadata storage, object storage, Kvrocks, NATS JetStream, and ClickHouse. They serve different responsibilities and should not be treated as interchangeable databases.

The desktop build uses an Infinity document-engine path and embedded runtime backends. It is a distinct packaging and deployment mode with its own native prerequisites.

## Run your first workspace

### Prerequisites

For the documented source-build path, prepare Linux amd64 or arm64, Docker with BuildKit and Compose, Node.js 24, npm, Python 3.13 with uv, the Go version declared in [`go.mod`](go.mod), and a C/C++ toolchain. Native document libraries and model assets are substantial dependencies.

These commands are deployment instructions; they do not assume a published image or package release.

### 1. Get the source

```sh
gh repo clone Alphamoris/BrewRag
cd BrewRag
```

### 2. Prepare the native resources and build

```sh
uv sync
uv run tools/scripts/download_dev_deps.py
uv run deps/download_deps.py

docker build -f deps/Dockerfile -t brewrag-deps:local deps
docker build --build-context native-libs="$HOME/brewrag-native-libs" -t brewrag:local .
```

To use another native-library location, set `BREWRAG_NATIVE_LIBS_DIR` and pass the same directory as the Docker `native-libs` build context. See the [installation guide](docs/installation.md) for the full sequence.

### 3. Configure and start

Review [`docker/.env`](docker/.env) and the [configuration guide](docs/configuration.md). Set credentials, choose the document engine and profiles, and confirm `BREWRAG_IMAGE=brewrag:local`.

```sh
cd docker
docker compose --profile cpu config
docker compose --profile cpu up -d
docker compose logs -f
```

The web interface uses the configured HTTP port, which defaults to **80**. The API port defaults to **9380**. Service readiness and model configuration must be complete before ingestion and chat can work.

### 4. Complete a small end-to-end trial

1. Open the web interface and create an account if registration is enabled.
2. Configure an embedding model and a chat model.
3. Create a dataset and upload a small representative document.
4. Wait for processing to finish and inspect the resulting chunks.
5. Run a retrieval test using a question with an answer in the document.
6. Create an assistant using that dataset, ask the question, and inspect its citations.
7. Add a connector or workflow after the basic path works.

This trial checks extraction, indexing, retrieval, generation, and evidence together. A successful container startup alone does not verify those stages.

## Build and extend

### Frontend development

With the frontend dependencies prepared and the backend available:

```sh
cd web
npm run dev
```

Useful checks from `web/`:

```sh
npm run lint
npm run type-check
npm run format:check
npm run build
```

### Backend development

Prepare the native prerequisites described in the installation guide before building:

```sh
./build.sh --go
./bin/brewrag_server --help

# Focused tests; replace the package path with the area being changed.
BREWRAG_GO_TAGS=test_dep ./build.sh --test ./internal/common/...
```

Backend compilation uses CGO and pinned native libraries. Integration tests additionally require their configured backing services and models. Read [`AGENTS.md`](AGENTS.md) and the [development guide](docs/development.md) before changing runtime behavior.

### Python integration

Use the SDK from [`sdk/python/`](sdk/python/), with an API key created in the running application:

```python
import os
from brewrag_sdk import BrewRag

client = BrewRag(
    api_key=os.environ["BREWRAG_API_KEY"],
    base_url="http://localhost:9380",
)

for dataset in client.list_datasets():
    print(dataset.name)
```

The SDK package and class names above are the current code identifiers. See the [SDK README](sdk/python/README.md) for source installation instructions.

### Where customization belongs

- **Add a source:** implement and register a connector under `internal/syncer/connector/`.
- **Adjust document processing:** work in the parser, ingestion component, or chunker layer that owns the behavior.
- **Change retrieval strategy:** review `internal/rag/`, `internal/agentic_rag/`, and the relevant configuration templates.
- **Introduce an agent operation:** follow the component registration and runtime patterns in `internal/agent/`.
- **Adapt an experience:** update the corresponding React feature and API contract together.
- **Package desktop behavior:** review `desktop/` and the backend's `desktop` build-tag implementations.

## Operations and deployment considerations

A deployment combines application services with durable data and external integrations. Plan those pieces together.

| Area | Deployment work |
| :--- | :--- |
| **Credentials and access** | Replace development passwords, manage provider keys, review registration and authentication, and restrict administration endpoints. |
| **Network boundaries** | Configure HTTPS, ingress, exposed ports, and access to connector destinations and model providers. |
| **Durability** | Persist the required volumes and coordinate backups of metadata, indexed content, and original objects. |
| **Capacity** | Size parser CPU/GPU resources, embedding throughput, document-engine capacity, and model budgets for representative workloads. |
| **Observability** | Use service health endpoints, application logs, ingestion progress, and configured tracing or analytics integrations. |
| **Upgrades** | Review schema and configuration changes, back up state, and verify migrations in a representative environment. |
| **Data handling** | Review what content is sent to each external model and connector, along with retention and access policies. |

The tree contains enterprise extension seams and development-oriented subsystems. Their presence is not a guarantee that every enterprise feature or experimental runtime is available in this distribution. In particular, the separate graph harness is not wired into the standard server entry point.

## Validation and delivery status

The repository includes frontend lint/build checks, a branding audit, a focused Help-menu test in CI, backend guard tools, and broader test suites for individual subsystems.

The recorded checkout validation includes a successful frontend production build, TypeScript checking, **17 tests across three frontend suites**, Go build and license guard tests, a mocked Python SDK smoke test, and Docker Compose configuration validation. These checks cover specific build and interface boundaries rather than a complete production deployment.

**Live backend ingestion, retrieval, chat, provider integrations, and desktop packaging have not been validated in this environment.** The full backend build requires native resources and tooling that were unavailable here. See the [validation record](docs/validation.md) for the exact checks and limitations; do not interpret the capability inventory as a benchmark or deployment certification.

No throughput, accuracy, availability, or scale figures are claimed without workload-specific measurements.

## Documentation map

| Start here when you want to… | Read |
| :--- | :--- |
| Build and start a deployment | [Installation](docs/installation.md) |
| Set runtime and provider options | [Configuration](docs/configuration.md) |
| Work on the codebase | [Development](docs/development.md) |
| Review container deployment details | [Docker reference](docker/README.md) |
| Explore task-oriented walkthroughs | [Guides](docs/guides/) |
| Review administration topics | [Administration](docs/administrator/) |
| Find API and technical references | [References](docs/references/) |
| Integrate a Python application | [Python SDK](sdk/python/README.md) |
| Inspect completed validation | [Validation record](docs/validation.md) |
| Browse the documentation | [Documentation index](docs/README.md) |

## License and notices

Distributed under the [Apache License 2.0](LICENSE). Required attribution is maintained in [NOTICE](NOTICE), with changes recorded in [MODIFICATIONS.md](MODIFICATIONS.md). Third-party dependencies, models, and native libraries retain their respective licenses and notices.
