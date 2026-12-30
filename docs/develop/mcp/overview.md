<!-- Modified for BrewRag on 2026-12-30; see MODIFICATIONS.md. -->
---
sidebar_position: 1
title: MCP Overview
sidebar_label: Overview
slug: /mcp_overview
sidebar_custom_props:
  categoryIcon: LucideBookOpen
---

# MCP Overview

Model Context Protocol (MCP) lets AI applications discover and call tools exposed by an MCP server. BrewRag supports both sides of this integration:

| Goal | BrewRag's role | Start here |
| --- | --- | --- |
| Call BrewRag retrieval, dataset, and chat-listing tools from another application | MCP server | [Use BrewRag as an MCP Server](./use_brewrag_as_mcp_server.md) |
| Use tools from another system in a BrewRag Agent | MCP client | [Connect an External MCP Server to BrewRag](./connect_an_external_mcp_to_brewrag.md) |

## Use BrewRag as an MCP server

The Go API server exposes BrewRag tools directly at its built-in MCP endpoint.

```text
External MCP client
        ↓ MCP request
Go API server: /api/v1/mcp or optional MCP listener
        ↓
BrewRag services (datasets, chats, retrieval)
```

Use the built-in `POST /api/v1/mcp` route, or enable the optional listener when you need a separate `/mcp` endpoint or legacy SSE. Both are owned by the Go API process and call BrewRag services directly.

See [Use BrewRag as an MCP Server](./use_brewrag_as_mcp_server.md) for endpoints and authentication, [BrewRag MCP Tools](./mcp_tools.md) for the registered tools, and [BrewRag MCP Client Examples](./mcp_client_example.md) for requests.

## Connect an external MCP server to BrewRag

BrewRag can also connect to third-party or self-hosted MCP servers. Their tools become available to BrewRag Agents.

```text
External MCP server → BrewRag Agent → tool invocation
```

See [Connect an External MCP Server to BrewRag](./connect_an_external_mcp_to_brewrag.md) for supported transports, connection requirements, and an example.
