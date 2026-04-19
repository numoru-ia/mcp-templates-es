package main

import (
	"context"
	"flag"
	"log/slog"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"golang.org/x/oauth2"

	"github.com/numoru-ia/mcp-templates-es/shared/auth"
	"github.com/numoru-ia/mcp-templates-es/shared/idempotency"
	"github.com/numoru-ia/mcp-templates-es/templates/mcp-crm/internal/tools"
)

func main() {
	transport := flag.String("transport", "stdio", "stdio | http")
	port := flag.String("port", "8080", "http port")
	flag.Parse()

	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))

	pool, err := pgxpool.New(context.Background(), os.Getenv("DATABASE_URL"))
	if err != nil {
		logger.Error("pgxpool", "err", err)
		os.Exit(1)
	}

	oauthCfg := &oauth2.Config{
		ClientID:     os.Getenv("OAUTH_CLIENT_ID"),
		ClientSecret: os.Getenv("OAUTH_CLIENT_SECRET"),
		Scopes:       []string{"crm.contacts.read", "crm.contacts.write", "crm.deals.read", "crm.deals.write"},
	}
	authSvc := auth.New(pool, oauthCfg)
	idem := idempotency.New(pool)

	srv := server.NewMCPServer(
		"numoru-mcp-crm", "0.1.0",
		server.WithToolCapabilities(true),
		server.WithResourceCapabilities(true),
		server.WithLogging(),
	)

	tools.Register(srv, authSvc, idem)

	switch *transport {
	case "http":
		logger.Info("serving mcp over streamable-http", "port", *port)
		if err := server.NewStreamableHTTPServer(srv).Start(":" + *port); err != nil {
			logger.Error("http", "err", err)
			os.Exit(1)
		}
	default:
		logger.Info("serving mcp over stdio")
		if err := server.ServeStdio(srv); err != nil {
			logger.Error("stdio", "err", err)
			os.Exit(1)
		}
	}

	_ = mcp.Tool{}
}
