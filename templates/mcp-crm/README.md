# mcp-crm

MCP server that exposes a tenant-isolated CRM (HubSpot or Pipedrive) to LLM clients.

## Tools

- `crm.create_contact` — create a contact (idempotent via `operation_id`)
- `crm.search_contacts` — search by email/name/company
- `crm.update_deal_stage` — move a deal across pipeline stages

## Resources

- `crm://contacts/{id}`
- `crm://deals/{id}`
- `crm://companies/{id}`

## Run

```bash
# stdio (Claude Desktop)
./bin/mcp-crm --transport=stdio

# HTTP (Cloudflare Workers, web clients)
./bin/mcp-crm --transport=http --port=8080
```

## Env

```
DATABASE_URL=postgres://...
OAUTH_CLIENT_ID=...
OAUTH_CLIENT_SECRET=...
UPSTREAM=hubspot   # or pipedrive
```

See the top-level [README](../../README.md) for shared patterns (OAuth, idempotency, RLS).
