package core

import (
	"fmt"

	"github.com/hpcsc/guards/internal/config"
	"github.com/hpcsc/guards/internal/guard"
	"github.com/hpcsc/guards/internal/model"
)

type Adapter interface {
	Snapshot(layers config.Layers) (model.Snapshot, error)
	SnapshotAt(ref string, layers config.Layers) (model.Snapshot, error)
}

type Guard func(added []model.Dep, head model.Snapshot, layers config.Layers) []guard.Finding

type Runner struct {
	adapter Adapter
	guards  []Guard
}

func NewRunner(adapter Adapter, guards ...Guard) *Runner {
	return &Runner{adapter: adapter, guards: guards}
}

func (r *Runner) Run(base string, head string, headIsWorkingTree bool, all bool, layers config.Layers) ([]guard.Finding, error) {
	var headSnapshot model.Snapshot
	var err error
	if headIsWorkingTree {
		headSnapshot, err = r.adapter.Snapshot(layers)
	} else {
		headSnapshot, err = r.adapter.SnapshotAt(head, layers)
	}
	if err != nil {
		if headIsWorkingTree {
			return nil, fmt.Errorf("build snapshot at working tree: %w", err)
		}
		return nil, fmt.Errorf("build snapshot at %s: %w", head, err)
	}

	var added []model.Dep
	if all {
		added = headSnapshot.Deps
	} else {
		baseSnapshot, err := r.adapter.SnapshotAt(base, layers)
		if err != nil {
			return nil, fmt.Errorf("build snapshot at %s: %w", base, err)
		}
		added = headSnapshot.AddedDeps(baseSnapshot)
	}

	var findings []guard.Finding
	for _, g := range r.guards {
		findings = append(findings, g(added, headSnapshot, layers)...)
	}
	return findings, nil
}
