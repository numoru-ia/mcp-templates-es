# mcp-templates-es

[![License: Apache 2.0](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](LICENSE)
[![MCP](https://img.shields.io/badge/MCP-10%20servers-8A2BE2.svg)](https://modelcontextprotocol.io)
[![Go Version](https://img.shields.io/badge/go-1.22%2B-00ADD8.svg)](https://go.dev)
[![TypeScript](https://img.shields.io/badge/TypeScript-5.x-3178C6.svg?logo=typescript&logoColor=white)](https://www.typescriptlang.org)

> **Ten production-ready [Model Context Protocol](https://modelcontextprotocol.io) servers for Spanish-speaking enterprise use cases.** Multi-tenant, OAuth 2.1 with opaque tokens, idempotent writes, Postgres-backed — six in Go, four in TypeScript (deployable to Cloudflare Workers). Shared `auth` + `idempotency` Go packages power every Go template.

Companion article: [MCP templates: el estándar que faltaba para chatbots empresariales](https://numoru.com/en/contributions/mcp-templates-chatbots-enterprise).

---

## Why these templates exist

The MCP spec resolves transport and message shape. It intentionally leaves three decisions to each implementation:

1. **Authentication & multi-tenant isolation** — how does the server know the caller can read *their* contacts but not the neighbor tenant's?
2. **Idempotency** — what happens when the LLM retries `create_contact` after a timeout?
3. **Typed contracts with predictable errors** — if your tool sometimes returns `null` and sometimes `{error: …}`, the agent breaks on retry logic.

Every template in this repo resolves all three the same way, via the `shared/` packages:

- `shared/auth` — opaque-token resolution against `mcp_principals`, transparent OAuth refresh 5 min before expiry.
- `shared/idempotency` — `(tenant_id, operation_id)` primary-keyed table; `idempotency.Run[T]` generic wrapper.
- `shared/migrations` — canonical Postgres schema.

---

## The 10 servers

| # | Template | Runtime | Upstream / backend | Status | Representative tools |
|---|---|---|---|---|---|
| 1 | [`mcp-crm`](./templates/mcp-crm) | Go | HubSpot / Pipedrive (driver-agnostic) | ✅ **Wired** — 3 tools implemented | `crm.create_contact`, `crm.search_contacts`, `crm.update_deal_stage` |
| 2 | [`mcp-whatsapp`](./templates/mcp-whatsapp) | Go | Meta WhatsApp Business Cloud | 🚧 Scaffold | `wa.send_template`, `wa.send_text`, `wa.mark_read` *(planned)* |
| 3 | [`mcp-cfdi`](./templates/mcp-cfdi) | Go | Facturama / Finkok / SW Sapien (MX) | 🚧 Scaffold | `cfdi.stamp`, `cfdi.cancel`, `cfdi.pdf` *(planned)* |
| 4 | [`mcp-calendar`](./templates/mcp-calendar) | TypeScript | Google Calendar / Microsoft Graph | 🚧 Scaffold | `calendar.create_event`, `calendar.find_slot` *(planned)* |
| 5 | [`mcp-postgres-rls`](./templates/mcp-postgres-rls) | Go | Postgres 15+ with RLS | 🚧 Scaffold | `pg.query` (SELECT-only with RLS) *(planned)* |
| 6 | [`mcp-qdrant-rag`](./templates/mcp-qdrant-rag) | Go | Qdrant + BGE-reranker | 🚧 Scaffold | `rag.search` over `kb_{tenant_id}` *(planned)* |
| 7 | [`mcp-tickets`](./templates/mcp-tickets) | TypeScript | Zendesk / Freshdesk | 🚧 Scaffold | `tickets.create`, `tickets.update_status` *(planned)* |
| 8 | [`mcp-inventory`](./templates/mcp-inventory) | Go | Shopify / WooCommerce / Odoo | 🚧 Scaffold | `inv.adjust_stock`, `inv.lookup_sku` *(planned)* |
| 9 | [`mcp-payments`](./templates/mcp-payments) | TypeScript | Stripe / Mercado Pago | 🚧 Scaffold | `pay.create_checkout`, `pay.refund` *(planned)* |
| 10 | [`mcp-drive`](./templates/mcp-drive) | TypeScript | Google Drive / Box | 🚧 Scaffold | `drive.search`, `drive.read_file` *(planned)* |

**Honest status:** `mcp-crm` is the reference — fully wired end-to-end (three tools, OAuth, idempotency, Postgres). The other nine are production-shaped scaffolds with `wrangler.toml` / `Dockerfile` / `package.json` in place; their tool handlers are stubs awaiting upstream drivers. This repo is the *pattern*; each scaffolded template is a placeholder to fill in.

---

## Shared patterns (reused across every template)

### Postgres schema (`shared/migrations/0001_init.sql`)

- `mcp_principals` — opaque tokens stored as `digest(opaque, 'sha256')`; OAuth tokens + expiry; `revoked_at` for cheap revocation.
- `mcp_operations` — primary key `(tenant_id, operation_id)` — the idempotency table every mutating tool writes through.

### Opaque tokens (never raw JWTs with claims)

Clients send an opaque string; `shared/auth.Service.Validate(ctx, opaque)` resolves it against Postgres and refreshes the underlying OAuth token if less than **5 minutes** from expiry. The resolved `*Principal` (`UserID`, `TenantID`, `Email`, `Scopes`, `Token`) is attached to the context via `auth.WithPrincipal` and read back in every handler with `auth.FromContext(ctx)`.

### Generic idempotency wrapper

```go
result, err := idempotency.Run(ctx, idem, principal.TenantID, args.OperationID,
    "crm.create_contact", func() (*Contact, error) {
        return callUpstream(ctx, principal, &args)
    })
```

Same `operation_id` = same cached result, no double side-effect. The type parameter is inferred; no manual `json.Unmarshal` at the call site.

### Project layout

```
templates/mcp-<name>/
├── cmd/server/main.go          # or src/index.ts for TS templates
├── internal/
│   ├── tools/                  # mcp.NewTool + handler registrations
│   ├── driver/                 # upstream adapters (hubspot, pipedrive, ...)
│   └── storage/                # template-specific persistence
├── migrations/
├── Dockerfile                  # Go templates
├── wrangler.toml               # TS templates (Cloudflare Workers)
└── README.md
```

---

## Architecture

```mermaid
flowchart LR
    subgraph Clients
        CD[Claude Desktop]
        CC[Claude Code]
        Cursor[Cursor / Continue / Windsurf / VS Code MCP]
    end
    Clients -->|stdio or streamable HTTP| Reg[mark3labs/mcp-go<br/>server.MCPServer]
    subgraph Runtime["Each template (mcp-crm shown)"]
        Reg --> Auth[shared/auth.Service.Validate]
        Reg --> Tools[internal/tools.Register]
        Tools --> Idem[shared/idempotency.Run]
        Idem --> Upstream[Driver<br/>HubSpot / Pipedrive / ...]
    end
    Auth --- PG[(Postgres 16<br/>mcp_principals)]
    Idem --- PG2[(Postgres 16<br/>mcp_operations)]

    style PG fill:#dbeafe,stroke:#2563eb
    style PG2 fill:#dbeafe,stroke:#2563eb
    style Upstream fill:#fef3c7,stroke:#d97706
```

### MCP server lifecycle — state diagram

```mermaid
stateDiagram-v2
    [*] --> Starting: main() loads env + pgxpool
    Starting --> Ready: server.NewMCPServer → tools.Register → ServeStdio / StreamableHTTPServer.Start
    Ready --> Handling: tools/call arrives
    Handling --> Authorized: shared/auth.Service.Validate(opaque)
    Authorized --> Idempotent: idempotency.Run checks mcp_operations
    Idempotent --> Executing: cache miss → handler fn
    Idempotent --> Replay: cache hit → return cached result_json
    Executing --> Persisted: Save(tenant_id, operation_id, tool, result_json)
    Persisted --> Ready
    Replay --> Ready
    Ready --> Shutdown: SIGTERM
    Shutdown --> [*]
```

### A client → `crm.create_contact` call — sequence

```mermaid
sequenceDiagram
    autonumber
    participant CD as Claude Desktop / Cursor
    participant S as server.MCPServer
    participant A as shared/auth
    participant P as Postgres
    participant T as mcp-crm/internal/tools
    participant I as shared/idempotency
    participant U as Upstream (HubSpot / Pipedrive)

    CD->>S: tools/call crm.create_contact {email, first_name, ..., operation_id}
    S->>A: Validate(opaque_token)
    A->>P: SELECT ... WHERE opaque_token_hash = digest($1,'sha256') AND revoked_at IS NULL
    P-->>A: row (may refresh OAuth if expiry < 5m)
    A-->>S: *Principal
    S->>T: createContactHandler(ctx, req)
    T->>I: Run(ctx, tenantID, operation_id, "crm.create_contact", upstream)
    I->>P: SELECT result_json FROM mcp_operations WHERE (tenant_id, operation_id)
    alt cached
        P-->>I: cached result_json
        I-->>T: *Contact
    else fresh
        I->>U: callUpstream(principal, args)
        U-->>I: *Contact
        I->>P: INSERT INTO mcp_operations ... ON CONFLICT DO NOTHING
    end
    T-->>S: NewToolResultText(json)
    S-->>CD: CallToolResult
```

---

## Quick start

### Build one template (Go)

```bash
cd templates/mcp-crm
go build -o bin/mcp-crm ./cmd/server
./bin/mcp-crm --transport=stdio                  # for Claude Desktop / Cursor / Claude Code
./bin/mcp-crm --transport=http --port=8080       # for streamable-HTTP clients
```

### Build one template (TypeScript)

```bash
cd templates/mcp-calendar
npm install && npm run build
# Deploy to Cloudflare Workers:
npx wrangler deploy
```

### Wire into Claude Desktop

```json
{
  "mcpServers": {
    "numoru-crm": {
      "command": "/path/to/bin/mcp-crm",
      "args": ["--transport=stdio"],
      "env": {
        "DATABASE_URL": "postgres://...",
        "OAUTH_CLIENT_ID": "...",
        "OAUTH_CLIENT_SECRET": "..."
      }
    }
  }
}
```

---

## `mcp-crm` — the reference template in detail

Tools registered in `templates/mcp-crm/internal/tools/tools.go`:

| Tool | Required args | Optional args | Effect |
|---|---|---|---|
| `crm.create_contact` | `email`, `first_name`, `last_name`, `operation_id` | `phone`, `company` | Creates a contact in the tenant's CRM workspace (HubSpot / Pipedrive via driver). |
| `crm.search_contacts` | `query` | `limit` (default `20`) | Search by email, name, or company. Read-only — no `operation_id`. |
| `crm.update_deal_stage` | `deal_id`, `stage` ∈ {`prospecting`, `qualified`, `proposal`, `won`, `lost`}, `operation_id` | — | Move a deal through the pipeline. |

OAuth scopes requested by `mcp-crm` (see `cmd/server/main.go`):

```
crm.contacts.read
crm.contacts.write
crm.deals.read
crm.deals.write
```

---

## Deployment options

### A — Docker Compose (self-hosted)

```bash
docker compose up -d
```

`docker-compose.yml` ships Postgres 16 + Redis 7 + `mcp-crm` (bound to `:8081`). Extend to the other nine as each is wired.

### B — Cloudflare Workers (serverless MCP)

Four TS templates (`mcp-calendar`, `mcp-tickets`, `mcp-payments`, `mcp-drive`) include `wrangler.toml`:

```bash
cd templates/mcp-drive && npx wrangler deploy
```

### C — On the Numoru [`ai-stack-do`](https://github.com/numoru-ia/ai-stack-do) droplet

Mount each template behind the existing nginx under `/mcp/<name>`. Shares one Postgres instance across all servers (each template uses its own schema/tables where needed).

---

## Shared configuration

| Env var | Required by | Purpose |
|---|---|---|
| `DATABASE_URL` | all Go templates | Postgres connection string (pgxpool) |
| `OAUTH_CLIENT_ID` / `OAUTH_CLIENT_SECRET` | `shared/auth` consumers | OAuth 2.1 provider credentials |
| `MCP_OPAQUE_TOKEN` | clients | The value the client sends; resolved server-side against `mcp_principals` |

Each template extends this with its own variables (e.g. `HUBSPOT_DOMAIN`, `PIPEDRIVE_API_TOKEN`, `ZENDESK_SUBDOMAIN`); see per-template README files.

---

## Testing

- **MCP Inspector** — `npx @modelcontextprotocol/inspector ./bin/mcp-crm` drives any server without a real LLM.
- **E2E** (planned per template) — spin up in-memory server + dockerized Postgres, run a real MCP client against it.
- **Security scanners** — Semgrep + Bearer + Trivy via sister repo [`secure-ai-codegen-template`](https://github.com/numoru-ia/secure-ai-codegen-template).

## Compatibility

Tested against:

- Claude Desktop, Claude Code CLI, Cursor
- Continue.dev, Windsurf
- VS Code MCP extension
- OpenAI Agents SDK (via MCP shim)

## Contributing

Adding an 11th server:

1. Copy a sibling scaffold (`mcp-crm` for Go, `mcp-calendar` for TS) under `templates/mcp-<name>/`.
2. Register tools via `mcp.NewTool` + handlers; wrap mutating tools with `idempotency.Run`.
3. Resolve the caller via `auth.FromContext(ctx)`; never read tenant IDs from tool args.
4. Add per-template README in the same shape as this one (tools table, env vars, OAuth scopes).
5. Wire it into `docker-compose.yml` if Go, or `wrangler.toml` if TS.

## License

Apache 2.0 — see [LICENSE](LICENSE).
