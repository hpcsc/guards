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

func (r *Runner) Run(base string, head string, headIsWorkingTree bool, layers config.Layers) ([]guard.Finding, error) {
	baseModel, err := r.adapter.ModelAt(base, layers)
	if err != nil {
		return nil, fmt.Errorf("build model at %s: %w", base, err)
	}

	var headModel model.Model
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

	added := headModel.AddedDepends(baseModel)

	var all []guard.Finding
	for _, g := range r.guards {
		all = append(all, g(added, headModel, layers)...)
	}
	return all, nil
}
