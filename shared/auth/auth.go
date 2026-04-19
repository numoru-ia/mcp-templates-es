// Package auth provides shared OAuth 2.1 + opaque-token validation used by all MCP templates.
package auth

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/oauth2"
)

// Principal represents the authenticated caller after token resolution.
type Principal struct {
	UserID    string
	TenantID  string
	Email     string
	Scopes    []string
	Token     *oauth2.Token
}

type ctxKey struct{}

// WithPrincipal stores the principal in the context.
func WithPrincipal(ctx context.Context, p *Principal) context.Context {
	return context.WithValue(ctx, ctxKey{}, p)
}

// FromContext retrieves the principal. Returns error when absent.
func FromContext(ctx context.Context) (*Principal, error) {
	p, ok := ctx.Value(ctxKey{}).(*Principal)
	if !ok || p == nil {
		return nil, errors.New("no principal in context")
	}
	return p, nil
}

// Service validates opaque tokens against Postgres and refreshes OAuth tokens transparently.
type Service struct {
	pool        *pgxpool.Pool
	oauthConfig *oauth2.Config
}

func New(pool *pgxpool.Pool, cfg *oauth2.Config) *Service {
	return &Service{pool: pool, oauthConfig: cfg}
}

// Validate looks up the opaque token, refreshes the underlying OAuth token if
// within 5 minutes of expiry, and returns the resolved principal.
func (s *Service) Validate(ctx context.Context, opaque string) (*Principal, error) {
	row := s.pool.QueryRow(ctx, `
		SELECT user_id::text, tenant_id::text, email,
		       oauth_access_token, oauth_refresh_token, oauth_expires_at, scopes
		FROM mcp_principals
		WHERE opaque_token_hash = digest($1, 'sha256')
		  AND revoked_at IS NULL
	`, opaque)

	var (
		p            Principal
		accessToken  string
		refreshToken string
		expiresAt    time.Time
	)
	if err := row.Scan(&p.UserID, &p.TenantID, &p.Email,
		&accessToken, &refreshToken, &expiresAt, &p.Scopes); err != nil {
		return nil, err
	}

	p.Token = &oauth2.Token{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		Expiry:       expiresAt,
	}

	if time.Until(p.Token.Expiry) < 5*time.Minute {
		fresh, err := s.oauthConfig.TokenSource(ctx, p.Token).Token()
		if err != nil {
			return nil, err
		}
		if err := s.persist(ctx, p.UserID, fresh); err != nil {
			return nil, err
		}
		p.Token = fresh
	}
	return &p, nil
}

func (s *Service) persist(ctx context.Context, userID string, tok *oauth2.Token) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE mcp_principals
		SET oauth_access_token = $2,
		    oauth_refresh_token = COALESCE(NULLIF($3,''), oauth_refresh_token),
		    oauth_expires_at = $4
		WHERE user_id = $1
	`, userID, tok.AccessToken, tok.RefreshToken, tok.Expiry)
	return err
}
