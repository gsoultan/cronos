// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Sealing secrets found inline in definitions, including their stored history.

package publish

import (
	"context"
	"fmt"

	codec "github.com/gsoultan/cronos/internal/adapter/codec/yaml"
	"github.com/gsoultan/cronos/internal/core/definition"
	"github.com/gsoultan/cronos/internal/core/principal"
)

/*
WithKeeper seals a datasource's credentials instead of storing them.

A connection string with the password in it — what a first deployment writes,
what a pipeline publishing from a laptop writes — went into the definition
store as it arrived: in its current row, in every version of its history, in
every backup of that database, and back out to every editor who opened it. With
a keeper the username and password are lifted into the project's vault, sealed,
and the definition stores ${secret:…} references to them instead.
*/
func (s *Service) WithKeeper(k Keeper) *Service {
	s.keeper = k
	return s
}

/*
sealed returns raw with every credential in a datasource lifted into the
keeper, or raw itself when there is nothing to lift.

Without a keeper that can store one, a credential in the clear is refused
rather than stored: the alternative is the plaintext this exists to keep out of
the store. The message names the two ways forward and never the value.
*/
func (s *Service) sealed(ctx context.Context, pr principal.Principal,
	kind string, raw []byte) ([]byte, error) {

	if kind != codec.KindDataSource {
		return raw, nil
	}
	src, err := codec.Loader{}.DataSource(raw)
	if err != nil {
		return nil, err
	}
	out, lifted := src.Lift()
	if len(lifted) == 0 {
		return raw, nil
	}
	if s.keeper == nil || !s.keeper.Available() {
		return nil, fmt.Errorf("%w: datasource %q has a username or password written into it, "+
			"and this deployment has nowhere to keep one sealed. Write ${secret:name} in its "+
			"place, or run with CRONOS_SECRETS_KEY and a database store (CRONOS_STORE_DSN), "+
			"which seal it for you", definition.ErrInvalid, src.Name)
	}
	for _, l := range lifted {
		if err := s.keeper.Set(ctx, pr, l.Secret, l.Value); err != nil {
			return nil, fmt.Errorf("publish: sealing %s of datasource %q: %w", l.Secret, src.Name, err)
		}
	}
	return codec.Reconnected(raw, out)
}

/*
Rewriter rewrites a definition's stored history in place.

Optional, and asserted for on the store: a directory keeps no history to
rewrite. The SQL store implements it.
*/
type Rewriter interface {
	RewriteVersions(ctx context.Context, pr principal.Principal, kind, name string,
		fn func(raw []byte) ([]byte, error)) (int, error)
}

/*
SealStored lifts the credentials out of every datasource already stored in the
clear — the migration for a store written before publishing sealed them. Run at
startup, as the deployment.

The current definition is published again with references, which records a new
version and reopens its connection through the vault. Its earlier versions are
rewritten in place with the same references and nothing stored for them: a
password in last March's version is last March's password, and history is no
reason to keep one. A version id then names the edit rather than these exact
bytes, the one thing given up.

Returns the datasources it sealed, and those it could not because there is no
keeper — which is the caller's to say out loud.
*/
func (s *Service) SealStored(ctx context.Context, pr principal.Principal) (sealed, clear []string, err error) {
	entries, err := s.store.List(ctx, pr)
	if err != nil {
		return nil, nil, err
	}
	for _, e := range entries {
		if e.Kind != codec.KindDataSource {
			continue
		}
		did, err := s.sealOne(ctx, pr, e.Name)
		switch {
		case err != nil:
			return sealed, clear, fmt.Errorf("sealing datasource %q: %w", e.Name, err)
		case did == inClear:
			clear = append(clear, e.Name)
		case did == lifted:
			sealed = append(sealed, e.Name)
		}
	}
	return sealed, clear, nil
}

type outcome int

const (
	nothing outcome = iota
	lifted
	inClear
)

func (s *Service) sealOne(ctx context.Context, pr principal.Principal, name string) (outcome, error) {
	raw, err := s.store.Get(ctx, pr, codec.KindDataSource, name)
	if err != nil {
		return nothing, err
	}
	src, err := codec.Loader{}.DataSource(raw)
	if err != nil || !src.Inline() {
		// One this build will not load is refused at startup already, and
		// loudly; it is not this step's to rewrite.
		return s.scrubHistory(ctx, pr, name)
	}
	if s.keeper == nil || !s.keeper.Available() {
		return inClear, nil
	}
	now, err := s.sealed(ctx, pr, codec.KindDataSource, raw)
	if err != nil {
		return nothing, err
	}
	if _, err := s.store.Put(ctx, pr, codec.KindDataSource, name, now); err != nil {
		return nothing, err
	}
	if s.live != nil {
		if err := s.live.Apply(now); err != nil {
			return nothing, err
		}
	}
	if _, err := s.scrubHistory(ctx, pr, name); err != nil {
		return nothing, err
	}
	return lifted, nil
}

// scrubHistory rewrites every stored version of a datasource with its
// credentials as references, storing none of them.
func (s *Service) scrubHistory(ctx context.Context, pr principal.Principal, name string) (outcome, error) {
	h, ok := s.store.(Rewriter)
	if !ok || s.keeper == nil || !s.keeper.Available() {
		return nothing, nil
	}
	n, err := h.RewriteVersions(ctx, pr, codec.KindDataSource, name, func(raw []byte) ([]byte, error) {
		src, err := codec.Loader{}.DataSource(raw)
		if err != nil {
			return raw, nil
		}
		out, took := src.Lift()
		if len(took) == 0 {
			return raw, nil
		}
		return codec.Reconnected(raw, out)
	})
	if err != nil || n == 0 {
		return nothing, err
	}
	return lifted, nil
}
