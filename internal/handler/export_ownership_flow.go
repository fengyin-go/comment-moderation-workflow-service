package handler

import (
	"commentmod/internal/model"
	"commentmod/internal/service"
	"commentmod/internal/store"
)

type ExportOwnershipOutcome struct{ Cached, Exported string }

func RunExportOwnershipFlow() ExportOwnershipOutcome {
	buffer := []byte("first")
	payload := model.NewExportPayload(buffer)
	cache := &store.ExportPayloadCache{}
	cache.Put(payload)
	release := make(chan struct{})
	exporter := service.NewDeferredExporter(release)
	exporter.Queue(payload)
	copy(buffer, []byte("later"))
	close(release)
	return ExportOwnershipOutcome{Cached: cache.Get().Text(), Exported: exporter.Result()}
}
