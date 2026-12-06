// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Service adds, enrolls, recognises and removes workers.

package fleet

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/gsoultan/cronos/internal/core/worker"
)

// EnrollFor is how long an enrollment token stays usable.
const EnrollFor = time.Hour

// Service is the platform's side of its workers.
type Service struct {
	store Store
	now   func() time.Time
}

// New wires a service over a store.
func New(s Store) *Service { return &Service{store: s, now: time.Now} }

// WithClock replaces the clock, for tests.
func (s *Service) WithClock(now func() time.Time) *Service { s.now = now; return s }

// Add creates a worker and returns the one enrollment token it will ever be
// shown with.
func (s *Service) Add(ctx context.Context, name string, serves []worker.Serve, by string) (worker.Worker, string, error) {
	w := worker.Worker{
		ID: worker.NewID(), Name: strings.TrimSpace(name), Serves: normal(serves),
		CreatedAt: s.now().UTC(), CreatedBy: by,
	}
	if err := s.check(ctx, w); err != nil {
		return worker.Worker{}, "", err
	}
	token := worker.NewToken()
	if err := s.store.CreateWorker(ctx, w, worker.Hash(token), s.now().Add(EnrollFor)); err != nil {
		return worker.Worker{}, "", err
	}
	return w, token, nil
}

// Serve replaces what a worker serves.
func (s *Service) Serve(ctx context.Context, id string, serves []worker.Serve) (worker.Worker, error) {
	w, err := s.store.Worker(ctx, id)
	if err != nil {
		return worker.Worker{}, err
	}
	w.Serves = normal(serves)
	if err := s.check(ctx, w); err != nil {
		return worker.Worker{}, err
	}
	if err := s.store.SetServes(ctx, id, w.Serves); err != nil {
		return worker.Worker{}, err
	}
	return w, nil
}

// Reissue returns a fresh enrollment token, for a machine being rebuilt. The
// key the worker holds now keeps working until a new machine enrolls.
func (s *Service) Reissue(ctx context.Context, id string) (string, error) {
	token := worker.NewToken()
	if err := s.store.SetEnrollment(ctx, id, worker.Hash(token), s.now().Add(EnrollFor)); err != nil {
		return "", err
	}
	return token, nil
}

// Enroll trades a token for a key, once.
func (s *Service) Enroll(ctx context.Context, token string) (worker.Worker, string, error) {
	if !worker.IsToken(token) {
		return worker.Worker{}, "", worker.ErrEnrollment
	}
	key := worker.NewKey()
	w, err := s.store.Enroll(ctx, worker.Hash(token), worker.Hash(key), s.now().UTC())
	if err != nil {
		return worker.Worker{}, "", err
	}
	return w, key, nil
}

// Recognise is the worker a key belongs to, and records that it called.
func (s *Service) Recognise(ctx context.Context, key, version string) (worker.Worker, error) {
	if !worker.IsKey(key) {
		return worker.Worker{}, worker.ErrKey
	}
	w, err := s.store.ByKey(ctx, worker.Hash(key))
	if err != nil {
		return worker.Worker{}, err
	}
	at := s.now().UTC()
	if err := s.store.Seen(ctx, w.ID, version, at); err != nil {
		return worker.Worker{}, err
	}
	w.LastSeen, w.Version = &at, version
	return w, nil
}

// Workers lists every worker.
func (s *Service) Workers(ctx context.Context) ([]worker.Worker, error) { return s.store.Workers(ctx) }

// Worker reads one.
func (s *Service) Worker(ctx context.Context, id string) (worker.Worker, error) {
	return s.store.Worker(ctx, id)
}

// Remove deletes a worker. Its key stops working on its next call.
func (s *Service) Remove(ctx context.Context, id string) error { return s.store.DeleteWorker(ctx, id) }

/*
check validates the worker and holds the one rule that spans workers: an
address answers for one project. Two workers may share an address, which is how
a project stays up when one of them is down, but only for the same project.
*/
func (s *Service) check(ctx context.Context, w worker.Worker) error {
	if err := w.Validate(); err != nil {
		return err
	}
	all, err := s.store.Workers(ctx)
	if err != nil {
		return err
	}
	for _, other := range all {
		if other.ID == w.ID {
			continue
		}
		if other.Name == w.Name {
			return worker.ErrExists
		}
		if err := clash(w.Serves, other.Serves); err != nil {
			return err
		}
	}
	return nil
}

// clash finds an address one list gives to a project the other gives to another.
func clash(mine, theirs []worker.Serve) error {
	for _, m := range mine {
		for _, o := range theirs {
			if m.Host != "" && m.Host == o.Host && !m.Same(o) {
				return fmt.Errorf("%w: %s answers for %s/%s", worker.ErrHostTaken, m.Host, o.Org, o.Project)
			}
		}
	}
	return nil
}

func normal(in []worker.Serve) []worker.Serve {
	out := make([]worker.Serve, 0, len(in))
	for _, s := range in {
		out = append(out, worker.Serve{
			Org: strings.TrimSpace(s.Org), Project: strings.TrimSpace(s.Project), Host: worker.Normal(s.Host),
		})
	}
	return out
}
