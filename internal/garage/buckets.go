package garage

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// CreateBucket creates a new bucket.
func (c *Client) CreateBucket(ctx context.Context, req CreateBucketRequest) (*BucketInfo, error) {
	var out BucketInfo
	if err := c.do(ctx, httpMethodPost, "/v2/CreateBucket", nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetBucketInfo returns detailed information about a bucket by ID.
func (c *Client) GetBucketInfo(ctx context.Context, id string) (*BucketInfo, error) {
	q := url.Values{"id": {id}}
	var out BucketInfo
	if err := c.do(ctx, httpMethodGet, "/v2/GetBucketInfo", q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetBucketInfoByGlobalAlias returns detailed information about a bucket by global alias.
func (c *Client) GetBucketInfoByGlobalAlias(ctx context.Context, alias string) (*BucketInfo, error) {
	q := url.Values{"globalAlias": {alias}}
	var out BucketInfo
	if err := c.do(ctx, httpMethodGet, "/v2/GetBucketInfo", q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// SearchBucketInfo returns detailed information about a bucket matching a search query.
func (c *Client) SearchBucketInfo(ctx context.Context, search string) (*BucketInfo, error) {
	q := url.Values{"search": {search}}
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
	return c.ListBucketsWithOptions(ctx, nil)
}

// ListBucketsWithOptions returns buckets in the cluster with optional pagination.
func (c *Client) ListBucketsWithOptions(ctx context.Context, opts *ListOptions) ([]BucketSummary, error) {
	var out []BucketSummary
	if err := c.do(ctx, httpMethodGet, "/v2/ListBuckets", opts.queryValues(), nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// ListBucketsInfo returns detailed information for buckets in the cluster with optional pagination.
func (c *Client) ListBucketsInfo(ctx context.Context, opts *ListOptions) ([]BucketInfo, error) {
	var out []BucketInfo
	if err := c.do(ctx, httpMethodGet, "/v2/ListBucketsInfo", opts.queryValues(), nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (o *ListOptions) queryValues() url.Values {
	if o == nil || (o.Offset == nil && o.Limit == nil) {
		return nil
	}
	q := url.Values{}
	if o.Offset != nil && *o.Offset != "" {
		q.Set("offset", *o.Offset)
	}
	if o.Limit != nil {
		q.Set("limit", strconv.FormatInt(*o.Limit, 10))
	}
	return q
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
