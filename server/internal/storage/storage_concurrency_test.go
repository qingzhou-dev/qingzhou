package storage

import (
	"path/filepath"
	"sync"
	"testing"

	"qingzhou/server/internal/model"
)

func TestUpdateWorldSerializesConcurrentMutations(t *testing.T) {
	store, err := NewStorage(filepath.Join(t.TempDir(), "qingzhou.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.db.Close()

	const updates = 40
	world := &model.World{
		ID:    "world-concurrent-test",
		Title: "Concurrent test",
		Player: model.PlayerState{
			Gold: 0,
		},
	}
	if err := store.SaveWorld(world); err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	errCh := make(chan error, updates)
	for i := 0; i < updates; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := store.UpdateWorld(world.ID, func(latest *model.World) (bool, error) {
				latest.Player.Gold++
				return true, nil
			})
			if err != nil {
				errCh <- err
			}
		}()
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Error(err)
	}

	final, err := store.GetWorld(world.ID)
	if err != nil {
		t.Fatal(err)
	}
	if final.Player.Gold != updates {
		t.Fatalf("gold=%d, want %d", final.Player.Gold, updates)
	}
}
