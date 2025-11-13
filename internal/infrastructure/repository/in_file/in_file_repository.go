package infile

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"status-service/internal/domain/entities"
	"sync"
)

type FileRepository struct {
	path string
	mu   sync.RWMutex
}

func NewFileRepository(path string) *FileRepository {
	return &FileRepository{
		path: path,
	}
}

func (r *FileRepository) Create(ctx context.Context, attrs []entities.LinkAttrs, ents *[]entities.Link) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	data, err := os.ReadFile(r.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			data = nil
		} else {
			return 0, err
		}
	}

	storage := make(map[int][]entities.Link)
	if len(data) > 0 {
		if err = json.Unmarshal(data, &storage); err != nil {
			return 0, err
		}
	}
	entryNumber := 1

	for range storage {
		entryNumber++
	}

	var entry []entities.Link
	for _, link := range attrs {
		entry = append(entry, entities.Link{Address: link.Address, Status: link.Status})
	}

	storage[entryNumber] = append([]entities.Link{}, entry...)

	bytes, err := json.Marshal(storage)
	if err != nil {
		return 0, err
	}
	err = os.WriteFile(r.path, bytes, 0o644)
	if err != nil {
		return 0, err
	}

	*ents = entry

	return entryNumber, nil
}

func (r *FileRepository) Get(ctx context.Context, entryNumber int) ([]entities.Link, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()
	data, err := os.ReadFile(r.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		} else {
			return nil, err
		}
	}

	storage := make(map[int][]entities.Link)
	if err = json.Unmarshal(data, &storage); err != nil {
		return nil, err
	}

	list, ok := storage[entryNumber]
	if !ok {
		return nil, nil
	}
	return list, nil
}
