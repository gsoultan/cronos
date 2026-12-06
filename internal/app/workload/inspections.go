// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Inspections reads the plan of each slow statement, now and then, off the request path.

package workload

import (
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gsoultan/cronos/internal/core/query"
	"github.com/gsoultan/cronos/internal/core/workload"
)

const (
	// DefaultSlow is how long a query takes before its plan is worth reading.
	DefaultSlow = 500 * time.Millisecond
	// InspectEvery is how often one statement's plan is read again.
	InspectEvery = 6 * time.Hour
	// MaxSeen bounds the statements remembered as recently inspected.
	MaxSeen = 10000
	// Queue bounds the plans waiting to be read.
	Queue = 32
)

type job struct {
	s  workload.Sample
	p  query.Plan
	in Inspector
}

/*
Inspections reads the plan of each slow statement, now and then.

A query slower than the threshold, or one that timed out or hit the row cap, is
queued with the plan that ran it — the same compiled statement and arguments,
so the same row-level security — and one worker asks the database how it ran
it. Each statement is read at most once in InspectEvery per organization,
project and source, so a slow report opened a thousand times is planned once.

The arguments are tenant values and stay in memory, only for as long as the
job waits; what is kept is the inspection, whose conditions are normalized.
A full queue drops the job: it will be offered again the next time the query
is slow.
*/
type Inspections struct {
	slow time.Duration
	mu   sync.Mutex
	seen map[string]time.Time
	// again is statements whose plan is read on their next run, however
	// quick: a fix was just made for them, and a quick run is the point.
	again   map[string]bool
	queue   chan job
	dropped atomic.Int64

	store PlanStore
	log   *slog.Logger
	now   func() time.Time
}

// NewInspections reads plans slower than slow into store. Zero or less
// turns inspection off.
func NewInspections(store PlanStore, slow time.Duration, log *slog.Logger) *Inspections {
	return &Inspections{slow: slow, seen: map[string]time.Time{}, again: map[string]bool{}, queue: make(chan job, Queue),
		store: store, log: log, now: time.Now}
}

// Offer queues s for inspection if it was slow and its statement has not been
// read lately. Never blocks.
func (i *Inspections) Offer(s workload.Sample, p query.Plan, in Inspector) {
	if in == nil || p.Empty() || (s.Failed && !s.TimedOut) {
		return
	}
	key := inspectionKey(s.Org, s.Project, s.Source, workload.Fingerprint(s.Statement))
	if !i.takeAgain(key) && (!i.worth(s) || !i.claim(key)) {
		return
	}
	select {
	case i.queue <- job{s: s, p: p, in: in}:
	default:
		i.dropped.Add(1)
		i.release(key)
	}
}

func inspectionKey(org, project, source, fingerprint string) string {
	return org + "\x00" + project + "\x00" + source + "\x00" + fingerprint
}

// Again has a statement's plan read on its next run, slow or not and however
// lately it was read: a fix was made for it, and the plan after is the proof.
func (i *Inspections) Again(org, project, source, fingerprint string) {
	if i.slow <= 0 {
		return
	}
	i.mu.Lock()
	defer i.mu.Unlock()
	if len(i.again) >= MaxSeen {
		clear(i.again)
	}
	i.again[inspectionKey(org, project, source, fingerprint)] = true
}

// takeAgain says key was asked for again, and claims it if so.
func (i *Inspections) takeAgain(key string) bool {
	i.mu.Lock()
	defer i.mu.Unlock()
	if !i.again[key] {
		return false
	}
	delete(i.again, key)
	i.seen[key] = i.now()
	return true
}

// worth says a sample is slow enough to look at: past the threshold, timed
// out or capped. A query that failed for another reason has no plan to show.
func (i *Inspections) worth(s workload.Sample) bool {
	if i.slow <= 0 || (s.Failed && !s.TimedOut) {
		return false
	}
	return s.Took >= i.slow || s.TimedOut || s.Capped
}

// claim marks key inspected now, unless it was within InspectEvery.
func (i *Inspections) claim(key string) bool {
	now := i.now()
	i.mu.Lock()
	defer i.mu.Unlock()
	if at, ok := i.seen[key]; ok && now.Sub(at) < InspectEvery {
		return false
	}
	if len(i.seen) >= MaxSeen {
		i.forget(now)
	}
	i.seen[key] = now
	return true
}

func (i *Inspections) release(key string) {
	i.mu.Lock()
	delete(i.seen, key)
	i.mu.Unlock()
}

// forget drops what is past InspectEvery, and everything if that was not
// enough: reading a few plans again is cheaper than growing without bound.
func (i *Inspections) forget(now time.Time) {
	for k, at := range i.seen {
		if now.Sub(at) >= InspectEvery {
			delete(i.seen, k)
		}
	}
	if len(i.seen) >= MaxSeen {
		clear(i.seen)
	}
}

// Dropped is how many slow queries found the queue full.
func (i *Inspections) Dropped() int64 { return i.dropped.Load() }
