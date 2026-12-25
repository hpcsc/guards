package core

import (
	"fmt"

	"github.com/hpcsc/guards/internal/config"
	"github.com/hpcsc/guards/internal/guard"
	"github.com/hpcsc/guards/internal/model"
)

type Adapter interface {
	Model(layers config.Layers) (model.Model, error)
	ModelAt(ref string, layers config.Layers) (model.Model, error)
}

type Guard func(added []model.Depends, head model.Model, layers config.Layers) []guard.Finding

type Runner struct {
	adapter Adapter
	guards  []Guard
}

func NewRunner(adapter Adapter, guards ...Guard) *Runner {
	return &Runner{adapter: adapter, guards: guards}
}

func (r *Runner) Run(base string, head string, headIsWorkingTree bool, all bool, layers config.Layers) ([]guard.Finding, error) {
	var headModel model.Model
	var err error
	if headIsWorkingTree {
		headModel, err = r.adapter.Model(layers)
	} else {
		headModel, err = r.adapter.ModelAt(head, layers)
	}
	if err != nil {
		if headIsWorkingTree {
			return nil, fmt.Errorf("build model at working tree: %w", err)
		}
		return nil, fmt.Errorf("build model at %s: %w", head, err)
	}

	var added []model.Depends
	if all {
		added = headModel.Depends
	} else {
		baseModel, err := r.adapter.ModelAt(base, layers)
		if err != nil {
			return nil, fmt.Errorf("build model at %s: %w", base, err)
		}
		added = headModel.AddedDepends(baseModel)
	}

	var findings []guard.Finding
	for _, g := range r.guards {
		findings = append(findings, g(added, headModel, layers)...)
	}
	return findings, nil
}
