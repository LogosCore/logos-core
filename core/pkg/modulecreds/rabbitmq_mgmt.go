package modulecreds

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// ErrBrokerUnavailable wraps transport/HTTP failures talking to the RabbitMQ
// Management HTTP API.
var ErrBrokerUnavailable = errors.New("rabbitmq management API unavailable")

// BrokerAdmin is the narrow RabbitMQ Management HTTP API surface needed to
// provision, update, disable, and revoke per-module broker accounts.
type BrokerAdmin interface {
	PutUser(ctx context.Context, username, passwordHash string) error
	DeleteUser(ctx context.Context, username string) error
	SetPermissions(ctx context.Context, vhost, username string, perms BrokerPermissions) error
	ClearPermissions(ctx context.Context, vhost, username string) error
	CloseUserConnections(ctx context.Context, username, reason string) error
}

// ManagementClient talks to RabbitMQ's Management HTTP API (/api/...).
type ManagementClient struct {
	baseURL  string
	username string
	password string
	http     *http.Client
}

// NewManagementClient builds a client targeting baseURL (e.g. http://rabbitmq:15672).
func NewManagementClient(baseURL, username, password string) *ManagementClient {
	return &ManagementClient{
		baseURL:  strings.TrimRight(baseURL, "/"),
		username: username,
		password: password,
		http:     &http.Client{Timeout: 10 * time.Second},
	}
}

func (c *ManagementClient) PutUser(ctx context.Context, username, passwordHash string) error {
	payload := struct {
		PasswordHash     string `json:"password_hash"`
		HashingAlgorithm string `json:"hashing_algorithm"`
		Tags             string `json:"tags"`
	}{
		PasswordHash:     passwordHash,
		HashingAlgorithm: rabbitHashAlgorithm,
		Tags:             "",
	}
	path := "/api/users/" + url.PathEscape(username)
	return c.doJSON(ctx, http.MethodPut, path, payload, nil, false)
}

func (c *ManagementClient) DeleteUser(ctx context.Context, username string) error {
	path := "/api/users/" + url.PathEscape(username)
	return c.doJSON(ctx, http.MethodDelete, path, nil, nil, true)
}

func (c *ManagementClient) SetPermissions(ctx context.Context, vhost, username string, perms BrokerPermissions) error {
	path := "/api/permissions/" + url.PathEscape(vhost) + "/" + url.PathEscape(username)
	return c.doJSON(ctx, http.MethodPut, path, perms, nil, false)
}

func (c *ManagementClient) ClearPermissions(ctx context.Context, vhost, username string) error {
	path := "/api/permissions/" + url.PathEscape(vhost) + "/" + url.PathEscape(username)
	return c.doJSON(ctx, http.MethodDelete, path, nil, nil, true)
}

type rmqConnection struct {
	Name string `json:"name"`
	User string `json:"user"`
}

func (c *ManagementClient) CloseUserConnections(ctx context.Context, username, reason string) error {
	var conns []rmqConnection
	// Prefer the per-user endpoint (RabbitMQ 3.8+ / 4.x); fall back to listing
	// all connections if a broker version does not expose it.
	err := c.doJSON(ctx, http.MethodGet, "/api/users/"+url.PathEscape(username)+"/connections", nil, &conns, false)
	if err != nil {
		var statusErr *httpStatusError
		if !errors.As(err, &statusErr) || statusErr.status != http.StatusNotFound {
			return err
		}
		var all []rmqConnection
		if err := c.doJSON(ctx, http.MethodGet, "/api/connections", nil, &all, false); err != nil {
			return err
		}
		for _, conn := range all {
			if conn.User == username {
				conns = append(conns, conn)
			}
		}
	}

	var firstErr error
	for _, conn := range conns {
		if conn.Name == "" {
			continue
		}
		if err := c.closeConnection(ctx, conn.Name, reason); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

func (c *ManagementClient) closeConnection(ctx context.Context, name, reason string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, c.baseURL+"/api/connections/"+url.PathEscape(name), nil)
	if err != nil {
		return err
	}
	req.SetBasicAuth(c.username, c.password)
	if reason != "" {
		req.Header.Set("X-Reason", reason)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrBrokerUnavailable, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode == http.StatusNotFound || (resp.StatusCode >= 200 && resp.StatusCode < 300) {
		return nil
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
	return &httpStatusError{method: http.MethodDelete, path: "/api/connections", status: resp.StatusCode, body: strings.TrimSpace(string(body))}
}

type httpStatusError struct {
	method string
	path   string
	status int
	body   string
}

func (e *httpStatusError) Error() string {
	if e.body != "" {
		return fmt.Sprintf("rabbitmq management %s %s: HTTP %d: %s", e.method, e.path, e.status, e.body)
	}
	return fmt.Sprintf("rabbitmq management %s %s: HTTP %d", e.method, e.path, e.status)
}

func (c *ManagementClient) doJSON(ctx context.Context, method, path string, in any, out any, ignoreNotFound bool) error {
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return fmt.Errorf("marshal request: %w", err)
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, body)
	if err != nil {
		return err
	}
	req.SetBasicAuth(c.username, c.password)
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrBrokerUnavailable, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if ignoreNotFound && resp.StatusCode == http.StatusNotFound {
		return nil
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return &httpStatusError{method: method, path: path, status: resp.StatusCode, body: strings.TrimSpace(string(raw))}
	}
	if out != nil {
		if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
			return fmt.Errorf("decode response: %w", err)
		}
	}
	return nil
}
