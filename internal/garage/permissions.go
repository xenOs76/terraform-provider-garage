package garage

import "context"

// AllowBucketKey grants permissions on a bucket to an access key.
func (c *Client) AllowBucketKey(ctx context.Context, req BucketKeyPermChangeRequest) (*BucketInfo, error) {
	var out BucketInfo
	if err := c.do(ctx, httpMethodPost, "/v2/AllowBucketKey", nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DenyBucketKey revokes permissions on a bucket from an access key.
func (c *Client) DenyBucketKey(ctx context.Context, req BucketKeyPermChangeRequest) (*BucketInfo, error) {
	var out BucketInfo
	if err := c.do(ctx, httpMethodPost, "/v2/DenyBucketKey", nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// SyncBucketKeyPermissions sets bucket-key permissions to the desired state.
func (c *Client) SyncBucketKeyPermissions(ctx context.Context, bucketID, accessKeyID string, desired BucketKeyPerm) error {
	info, err := c.GetBucketInfo(ctx, bucketID)
	if err != nil {
		return err
	}

	current := BucketKeyPerm{}
	for _, k := range info.Keys {
		if k.AccessKeyID == accessKeyID {
			current = k.Permissions
			break
		}
	}

	if err := syncPermFlag(ctx, c, bucketID, accessKeyID, "read", desired.Read, current.Read); err != nil {
		return err
	}
	if err := syncPermFlag(ctx, c, bucketID, accessKeyID, "write", desired.Write, current.Write); err != nil {
		return err
	}
	return syncPermFlag(ctx, c, bucketID, accessKeyID, "owner", desired.Owner, current.Owner)
}

func syncPermFlag(ctx context.Context, c *Client, bucketID, accessKeyID, flag string, want, have bool) error {
	if want == have {
		return nil
	}

	req := BucketKeyPermChangeRequest{
		BucketID:    bucketID,
		AccessKeyID: accessKeyID,
		Permissions: BucketKeyPerm{},
	}

	if want {
		switch flag {
		case "read":
			req.Permissions.Read = true
		case "write":
			req.Permissions.Write = true
		case "owner":
			req.Permissions.Owner = true
		default:
			return nil
		}
		_, err := c.AllowBucketKey(ctx, req)
		return err
	}

	switch flag {
	case "read":
		req.Permissions.Read = true
	case "write":
		req.Permissions.Write = true
	case "owner":
		req.Permissions.Owner = true
	default:
		return nil
	}
	_, err := c.DenyBucketKey(ctx, req)
	return err
}

// RevokeBucketKeyPermissions removes all granted permissions for a key on a bucket.
func (c *Client) RevokeBucketKeyPermissions(ctx context.Context, bucketID, accessKeyID string, perms BucketKeyPerm) error {
	req := BucketKeyPermChangeRequest{
		BucketID:    bucketID,
		AccessKeyID: accessKeyID,
		Permissions: perms,
	}
	if perms.Read || perms.Write || perms.Owner {
		_, err := c.DenyBucketKey(ctx, req)
		return err
	}
	return nil
}
