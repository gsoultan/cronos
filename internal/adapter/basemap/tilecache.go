// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// tileCache keeps the tiles most recently asked for, up to a number of bytes.

package basemap

import (
	"container/list"
	"sync"
)

// tileCache keeps the tiles most recently asked for, up to a number of bytes,
// and forgets the longest unasked first.
type tileCache struct {
	mu    sync.Mutex
	most  int
	size  int
	order *list.List
	at    map[string]*list.Element
}

type cached struct {
	key  string
	tile Tile
}

func newTileCache(most int) *tileCache {
	return &tileCache{most: most, order: list.New(), at: map[string]*list.Element{}}
}

func (c *tileCache) get(key string) (Tile, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.at[key]
	if !ok {
		return Tile{}, false
	}
	c.order.MoveToFront(e)
	return e.Value.(*cached).tile, true
}

func (c *tileCache) put(key string, t Tile) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.at[key]; ok || len(t.Body) > c.most {
		return
	}
	c.at[key] = c.order.PushFront(&cached{key: key, tile: t})
	c.size += len(t.Body)
	for c.size > c.most {
		last := c.order.Back()
		old := last.Value.(*cached)
		c.order.Remove(last)
		delete(c.at, old.key)
		c.size -= len(old.tile.Body)
	}
}
