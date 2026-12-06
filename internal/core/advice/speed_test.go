// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests a report's speed: its blocks, its opens, and what a fix takes off.

package advice_test

import (
	"testing"
	"time"

	"github.com/gsoultan/cronos/internal/core/advice"
	"github.com/gsoultan/cronos/internal/core/workload"
)

func roll(project, report, block, fp string, origin workload.Origin, runs int64, took time.Duration) workload.Rollup {
	r := workload.Rollup{Key: workload.Key{Org: "acme", Project: project, Source: "pg", Fingerprint: fp,
		Report: report, Block: block, Origin: origin}, Runs: runs, TotalMS: float64(runs) * float64(took.Milliseconds()), MaxMS: float64(took.Milliseconds())}
	r.Buckets[workload.Bucket(took)] = runs
	return r
}

func TestSpeedAddsBlocksAndTakesOffWhatAFixSaves(t *testing.T) {
	rs := []workload.Rollup{
		roll("finance", "sales", "Revenue", "a", workload.Portal, 40, 200*time.Millisecond),
		roll("finance", "sales", "By region", "b", workload.Portal, 40, 6*time.Second),
		roll("finance", "sales", "By region", "b", workload.Schedule, 500, 9*time.Second), // nobody waited
		roll("finance", "other", "Revenue", "a", workload.Portal, 99, time.Second),
		roll("sales", "sales", "Revenue", "a", workload.Portal, 99, time.Second),
	}
	fix := advice.Recommendation{ID: "f1", Kind: advice.Index, Title: "Index orders on (region)",
		Projects: []advice.Share{{Project: "finance", Statements: []string{"b"}}},
		Saving:   advice.Saving{P95MS: 6000, PredictedMS: 400}}
	unrelated := advice.Recommendation{ID: "f2", Projects: []advice.Share{{Project: "sales", Statements: []string{"a"}}},
		Saving: advice.Saving{P95MS: 1000, PredictedMS: 10}}
	s := advice.Speed("finance", "sales", 7, rs, []advice.Recommendation{fix, unrelated})
	if s.Opens != 40 || len(s.Blocks) != 2 {
		t.Fatalf("want two blocks over 40 opens: %+v", s)
	}
	if len(s.Fixes) != 1 || s.Fixes[0].ID != "f1" {
		t.Fatalf("only the fix for this project's blocks: %+v", s.Fixes)
	}
	region := s.Blocks[0]
	if region.Block != "By region" || region.Fixes[0] != "f1" || region.PredictedMS >= region.P95MS {
		t.Fatalf("the slow block is the fix's: %+v", region)
	}
	if s.PredictedMS >= s.P95MS || s.P95MS < 6000 {
		t.Fatalf("the report gets faster: %+v", s)
	}
}
