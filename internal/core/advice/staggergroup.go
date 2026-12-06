// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Schedules that start together, and how to spread them out.

package advice

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"
)

// group is schedules that start in the same minute on one database.
type group struct {
	db      string
	members []fired
	// at is the first time they start together, and times how often they
	// do in the week ahead.
	at    time.Time
	times int
}

// together groups runs by database and starting minute, keeps the groups
// worth spreading out, and counts how often each set of schedules collides.
func together(runs []fired) []*group {
	at := map[string][]int{}
	for i, f := range runs {
		for _, t := range f.s.Fires {
			k := f.db + "\x00" + t.UTC().Truncate(time.Minute).Format(time.RFC3339)
			at[k] = append(at[k], i)
		}
	}
	byMembers := map[string]*group{}
	for k, idx := range at {
		if !worthSpreading(runs, idx) {
			continue
		}
		t, _ := time.Parse(time.RFC3339, k[strings.IndexByte(k, 0)+1:])
		id := membersKey(runs, idx)
		g, ok := byMembers[id]
		if !ok {
			g = &group{db: runs[idx[0]].db, members: membersOf(runs, idx), at: t}
			byMembers[id] = g
		}
		g.times++
		if t.Before(g.at) {
			g.at = t
		}
	}
	out := make([]*group, 0, len(byMembers))
	for _, g := range byMembers {
		out = append(out, g)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].db+out[i].at.String() < out[j].db+out[j].at.String() })
	return out
}

func worthSpreading(runs []fired, idx []int) bool {
	if len(idx) >= staggerMany {
		return true
	}
	var ms float64
	for _, i := range idx {
		ms += runs[i].ms
	}
	return len(idx) >= 2 && ms >= staggerLong
}

func membersKey(runs []fired, idx []int) string {
	names := make([]string, 0, len(idx))
	for _, i := range idx {
		names = append(names, runs[i].s.Project+"/"+runs[i].s.Name)
	}
	sort.Strings(names)
	return runs[idx[0]].db + "\x00" + strings.Join(names, "\x00")
}

// membersOf is the group's schedules in the order they would start: by
// project, then name, so the same group is always spread the same way.
func membersOf(runs []fired, idx []int) []fired {
	out := make([]fired, 0, len(idx))
	for _, i := range idx {
		out = append(out, runs[i])
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].s.Project+"/"+out[i].s.Name < out[j].s.Project+"/"+out[j].s.Name
	})
	return out
}

// moves is how far each member starts later: none for the first, and for each
// next the one before's expected time, rounded up, at least staggerGap.
func (g *group) moves() []Move {
	out := make([]Move, len(g.members))
	by := 0
	for i, f := range g.members {
		if i > 0 {
			prev := g.members[i-1].ms
			by += max(staggerGap, int(math.Ceil(prev/60_000)))
		}
		out[i] = Move{Schedule: f.s.Name, Title: f.s.Title, Cron: f.s.Cron,
			To: later(f.s.Cron, by), Timezone: f.s.Timezone, By: by}
	}
	return out
}

// later is cron started by minutes later, or "" when its minute and hour are
// not plain numbers or the move would cross midnight.
func later(cron string, by int) string {
	f := strings.Fields(cron)
	if len(f) != 5 {
		return ""
	}
	m, err1 := strconv.Atoi(f[0])
	h, err2 := strconv.Atoi(f[1])
	if err1 != nil || err2 != nil {
		return ""
	}
	m += by
	h, m = h+m/60, m%60
	if h >= 24 {
		return ""
	}
	f[0], f[1] = strconv.Itoa(m), strconv.Itoa(h)
	return strings.Join(f, " ")
}

func (g *group) total() float64 {
	var ms float64
	for _, f := range g.members {
		ms += f.ms
	}
	return ms
}

func (g *group) projects() int {
	seen := map[string]bool{}
	for _, f := range g.members {
		seen[f.s.Project] = true
	}
	return len(seen)
}

func plural(n int, one, many string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, one)
	}
	return fmt.Sprintf("%d %s", n, many)
}
