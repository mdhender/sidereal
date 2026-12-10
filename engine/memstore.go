package engine

import (
	"context"
	"fmt"

	"app/engine/model"
)

// MemoryStore is a Store that keeps each game's World in memory. It saves
// and returns copies, so a World loaded from it can be changed without
// changing the stored one. It is not safe for concurrent use.
type MemoryStore struct {
	worlds map[string]*model.World
}

// NewMemoryStore returns an empty MemoryStore.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{worlds: map[string]*model.World{}}
}

// IngestWorld saves a copy of w as the game's World.
func (s *MemoryStore) IngestWorld(_ context.Context, gameID string, w *model.World) error {
	s.worlds[gameID] = w.Clone()
	return nil
}

// LoadWorld returns a copy of the game's World.
func (s *MemoryStore) LoadWorld(_ context.Context, gameID string) (*model.World, error) {
	w, ok := s.worlds[gameID]
	if !ok {
		return nil, fmt.Errorf("engine: game %q has no world", gameID)
	}
	return w.Clone(), nil
}
