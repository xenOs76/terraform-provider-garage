package garage

import "encoding/json"

// BucketKeyPerm represents read/write/owner flags on a bucket-key binding.
type BucketKeyPerm struct {
	Read  bool `json:"read,omitempty"`
	Write bool `json:"write,omitempty"`
	Owner bool `json:"owner,omitempty"`
}

// BucketQuotas holds optional bucket size/object limits.
type BucketQuotas struct {
	MaxObjects *int64 `json:"maxObjects,omitempty"`
	MaxSize    *int64 `json:"maxSize,omitempty"`
}

// UpdateBucketQuotas is the quotas field for UpdateBucket requests.
// Both fields are always marshaled (null means unlimited or cleared).
type UpdateBucketQuotas struct {
	MaxObjects *int64 `json:"maxObjects"`
	MaxSize    *int64 `json:"maxSize"`
}

// BucketLocalAlias is a key-scoped bucket alias.
type BucketLocalAlias struct {
	AccessKeyID string `json:"accessKeyId"`
	Alias       string `json:"alias"`
}

// CreateBucketRequest is the body for POST /v2/CreateBucket.
type CreateBucketRequest struct {
	GlobalAlias *string                 `json:"globalAlias,omitempty"`
	LocalAlias  *CreateBucketLocalAlias `json:"localAlias,omitempty"`
}

// CreateBucketLocalAlias is used when creating a bucket with a local alias.
type CreateBucketLocalAlias struct {
	AccessKeyID string         `json:"accessKeyId"`
	Alias       string         `json:"alias"`
	Allow       *BucketKeyPerm `json:"allow,omitempty"`
}

// BucketInfo is returned by GetBucketInfo and related endpoints.
type BucketInfo struct {
	ID                             string             `json:"id"`
	Created                        string             `json:"created"`
	GlobalAliases                  []string           `json:"globalAliases"`
	LocalAliases                   []BucketLocalAlias `json:"localAliases,omitempty"`
	WebsiteAccess                  bool               `json:"websiteAccess"`
	WebsiteConfig                  *WebsiteConfig     `json:"websiteConfig"`
	Keys                           []BucketInfoKey    `json:"keys"`
	Objects                        int64              `json:"objects"`
	Bytes                          int64              `json:"bytes"`
	UnfinishedUploads              int64              `json:"unfinishedUploads"`
	UnfinishedMultipartUploads     int64              `json:"unfinishedMultipartUploads"`
	UnfinishedMultipartUploadParts int64              `json:"unfinishedMultipartUploadParts"`
	UnfinishedMultipartUploadBytes int64              `json:"unfinishedMultipartUploadBytes"`
	Quotas                         BucketQuotas       `json:"quotas"`
	CorsRules                      json.RawMessage    `json:"corsRules"`
	LifecycleRules                 json.RawMessage    `json:"lifecycleRules"`
}

// BucketInfoKey is an access key with permissions on a bucket.
type BucketInfoKey struct {
	AccessKeyID        string        `json:"accessKeyId"`
	Name               string        `json:"name"`
	Permissions        BucketKeyPerm `json:"permissions"`
	BucketLocalAliases []string      `json:"bucketLocalAliases,omitempty"`
}

// WebsiteConfig is the website configuration returned by GetBucketInfo.
type WebsiteConfig struct {
	IndexDocument string          `json:"indexDocument"`
	ErrorDocument *string         `json:"errorDocument"`
	RoutingRules  json.RawMessage `json:"routingRules"`
}

// UpdateBucketWebsiteAccess is the websiteAccess field for UpdateBucket.
type UpdateBucketWebsiteAccess struct {
	Enabled       bool            `json:"enabled"`
	IndexDocument *string         `json:"indexDocument,omitempty"`
	ErrorDocument *string         `json:"errorDocument,omitempty"`
	RoutingRules  json.RawMessage `json:"routingRules,omitempty"`
}

// UpdateBucketRequest is the body for POST /v2/UpdateBucket.
type UpdateBucketRequest struct {
	CorsRules      json.RawMessage            `json:"corsRules,omitempty"`
	LifecycleRules json.RawMessage            `json:"lifecycleRules,omitempty"`
	Quotas         *UpdateBucketQuotas        `json:"quotas,omitempty"`
	WebsiteAccess  *UpdateBucketWebsiteAccess `json:"websiteAccess,omitempty"`
}

// BucketSummary is an item from GET /v2/ListBuckets.
type BucketSummary struct {
	ID            string             `json:"id"`
	Created       string             `json:"created"`
	GlobalAliases []string           `json:"globalAliases"`
	LocalAliases  []BucketLocalAlias `json:"localAliases"`
}

// KeyPerm is cluster-level key permission flags.
type KeyPerm struct {
	CreateBucket bool `json:"createBucket,omitempty"`
}

// KeyInfo is returned by GetKeyInfo and CreateKey.
type KeyInfo struct {
	AccessKeyID     string          `json:"accessKeyId"`
	Name            string          `json:"name"`
	Expired         bool            `json:"expired"`
	Created         *string         `json:"created"`
	Expiration      *string         `json:"expiration"`
	Permissions     KeyPerm         `json:"permissions"`
	SecretAccessKey *string         `json:"secretAccessKey"`
	Buckets         []KeyInfoBucket `json:"buckets"`
}

