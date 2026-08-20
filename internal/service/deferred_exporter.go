package service

import "commentmod/internal/model"

type DeferredExporter struct {
	release <-chan struct{}
	done    chan string
}

func NewDeferredExporter(release <-chan struct{}) *DeferredExporter {
	return &DeferredExporter{release: release, done: make(chan string, 1)}
}

func (e *DeferredExporter) Queue(payload model.ExportPayload) {
	go func() {
		<-e.release
		e.done <- payload.Text()
	}()
}

func (e *DeferredExporter) Result() string { return <-e.done }
