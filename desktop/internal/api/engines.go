package api

import (
	"context"
	"net/http"
	"net/url"
)

func (c *Client) EngineModels(ctx context.Context, engine, workerID string) (EngineCatalog, error) {
	query := url.Values{}
	if workerID != "" {
		query.Set("worker_id", workerID)
	}
	return c.engineModels(ctx, engine, query)
}

func (c *Client) BeeEngineModels(ctx context.Context, engine, beeID string) (EngineCatalog, error) {
	return c.engineModels(ctx, engine, url.Values{"bee_id": {beeID}})
}

func (c *Client) engineModels(ctx context.Context, engine string, query url.Values) (EngineCatalog, error) {
	path := "/engines/" + escapeSegment(engine) + "/models"
	if len(query) > 0 {
		path += "?" + query.Encode()
	}
	var out EngineCatalog
	if err := c.Do(ctx, http.MethodGet, path, nil, &out); err != nil {
		return EngineCatalog{}, err
	}
	if out.Models == nil {
		out.Models = []EngineModel{}
	}
	return out, nil
}
