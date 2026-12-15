// Package common provides shared fail-open runtime discovery, HTTP client,
// canonical hook normalization, and a zero-dependency JSON-RPC 2.0 MCP stdio server
// reused across all top-level ADE adapters (Antigravity, Codex, WorkBuddy, DSH).
package common

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/WittyRyuji/AgentAvatarFramework/core/schema"
)

// Client talks to a local aaf-runtime instance over loopback HTTP.
type Client struct {
	BaseURL    string
	Token      string
	HTTPClient *http.Client
}

// DiscoverClient locates the running aaf-runtime via explicit args, environment variables
// (AAF_URL / AAF_TOKEN / AAF_DISCOVERY), or the standard %LOCALAPPDATA%\AAF\runtime.json file.
func DiscoverClient(discoveryPath string, timeout time.Duration) (*Client, schema.RuntimeDiscovery, error) {
	if timeout <= 0 {
		timeout = 400 * time.Millisecond
	}
	if envURL := strings.TrimSpace(os.Getenv("AAF_URL")); envURL != "" {
		base := strings.TrimRight(envURL, "/")
		tok := strings.TrimSpace(os.Getenv("AAF_TOKEN"))
		return &Client{
			BaseURL:    base,
			Token:      tok,
			HTTPClient: &http.Client{Timeout: timeout},
		}, schema.RuntimeDiscovery{Addr: strings.TrimPrefix(strings.TrimPrefix(base, "http://"), "https://"), Token: tok}, nil
	}

	path := strings.TrimSpace(discoveryPath)
	if path == "" {
		path = strings.TrimSpace(os.Getenv("AAF_DISCOVERY"))
	}
	if path == "" {
		path = schema.DefaultDiscoveryPath()
	}
	disc, err := schema.ReadDiscovery(path)
	if err != nil {
		return nil, schema.RuntimeDiscovery{}, fmt.Errorf("read runtime discovery %s: %w", path, err)
	}
	addr := strings.TrimSpace(disc.Addr)
	if addr == "" {
		return nil, disc, errors.New("empty addr in runtime.json")
	}
	base := addr
	if !strings.HasPrefix(base, "http://") && !strings.HasPrefix(base, "https://") {
		base = "http://" + base
	}
	return &Client{
		BaseURL:    strings.TrimRight(base, "/"),
		Token:      strings.TrimSpace(disc.Token),
		HTTPClient: &http.Client{Timeout: timeout},
	}, disc, nil
}

// Emit posts a canonical schema.Event to /v1/events.
func (c *Client) Emit(ctx context.Context, ev schema.Event) (schema.FlowEvent, error) {
	var out schema.FlowEvent
	err := c.doJSON(ctx, http.MethodPost, "/v1/events", ev, &out)
	return out, err
}

// EmitFailOpen sends ev to the discovered local aaf-runtime, silently returning nil when
// aaf-runtime is offline or unreachable so host IDE/CLI hooks never stall or fail.
func EmitFailOpen(discoveryPath string, ev schema.Event) error {
	cli, _, err := DiscoverClient(discoveryPath, 350*time.Millisecond)
	if err != nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 350*time.Millisecond)
	defer cancel()
	_, _ = cli.Emit(ctx, ev)
	return nil
}

// MarkRead marks one sessionKey (or all sessions if empty) as read.
func (c *Client) MarkRead(ctx context.Context, sessionKey string) (schema.FlowEvent, error) {
	var out schema.FlowEvent
	body := map[string]string{}
	if strings.TrimSpace(sessionKey) != "" {
		body["sessionKey"] = strings.TrimSpace(sessionKey)
	}
	err := c.doJSON(ctx, http.MethodPost, "/v1/sessions/read", body, &out)
	return out, err
}

// Health fetches GET /v1/health.
func (c *Client) Health(ctx context.Context) (map[string]any, error) {
	var out map[string]any
	err := c.doJSON(ctx, http.MethodGet, "/v1/health", nil, &out)
	return out, err
}

// Sessions fetches GET /v1/sessions.
func (c *Client) Sessions(ctx context.Context) (schema.FlowEvent, error) {
	var out schema.FlowEvent
	err := c.doJSON(ctx, http.MethodGet, "/v1/sessions", nil, &out)
	return out, err
}

// ListPacks fetches GET /v1/packs.
func (c *Client) ListPacks(ctx context.Context) (map[string]any, error) {
	var out map[string]any
	err := c.doJSON(ctx, http.MethodGet, "/v1/packs", nil, &out)
	return out, err
}

// ActivatePack posts POST /v1/packs/activate.
func (c *Client) ActivatePack(ctx context.Context, packID string) (map[string]any, error) {
	var out map[string]any
	err := c.doJSON(ctx, http.MethodPost, "/v1/packs/activate", map[string]string{"id": packID}, &out)
	return out, err
}

// GetConfig fetches GET /v1/config.
func (c *Client) GetConfig(ctx context.Context) (map[string]any, error) {
	var out map[string]any
	err := c.doJSON(ctx, http.MethodGet, "/v1/config", nil, &out)
	return out, err
}

// UpdateConfig posts partial runtime preference updates to POST /v1/config.
func (c *Client) UpdateConfig(ctx context.Context, patch map[string]any) (map[string]any, error) {
	var out map[string]any
	err := c.doJSON(ctx, http.MethodPost, "/v1/config", patch, &out)
	return out, err
}

// TriggerBehavior posts POST /v1/behavior to switch desktop idle posture immediately.
func (c *Client) TriggerBehavior(ctx context.Context, behavior string) (map[string]any, error) {
	var out map[string]any
	err := c.doJSON(ctx, http.MethodPost, "/v1/behavior", map[string]string{"behavior": behavior}, &out)
	return out, err
}

func (c *Client) doJSON(ctx context.Context, method, path string, in any, out any) error {
	var bodyReader io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return err
		}
		bodyReader = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+path, bodyReader)
	if err != nil {
		return err
	}
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	hc := c.HTTPClient
	if hc == nil {
		hc = &http.Client{Timeout: 800 * time.Millisecond}
	}
	resp, err := hc.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode >= 400 {
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	if out != nil && len(raw) > 0 {
		return json.Unmarshal(raw, out)
	}
	return nil
}
