// Package tools registers MCP tools exposed by mcp-crm.
package tools

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/numoru-ia/mcp-templates-es/shared/auth"
	"github.com/numoru-ia/mcp-templates-es/shared/idempotency"
)

type Contact struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Phone     string    `json:"phone,omitempty"`
	Company   string    `json:"company,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

type CreateContactArgs struct {
	Email       string `json:"email"`
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	Phone       string `json:"phone,omitempty"`
	Company     string `json:"company,omitempty"`
	OperationID string `json:"operation_id"`
}

// Register binds all mcp-crm tools onto the provided server.
func Register(s *server.MCPServer, a *auth.Service, idem *idempotency.Store) {
	s.AddTool(mcp.NewTool(
		"crm.create_contact",
		mcp.WithDescription("Crea un contacto en el CRM del workspace del usuario."),
		mcp.WithString("email", mcp.Required()),
		mcp.WithString("first_name", mcp.Required()),
		mcp.WithString("last_name", mcp.Required()),
		mcp.WithString("phone"),
		mcp.WithString("company"),
		mcp.WithString("operation_id", mcp.Required(),
			mcp.Description("UUID idempotente; el mismo id no crea duplicados")),
	), createContactHandler(a, idem))

	s.AddTool(mcp.NewTool(
		"crm.search_contacts",
		mcp.WithDescription("Busca contactos por email, nombre o empresa."),
		mcp.WithString("query", mcp.Required()),
		mcp.WithNumber("limit", mcp.DefaultNumber(20)),
	), searchContactsHandler(a))

	s.AddTool(mcp.NewTool(
		"crm.update_deal_stage",
		mcp.WithDescription("Mueve un deal a otra etapa del pipeline."),
		mcp.WithString("deal_id", mcp.Required()),
		mcp.WithString("stage", mcp.Required(),
			mcp.Description("One of: prospecting, qualified, proposal, won, lost")),
		mcp.WithString("operation_id", mcp.Required()),
	), updateDealStageHandler(a, idem))
}

func createContactHandler(a *auth.Service, idem *idempotency.Store) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		principal, err := auth.FromContext(ctx)
		if err != nil {
			return nil, err
		}

		var args CreateContactArgs
		if err := unmarshalArgs(req, &args); err != nil {
			return nil, err
		}

		contact, err := idempotency.Run(ctx, idem, principal.TenantID, args.OperationID,
			"crm.create_contact", func() (*Contact, error) {
				return callUpstream(ctx, principal, &args)
			})
		if err != nil {
			return nil, err
		}
		b, _ := json.Marshal(contact)
		return mcp.NewToolResultText(string(b)), nil
	}
}

func searchContactsHandler(a *auth.Service) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		principal, err := auth.FromContext(ctx)
		if err != nil {
			return nil, err
		}
		query, _ := req.Params.Arguments["query"].(string)
		_ = principal
		// Upstream call stub
		result := []Contact{}
		b, _ := json.Marshal(result)
		return mcp.NewToolResultText(fmt.Sprintf("%s (query=%q)", string(b), query)), nil
	}
}

func updateDealStageHandler(a *auth.Service, idem *idempotency.Store) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		principal, err := auth.FromContext(ctx)
		if err != nil {
			return nil, err
		}
		dealID, _ := req.Params.Arguments["deal_id"].(string)
		stage, _ := req.Params.Arguments["stage"].(string)
		opID, _ := req.Params.Arguments["operation_id"].(string)
		if !validStage(stage) {
			return nil, errors.New("stage inválido")
		}
		out, err := idempotency.Run(ctx, idem, principal.TenantID, opID,
			"crm.update_deal_stage", func() (map[string]string, error) {
				// upstream stub
				return map[string]string{"deal_id": dealID, "stage": stage}, nil
			})
		if err != nil {
			return nil, err
		}
		b, _ := json.Marshal(out)
		return mcp.NewToolResultText(string(b)), nil
	}
}

func callUpstream(ctx context.Context, p *auth.Principal, args *CreateContactArgs) (*Contact, error) {
	// Driver-agnostic: detect upstream via env and dispatch.
	// Real implementations live in internal/driver/{hubspot,pipedrive}.
	_ = ctx
	return &Contact{
		Email:     args.Email,
		FirstName: args.FirstName,
		LastName:  args.LastName,
		Phone:     args.Phone,
		Company:   args.Company,
		CreatedAt: time.Now(),
	}, nil
}

func validStage(s string) bool {
	switch s {
	case "prospecting", "qualified", "proposal", "won", "lost":
		return true
	}
	return false
}

func unmarshalArgs(req mcp.CallToolRequest, v any) error {
	b, err := json.Marshal(req.Params.Arguments)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

// Driver interface placeholder, consumed by hubspot and pipedrive implementations.
type Driver interface {
	CreateContact(ctx context.Context, tenantID string, args *CreateContactArgs) (*Contact, error)
	SearchContacts(ctx context.Context, tenantID, query string, limit int) ([]Contact, error)
	UpdateDealStage(ctx context.Context, tenantID, dealID, stage string) error
}

var _ http.Handler = (http.HandlerFunc)(nil) // keep http import reachable
