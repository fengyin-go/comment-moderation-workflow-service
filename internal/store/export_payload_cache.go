package store

import "commentmod/internal/model"

type ExportPayloadCache struct{ payload model.ExportPayload }

func (c *ExportPayloadCache) Put(payload model.ExportPayload) { c.payload = payload }
func (c *ExportPayloadCache) Get() model.ExportPayload        { return c.payload }
