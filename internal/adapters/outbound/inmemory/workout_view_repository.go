package inmemory

import (
	"context"
	"fmt"
	"sync"
	"uuid"

	"github.com/Pengu1no/fitness/internal/training/application"
)

type WorkoutViewRepository struct {
	mu    sync.RWMutex
	views map[uuid.UUID]*application.WorkoutView
}

func NewWorkoutViewRepository() *WorkoutViewRepository {
	return &WorkoutViewRepository{
		views: make(map[uuid.UUID]*application.WorkoutView),
	}
}

func (r *WorkoutViewRepository) Get(ctx context.Context, id uuid.UUID) (*application.WorkoutView, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	view, ok := r.views[id]
	if !ok {
		return nil, fmt.Errorf("workout view %s not found", id.String())
	}

	return view, nil
}

func (r *WorkoutViewRepository) Save(ctx context.Context, view *application.WorkoutView) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.views[view.ID] = view

	return nil
}
