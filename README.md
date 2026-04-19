> Read the full article on Numoru: https://numoru.com/en/contributions/mcp-templates-chatbots-enterprise

# mcp-templates-es

**Ten production-ready Model Context Protocol (MCP) servers** for Spanish-speaking enterprise use cases.
Multi-tenant, OAuth 2.1, idempotent, tested, containerized, optionally deployable to Cloudflare Workers.

Companion to: [MCP templates: el estándar que faltaba para chatbots empresariales](https://numoru.com/contribuciones/mcp-templates-chatbots-enterprise).

## The 10 templates

| # | Template | Language | Upstream | Status |
|---|---|---|---|---|
| 1 | [`mcp-crm`](./templates/mcp-crm) | Go | HubSpot, Pipedrive | ✅ scaffold |
| 2 | [`mcp-whatsapp`](./templates/mcp-whatsapp) | Go | Meta WhatsApp Business Cloud | ✅ scaffold |
| 3 | [`mcp-cfdi`](./templates/mcp-cfdi) | Go | Facturama, Finkok, SW Sapien (MX) | ✅ scaffold |
| 4 | [`mcp-calendar`](./templates/mcp-calendar) | TS | Google Calendar, Microsoft Graph | ✅ scaffold |
| 5 | [`mcp-postgres-rls`](./templates/mcp-postgres-rls) | Go | Postgres 15+ with RLS | ✅ scaffold |
| 6 | [`mcp-qdrant-rag`](./templates/mcp-qdrant-rag) | Go | Qdrant + BGE-reranker | ✅ scaffold |
| 7 | [`mcp-tickets`](./templates/mcp-tickets) | TS | Zendesk, Freshdesk | ✅ scaffold |
| 8 | [`mcp-inventory`](./templates/mcp-inventory) | Go | Shopify, WooCommerce, Odoo | ✅ scaffold |
| 9 | [`mcp-payments`](./templates/mcp-payments) | TS | Stripe, Mercado Pago | ✅ scaffold |
| 10 | [`mcp-drive`](./templates/mcp-drive) | TS | Google Drive, Box | ✅ scaffold |

## Why these templates exist

MCP's spec resolves transport and message shape. It leaves three critical decisions to each implementer:

1. **Authentication & multi-tenant isolation** — how does the server know user X can read their company's contacts but not another's?
2. **Idempotency** — what happens when the LLM retries `create_invoice` after a timeout?
3. **Typed contracts with predictable errors** — if your tool sometimes returns `null` and sometimes `{error}`, the agent breaks.

Every template in this repo resolves all three the same way.

## Shared patterns

### Project layout

```
templates/mcp-<name>/
├── cmd/server/main.go          # or src/index.ts for TS
├── internal/
│   ├── auth/                   # OAuth 2.1 + tenant resolution
│   ├── tools/                  # tools exposed
│   ├── resources/              # resources exposed
│   ├── prompts/                # reusable prompts
│   └── storage/                # persistence (tokens, idempotency)
├── migrations/
├── tests/e2e/
├── Dockerfile
├── wrangler.toml              # optional: Cloudflare Workers
└── README.md
```

### Opaque tokens (never JWT with claims)

Clients send an opaque token; the server resolves it against Postgres.
Refresh is automatic with 5-min margin.

### Idempotency table

Every mutating tool accepts `operation_id`. Results are cached in a shared table:

```sql
CREATE TABLE mcp_operations (
    tenant_id     uuid NOT NULL,
    operation_id  text NOT NULL,
    tool          text NOT NULL,
    result_json   jsonb NOT NULL,
    created_at    timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, operation_id)
);
```

### Row-level security (where relevant)

Postgres policies keyed on `app.current_tenant` guarantee that even LLM-injected SQL cannot cross tenants.

## Quick start

Each template builds as an independent binary/container:

```bash
cd templates/mcp-crm
make build
./bin/mcp-crm --stdio            # for Claude Desktop, Cursor, Claude Code
./bin/mcp-crm --http --port=8080 # for HTTP / streamable-http clients
```

Claude Desktop config:

```json
{
  "mcpServers": {
    "numoru-crm": {
      "command": "/path/to/bin/mcp-crm",
      "args": ["--stdio"],
      "env": {
        "MCP_OPAQUE_TOKEN": "...",
        "DATABASE_URL": "postgres://..."
      }
    }
  }
}
```

## Deployment options

### A — Docker Compose (self-hosted)

```bash
docker compose up -d
```

A Postgres + Redis + all 10 servers behind Caddy. Suitable for a single-tenant SaaS.

### B — Cloudflare Workers (serverless MCP)

TS templates include `wrangler.toml`. Deploy with:

```bash
cd templates/mcp-calendar && npx wrangler deploy
```

### C — On the Numoru [ai-stack-do](https://github.com/numoru-ia/ai-stack-do) droplet

Mount each template behind Nginx under `/mcp/<name>`.

## Testing

Each template has e2e tests that spin up an in-memory server + Postgres and run a real MCP client against it:

```bash
make test
```

CI runs Semgrep + Bearer + Trivy + e2e on every PR.

## Compatibility

Tested with:

- Claude Desktop, Claude Code CLI, Cursor
- Continue.dev, Windsurf
- OpenAI Agents SDK (via MCP shim)
- VS Code MCP extension

## License

Apache 2.0
