package model

type ExportPayload struct{ Body []byte }

func NewExportPayload(body []byte) ExportPayload { return ExportPayload{Body: body} }
func (p ExportPayload) Text() string             { return string(p.Body) }
