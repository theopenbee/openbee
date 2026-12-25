package api

import (
	"context"
	"net/http"
	"net/url"
)

func (c *Client) EngineModels(ctx context.Context, engine, workerID string) (EngineCatalog, error) {
	path := "/engines/" + escapeSegment(engine) + "/models"
	if workerID != "" {
		path += "?" + url.Values{"worker_id": {workerID}}.Encode()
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
