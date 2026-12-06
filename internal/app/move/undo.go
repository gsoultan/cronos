// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Undo puts back the datasets a move replaced.

package move

import (
	"context"
	"fmt"

	codec "github.com/gsoultan/cronos/internal/adapter/codec/yaml"
	"github.com/gsoultan/cronos/internal/core/principal"
)

// Undo publishes, for each dataset moved, the version the move replaced —
// only where it is still the version the move stored, so an undo never
// throws away an edit made since. The copied tables stay: dropping data is
// left to a person.
func (s *Service) Undo(ctx context.Context, pr principal.Principal, moved []Moved) ([]Moved, error) {
	if !pr.CanAdminProject() {
		return nil, fmt.Errorf("%w: undoing a move is for a project's administrators", ErrForbidden)
	}
	if s.history == nil {
		return nil, ErrNoHistory
	}
	var out []Moved
	for _, m := range moved {
		raw, err := s.history.AtVersion(ctx, pr, codec.KindDataset, m.Dataset, m.Before)
		if err != nil {
			return out, err
		}
		res, err := s.publisher.PublishIf(ctx, raw, pr, m.After)
		if err != nil {
			return out, fmt.Errorf("dataset %q: %w", m.Dataset, err)
		}
		out = append(out, Moved{Dataset: m.Dataset, Before: m.After, After: res.Version})
	}
	return out, nil
}
