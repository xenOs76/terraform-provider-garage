package garage

import "context"

// AddGlobalBucketAlias adds a global alias to a bucket.
func (c *Client) AddGlobalBucketAlias(ctx context.Context, req AddGlobalBucketAliasRequest) (*BucketInfo, error) {
	var out BucketInfo
	if err := c.do(ctx, httpMethodPost, "/v2/AddBucketAlias", nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// AddLocalBucketAlias adds a local alias to a bucket.
func (c *Client) AddLocalBucketAlias(ctx context.Context, req AddLocalBucketAliasRequest) (*BucketInfo, error) {
	var out BucketInfo
	if err := c.do(ctx, httpMethodPost, "/v2/AddBucketAlias", nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// RemoveGlobalBucketAlias removes a global alias from a bucket.
func (c *Client) RemoveGlobalBucketAlias(ctx context.Context, req AddGlobalBucketAliasRequest) (*BucketInfo, error) {
	var out BucketInfo
	if err := c.do(ctx, httpMethodPost, "/v2/RemoveBucketAlias", nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// RemoveLocalBucketAlias removes a local alias from a bucket.
func (c *Client) RemoveLocalBucketAlias(ctx context.Context, req AddLocalBucketAliasRequest) (*BucketInfo, error) {
	var out BucketInfo
	if err := c.do(ctx, httpMethodPost, "/v2/RemoveBucketAlias", nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
