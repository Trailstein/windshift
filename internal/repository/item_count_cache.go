package repository

import (
	"context"
	"fmt"
	"reflect"
	"sync"
	"time"

	"windshift/internal/database"

	"golang.org/x/sync/singleflight"
)

// Item list totals are shared by the many authenticated readers of the same
// workspace. A short TTL absorbs the thundering herd caused by a page refresh
// while committed creates advance a warm total without extending its lifetime.
const (
	itemListCountCacheTTL         = 2 * time.Second
	itemListCountCacheLoadTimeout = 12 * time.Second
	// Entries are keyed per workspace, so the map only grows under workspace
	// churn. Sweep expired entries opportunistically and keep a hard bound even
	// when a burst of distinct workspaces arrives inside one TTL window.
	itemListCountCacheSweepInterval = time.Minute
	itemListCountCacheMaxEntries    = 4096
	itemListCountCacheSweepGrace    = itemListCountCacheLoadTimeout + 18*time.Second
)

// Each SQL load owns a distinct entry. An invalidation or eviction detaches
// it, so a stale result cannot overwrite a new entry for the same workspace.
type itemListCountCacheEntry struct {
	count    int
	loadedAt time.Time
}

var itemListCountCache = struct {
	sync.Mutex
	entries   map[string]*itemListCountCacheEntry
	lastSweep time.Time
}{
	entries: make(map[string]*itemListCountCacheEntry),
}

var itemListCountFlights singleflight.Group

type databaseInstance interface {
	InstanceID() uint64
}

func itemListCountCacheDBKey(db database.Database) string {
	if instance, ok := db.(databaseInstance); ok && instance.InstanceID() != 0 {
		return fmt.Sprintf("%T:%d", db, instance.InstanceID())
	}
	value := reflect.ValueOf(db)
	if value.IsValid() && value.Kind() == reflect.Pointer {
		return fmt.Sprintf("%T:%x", db, value.Pointer())
	}
	return fmt.Sprintf("%T", db)
}

func itemListCountCacheKey(db database.Database, workspaceID int) string {
	return fmt.Sprintf("%s:workspace:%d", itemListCountCacheDBKey(db), workspaceID)
}

func cachedItemListCount(ctx context.Context, db database.Database, workspaceID int, query string, args ...any) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	key := itemListCountCacheKey(db, workspaceID)
	load := func() (any, error) {
		itemListCountCache.Lock()
		now := time.Now()
		entry, ok := itemListCountCache.entries[key]
		if ok && now.Before(entry.loadedAt.Add(itemListCountCacheTTL)) {
			count := entry.count
			itemListCountCache.Unlock()
			return count, nil
		}
		sweepItemListCountCacheLocked(now)
		entry = &itemListCountCacheEntry{}
		itemListCountCache.entries[key] = entry
		itemListCountCache.Unlock()

		loadCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), itemListCountCacheLoadTimeout)
		defer cancel()
		var count int
		err := db.QueryRowReadContext(loadCtx, query, args...).Scan(&count)

		itemListCountCache.Lock()
		if itemListCountCache.entries[key] == entry {
			if err != nil {
				delete(itemListCountCache.entries, key)
			} else {
				entry.count = count
				entry.loadedAt = time.Now()
			}
		}
		itemListCountCache.Unlock()
		return count, err
	}

	result := itemListCountFlights.DoChan(key, load)
	select {
	case <-ctx.Done():
		return 0, ctx.Err()
	case response := <-result:
		if response.Err != nil {
			return 0, response.Err
		}
		count, ok := response.Val.(int)
		if !ok {
			return 0, fmt.Errorf("cached item list count has unexpected type %T", response.Val)
		}
		return count, nil
	}
}

// sweepItemListCountCacheLocked drops entries that have been expired for longer
// than a load can still be running, then evicts arbitrary entries if a burst
// pushed the map past its bound. Called with itemListCountCache held.
func sweepItemListCountCacheLocked(now time.Time) {
	if now.Sub(itemListCountCache.lastSweep) < itemListCountCacheSweepInterval &&
		len(itemListCountCache.entries) <= itemListCountCacheMaxEntries {
		return
	}
	itemListCountCache.lastSweep = now

	cutoff := now.Add(-itemListCountCacheSweepGrace - itemListCountCacheTTL)
	for key, entry := range itemListCountCache.entries {
		if !entry.loadedAt.IsZero() && entry.loadedAt.Before(cutoff) {
			delete(itemListCountCache.entries, key)
		}
	}
	// Still over the bound: a burst of distinct workspaces inside one TTL
	// window. Drop arbitrary entries; the next read re-resolves them.
	for key := range itemListCountCache.entries {
		if len(itemListCountCache.entries) <= itemListCountCacheMaxEntries {
			break
		}
		delete(itemListCountCache.entries, key)
	}
}

// updateItemListCountCache advances a snapshot known to predate a single insert.
// A load published during commit may already include that insert, so discard it.
// Other membership changes pass a zero time to force a reload.
func updateItemListCountCache(db database.Database, workspaceID int, createCommitStart time.Time) {
	if workspaceID <= 0 {
		return
	}
	key := itemListCountCacheKey(db, workspaceID)
	itemListCountCache.Lock()
	entry := itemListCountCache.entries[key]
	if entry != nil && !entry.loadedAt.IsZero() && entry.loadedAt.Before(createCommitStart) {
		entry.count++
	} else {
		delete(itemListCountCache.entries, key)
	}
	itemListCountFlights.Forget(key)
	itemListCountCache.Unlock()
}

// InvalidateItemListCountCache makes a committed item mutation immediately
// visible to the unfiltered workspace-list total cache.
func InvalidateItemListCountCache(db database.Database, workspaceID int) {
	updateItemListCountCache(db, workspaceID, time.Time{})
}
