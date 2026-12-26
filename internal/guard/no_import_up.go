package guard

import (
	"github.com/hpcsc/guards/internal/config"
	"github.com/hpcsc/guards/internal/model"
)

type Finding struct {
	File      string `json:"file"`
	Line      int    `json:"line"`
	Check     string `json:"check"`
	FromLayer string `json:"from_layer,omitempty"`
	ToLayer   string `json:"to_layer,omitempty"`
	Match     string `json:"match,omitempty"`
	Pattern   string `json:"pattern,omitempty"`
	Guideline string `json:"guideline,omitempty"`
}

func NoImportUp(diff model.Diff, head model.Snapshot, layers config.Layers) []Finding {
	orderIndex := make(map[string]int, len(layers.Order))
	for i, name := range layers.Order {
		orderIndex[name] = i
	}

	layerOf := make(map[string]string, len(head.Modules))
	for _, m := range head.Modules {
		layerOf[m.ID] = m.Layer
	}

	var findings []Finding
	for _, d := range diff.AddedDeps {
		fromLayer := layerOf[d.From]
		toLayer := layerOf[d.To]
		if fromLayer == "" || toLayer == "" {
			continue
		}
		if orderIndex[fromLayer] > orderIndex[toLayer] {
			findings = append(findings, Finding{
				File:      d.SourceFile,
				Line:      d.SourceLine,
				Check:     "no-import-up",
				FromLayer: fromLayer,
				ToLayer:   toLayer,
			})
		}
	}
	return findings
}
