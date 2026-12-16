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

// ImportKey imports an existing access key with caller-supplied credentials.
func (c *Client) ImportKey(ctx context.Context, req ImportKeyRequest) (*KeyInfo, error) {
	var out KeyInfo
	if err := c.do(ctx, httpMethodPost, "/v2/ImportKey", nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetKeyInfo returns information about an access key.
func (c *Client) GetKeyInfo(ctx context.Context, id string) (*KeyInfo, error) {
	return c.GetKeyInfoWithOptions(ctx, id, false)
}

// GetKeyInfoWithOptions returns information about an access key, optionally including its secret key.
func (c *Client) GetKeyInfoWithOptions(ctx context.Context, id string, showSecretKey bool) (*KeyInfo, error) {
	q := url.Values{"id": {id}}
	if showSecretKey {
		q.Set("showSecretKey", "true")
	}
	var out KeyInfo
	if err := c.do(ctx, httpMethodGet, "/v2/GetKeyInfo", q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// SearchKeyInfo returns information about an access key matching a search query.
func (c *Client) SearchKeyInfo(ctx context.Context, search string, showSecretKey bool) (*KeyInfo, error) {
	q := url.Values{"search": {search}}
	if showSecretKey {
		q.Set("showSecretKey", "true")
	}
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
	return c.ListKeysWithOptions(ctx, nil)
}

// ListKeysWithOptions returns access keys with optional pagination.
func (c *Client) ListKeysWithOptions(ctx context.Context, opts *ListOptions) ([]KeySummary, error) {
	var out []KeySummary
	if err := c.do(ctx, httpMethodGet, "/v2/ListKeys", opts.queryValues(), nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// ListKeysInfo returns detailed information for access keys with optional pagination.
func (c *Client) ListKeysInfo(ctx context.Context, opts *ListOptions) ([]KeyInfo, error) {
	var out []KeyInfo
	if err := c.do(ctx, httpMethodGet, "/v2/ListKeysInfo", opts.queryValues(), nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}