// KeyInfoBucket is a bucket reference on a key.
type KeyInfoBucket struct {
	ID            string        `json:"id"`
	GlobalAliases []string      `json:"globalAliases"`
	LocalAliases  []string      `json:"localAliases,omitempty"`
	Permissions   BucketKeyPerm `json:"permissions"`
}

// ImportKeyRequest is the body for POST /v2/ImportKey.
type ImportKeyRequest struct {
	AccessKeyID     string  `json:"accessKeyId"`
	SecretAccessKey string  `json:"secretAccessKey"`
	Name            *string `json:"name,omitempty"`
}

// ListOptions holds optional pagination parameters for list endpoints.
type ListOptions struct {
	Offset *string
	Limit  *int64
}

// KeySummary is an item from GET /v2/ListKeys.
type KeySummary struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	Expired    bool    `json:"expired"`
	Created    *string `json:"created"`
	Expiration *string `json:"expiration"`
}

// UpdateKeyRequest is the body for CreateKey and UpdateKey.
type UpdateKeyRequest struct {
	Name         *string  `json:"name,omitempty"`
	Expiration   *string  `json:"expiration,omitempty"`
	NeverExpires *bool    `json:"neverExpires,omitempty"`
	Allow        *KeyPerm `json:"allow,omitempty"`
	Deny         *KeyPerm `json:"deny,omitempty"`
}

// BucketKeyPermChangeRequest is used for AllowBucketKey and DenyBucketKey.
type BucketKeyPermChangeRequest struct {
	BucketID    string        `json:"bucketId"`
	AccessKeyID string        `json:"accessKeyId"`
	Permissions BucketKeyPerm `json:"permissions"`
}

// AddGlobalBucketAliasRequest adds a global alias to a bucket.
type AddGlobalBucketAliasRequest struct {
	BucketID    string `json:"bucketId"`
	GlobalAlias string `json:"globalAlias"`
}

// AddLocalBucketAliasRequest adds a local alias to a bucket.
type AddLocalBucketAliasRequest struct {
	BucketID    string `json:"bucketId"`
	LocalAlias  string `json:"localAlias"`
	AccessKeyID string `json:"accessKeyId"`
}

// CorsRule matches the Garage Admin API cors.Rule schema.
type CorsRule struct {
	ID             interface{} `json:"ID,omitempty"`
	AllowedHeaders []string    `json:"AllowedHeader,omitempty"`
	AllowedMethods []string    `json:"AllowedMethod"`
	AllowedOrigins []string    `json:"AllowedOrigin"`
	ExposeHeaders  []string    `json:"ExposeHeader,omitempty"`
	MaxAgeSeconds  *int64      `json:"MaxAgeSeconds,omitempty"`
}

// LifecycleRule matches the Garage Admin API lifecycle.Rule schema (subset).
type LifecycleRule struct {
	ID                             interface{}                  `json:"ID,omitempty"`
	Status                         string                       `json:"Status"`
	Filter                         *LifecycleFilter             `json:"Filter,omitempty"`
	Expiration                     *LifecycleExpiration         `json:"Expiration,omitempty"`
	AbortIncompleteMultipartUpload *LifecycleAbortIncompleteMPU `json:"AbortIncompleteMultipartUpload,omitempty"`
}

// LifecycleFilter is a lifecycle rule filter.
type LifecycleFilter struct {
	Prefix                *string          `json:"Prefix,omitempty"`
	ObjectSizeGreaterThan *int64           `json:"ObjectSizeGreaterThan,omitempty"`
	ObjectSizeLessThan    *int64           `json:"ObjectSizeLessThan,omitempty"`
	And                   *LifecycleFilter `json:"And,omitempty"`
}

// LifecycleExpiration is a lifecycle expiration rule.
type LifecycleExpiration struct {
	Days *int64  `json:"Days,omitempty"`
	Date *string `json:"Date,omitempty"`
}

// LifecycleAbortIncompleteMPU aborts incomplete multipart uploads.
type LifecycleAbortIncompleteMPU struct {
	DaysAfterInitiation *int64 `json:"DaysAfterInitiation,omitempty"`
}

// WebsiteRoutingRule matches website.RoutingRule from the API.
type WebsiteRoutingRule struct {
	Condition *WebsiteCondition `json:"Condition,omitempty"`
	Redirect  WebsiteRedirect   `json:"Redirect"`
}

// WebsiteCondition is a website routing rule condition.
type WebsiteCondition struct {
	HttpErrorCodeReturnedEquals *int64  `json:"HttpErrorCodeReturnedEquals,omitempty"`
	KeyPrefixEquals             *string `json:"KeyPrefixEquals,omitempty"`
}

// WebsiteRedirect is a website routing rule redirect.
type WebsiteRedirect struct {
	HostName             *string `json:"HostName,omitempty"`
	HttpRedirectCode     *int64  `json:"HttpRedirectCode,omitempty"`
	Protocol             *string `json:"Protocol,omitempty"`
	ReplaceKeyPrefixWith *string `json:"ReplaceKeyPrefixWith,omitempty"`
	ReplaceKeyWith       *string `json:"ReplaceKeyWith,omitempty"`
}
