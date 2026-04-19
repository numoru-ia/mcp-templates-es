# mcp-postgres-rls

MCP server template. See top-level [README](../../README.md) for shared patterns.

## Status
Scaffolded. Tools, resources and upstream drivers to be implemented following the mcp-crm pattern.

## Quickstart

```bash
cd templates/mcp-postgres-rls
go build -o bin/mcp-postgres-rls ./cmd/server
./bin/mcp-postgres-rls --transport=stdio
```
