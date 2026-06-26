package garage

import (
	"context"
	"net/url"
)

// CreateKey creates a new access key.
func (c *Client) CreateKey(ctx context.Context, req UpdateKeyRequest) (*KeyInfo, error) {
	var out KeyInfo
	if err := c.do(ctx, httpMethodPost, "/v2/CreateKey", nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetKeyInfo returns information about an access key.
func (c *Client) GetKeyInfo(ctx context.Context, id string) (*KeyInfo, error) {
	q := url.Values{"id": {id}}
	var out KeyInfo
	if err := c.do(ctx, httpMethodGet, "/v2/GetKeyInfo", q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateKey updates an access key.
func (c *Client) UpdateKey(ctx context.Context, id string, req UpdateKeyRequest) (*KeyInfo, error) {
	q := url.Values{"id": {id}}
	var out KeyInfo
	if err := c.do(ctx, httpMethodPost, "/v2/UpdateKey", q, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteKey deletes an access key.
func (c *Client) DeleteKey(ctx context.Context, id string) error {
	q := url.Values{"id": {id}}
	return c.do(ctx, httpMethodPost, "/v2/DeleteKey", q, nil, nil)
}

// ListKeys returns all access keys.
func (c *Client) ListKeys(ctx context.Context) ([]KeySummary, error) {
	var out []KeySummary
	if err := c.do(ctx, httpMethodGet, "/v2/ListKeys", nil, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}
