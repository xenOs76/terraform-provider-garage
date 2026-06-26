package garage

import (
	"context"
	"net/http"
	"net/url"
)

// CreateBucket creates a new bucket.
func (c *Client) CreateBucket(ctx context.Context, req CreateBucketRequest) (*BucketInfo, error) {
	var out BucketInfo
	if err := c.do(ctx, httpMethodPost, "/v2/CreateBucket", nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetBucketInfo returns detailed information about a bucket.
func (c *Client) GetBucketInfo(ctx context.Context, id string) (*BucketInfo, error) {
	q := url.Values{"id": {id}}
	var out BucketInfo
	if err := c.do(ctx, httpMethodGet, "/v2/GetBucketInfo", q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateBucket updates bucket configuration.
func (c *Client) UpdateBucket(ctx context.Context, id string, req UpdateBucketRequest) (*BucketInfo, error) {
	q := url.Values{"id": {id}}
	var out BucketInfo
	if err := c.do(ctx, httpMethodPost, "/v2/UpdateBucket", q, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteBucket deletes a bucket by ID.
func (c *Client) DeleteBucket(ctx context.Context, id string) error {
	q := url.Values{"id": {id}}
	return c.do(ctx, httpMethodPost, "/v2/DeleteBucket", q, nil, nil)
}

// ListBuckets returns all buckets in the cluster.
func (c *Client) ListBuckets(ctx context.Context) ([]BucketSummary, error) {
	var out []BucketSummary
	if err := c.do(ctx, httpMethodGet, "/v2/ListBuckets", nil, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// FindBucketByGlobalAlias resolves a bucket ID from a global alias.
func (c *Client) FindBucketByGlobalAlias(ctx context.Context, alias string) (*BucketSummary, error) {
	buckets, err := c.ListBuckets(ctx)
	if err != nil {
		return nil, err
	}
	for i := range buckets {
		for _, a := range buckets[i].GlobalAliases {
			if a == alias {
				return &buckets[i], nil
			}
		}
	}
	return nil, &APIError{StatusCode: http.StatusNotFound, Method: httpMethodGet, Path: "/v2/ListBuckets", Body: "bucket alias not found: " + alias}
}

const (
	httpMethodGet  = "GET"
	httpMethodPost = "POST"
)
