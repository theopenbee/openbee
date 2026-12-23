package api

import (
	"context"
	"net/http"
)

type StorageItem struct {
	Key       string `json:"key"`
	Bytes     int64  `json:"bytes"`
	Cleanable bool   `json:"cleanable"`
}

type StorageUsage struct {
	Home       string        `json:"home"`
	TotalBytes int64         `json:"total_bytes"`
	Items      []StorageItem `json:"items"`
}

type StorageCleanup struct {
	Enabled       bool `json:"enabled"`
	RetentionDays int  `json:"retention_days"`
}

type StorageCleanupResult struct {
	Files int   `json:"files"`
	Bytes int64 `json:"bytes"`
}

func (c *Client) StorageUsage(ctx context.Context) (StorageUsage, error) {
	var out StorageUsage
	err := c.Do(ctx, http.MethodGet, "/storage/usage", nil, &out)
	return out, err
}

func (c *Client) StorageCleanup(ctx context.Context) (StorageCleanup, error) {
	var out StorageCleanup
	err := c.Do(ctx, http.MethodGet, "/storage/cleanup", nil, &out)
	return out, err
}

func (c *Client) SetStorageCleanup(ctx context.Context, settings StorageCleanup) (StorageCleanup, error) {
	var out StorageCleanup
	err := c.Do(ctx, http.MethodPut, "/storage/cleanup", settings, &out)
	return out, err
}

func (c *Client) RunStorageCleanup(ctx context.Context, retentionDays int) (StorageCleanupResult, error) {
	var out StorageCleanupResult
	err := c.Do(ctx, http.MethodPost, "/storage/cleanup/run", map[string]int{"retention_days": retentionDays}, &out)
	return out, err
}
