<!-- Modified for BrewRag on 2026-12-30; see MODIFICATIONS.md. -->
---
sidebar_position: 5
title: BrewRag MCP Client Examples
sidebar_label: BrewRag MCP Client Examples
slug: /mcp_client
sidebar_custom_props: {
  categoryIcon: LucideBookMarked
}
---

# BrewRag MCP Client Examples

These clients call the MCP endpoint provided by BrewRag's Go API server. To use tools from an external MCP server inside a BrewRag Agent, see [Connect an External MCP Server to BrewRag](./connect_an_external_mcp_to_brewrag.md).

The examples use the built-in Go API route at `http://127.0.0.1:9380/api/v1/mcp`. Replace the host or port if your API is exposed through a reverse proxy. [Acquire a BrewRag API key](../acquire_brewrag_api_key.md) and send it as `Authorization: Bearer <BREWRAG_API_KEY>`.

Replace `<DATASET_ID>` with an accessible dataset ID. To find one, call `brewrag_list_datasets` and use the `id` of the matching dataset.

## Python client

This example targets version 2 of the MCP Python SDK, which requires Python 3.10 or later:

```bash
python -m pip install 'mcp>=2,<3'
```

The current SDK uses `streamable_http_client`. HTTP headers belong on an `httpx2.AsyncClient` passed to that transport:

```python
import asyncio

import httpx2
from mcp import Client
from mcp.client.streamable_http import streamable_http_client


async def main() -> None:
    async with httpx2.AsyncClient(
        headers={"Authorization": "Bearer <BREWRAG_API_KEY>"},
        timeout=httpx2.Timeout(30.0, read=300.0),
    ) as http_client:
        transport = streamable_http_client(
            "http://127.0.0.1:9380/api/v1/mcp",
            http_client=http_client,
        )
        async with Client(transport) as client:
            tools = await client.list_tools()
            print([tool.name for tool in tools.tools])

            result = await client.call_tool(
                "brewrag_retrieval",
                {"question": "How do I install Neovim?", "dataset_ids": ["<DATASET_ID>"]},
            )
            print(result.content)


asyncio.run(main())
```

Entering the `Client` context negotiates the supported MCP protocol automatically. The Go server currently supports `2025-11-25`, `2025-06-18`, `2025-03-26`, and `2024-11-05`.

## curl smoke checks

The Go Streamable HTTP handler is stateless: each POST uses a temporary MCP session with default initialization parameters. The following commands are therefore **independent smoke checks**. The initialization request demonstrates protocol negotiation; it does not create a reusable session for the later commands.

### Initialize

```bash
curl -sS http://127.0.0.1:9380/api/v1/mcp \
  -H 'Authorization: Bearer <BREWRAG_API_KEY>' \
  -H 'Content-Type: application/json' \
  -H 'Accept: application/json, text/event-stream' \
  -d '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"curl","version":"1"}}}'
```

A successful response contains `result.serverInfo.name` set to `brewrag-mcp-server` and a negotiated `protocolVersion`.

### List tools

```bash
curl -sS http://127.0.0.1:9380/api/v1/mcp \
  -H 'Authorization: Bearer <BREWRAG_API_KEY>' \
  -H 'Content-Type: application/json' \
  -H 'Accept: application/json, text/event-stream' \
  -d '{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}'
```

The response lists `brewrag_retrieval`, `brewrag_list_datasets`, and `brewrag_list_chats`. A normal MCP SDK client performs initialization and sends the initialized notification automatically; raw stateless smoke checks do not need to reuse that state.

### Call a tool

```bash
curl -sS http://127.0.0.1:9380/api/v1/mcp \
  -H 'Authorization: Bearer <BREWRAG_API_KEY>' \
  -H 'Content-Type: application/json' \
  -H 'Accept: application/json, text/event-stream' \
  -d '{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"brewrag_retrieval","arguments":{"question":"How do I install Neovim?","dataset_ids":["<DATASET_ID>"]}}}'
```

The MCP result contains a single text content item whose text is the JSON retrieval result. See [BrewRag MCP Tools](./mcp_tools.md) for the complete schemas.

## Legacy SSE clients

The built-in `/api/v1/mcp` route does not provide SSE. When SSE is enabled on the optional listener, legacy clients connect to `http://127.0.0.1:9382/sse`; the server provides the corresponding `/messages/` URL. Use an MCP SDK to manage the SSE session and include the same authentication header on both requests.
