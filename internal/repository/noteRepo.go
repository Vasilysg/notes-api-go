package repository

import (
	"api_proj/internal/models"
	"api_proj/internal/storage"
	"context"
	"fmt"
	"strconv"
	"sync"
)

type NoteStore interface {

	GetAll(ctx context.Context) ([]models.BodyNote, error)
	GetById(ctx context.Context, id int) (models.BodyNote, error)
	Create(ctx context.Context, text string) (error) 
	DeleteAll(ctx context.Context) (error)
	DeleteById(ctx context.Context, id int) (error)
	Update(ctx context.Context, text string, id int) (error)

}

type FileStore struct {
	Path string
	Mu sync.RWMutex
}

func (fl *FileStore) GetAll(ctx context.Context) ([]models.BodyNote, error) {
	
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	fl.Mu.RLock()
	defer fl.Mu.RUnlock()

	arr, error := storage.Load(fl.Path)

	if error != nil {
		return nil, error
	}
	
	return arr, nil
}

func (fl *FileStore) GetById(ctx context.Context, id int) (models.BodyNote, error) {
	
	select {
	case <-ctx.Done():
		return models.BodyNote{}, ctx.Err()
	default:
	}
	
	fl.Mu.RLock()
	defer fl.Mu.RUnlock()

	arr, error := storage.Load(fl.Path)

	if error != nil {
		return models.BodyNote{}, error
	}

	targetID := strconv.Itoa(id)

	for _, note := range arr {
		if note.ID == targetID {
			return note, nil
		}
	}

	return models.BodyNote{}, fmt.Errorf("note with id %d not found", id)
}

func (fl *FileStore) Create(ctx context.Context, text string) (error) {
	
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	
	fl.Mu.Lock()
	defer fl.Mu.Unlock()

	arr, error := storage.Load(fl.Path)
	if error != nil {
		return error
	}

	maxID := 0
	for _, n := range arr {
		id, _ := strconv.Atoi(n.ID)
		if id > maxID {
			maxID = id
		}
	}
	newNote := models.BodyNote{ID: strconv.Itoa(maxID + 1), Content: text}
	arr = append(arr, newNote)

	error = storage.Save(fl.Path, arr)
	if error != nil {
		return error
	}

	return nil
}

func (fl *FileStore) DeleteAll(ctx context.Context) (error) {
	
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	
	fl.Mu.Lock()
	defer fl.Mu.Unlock()

	arr := []models.BodyNote{}

	error := storage.Save(fl.Path, arr)
	if error != nil {
		return error
	}
	return nil
}

func (fl *FileStore) DeleteById(ctx context.Context, id int) (error) {
	
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	
	fl.Mu.Lock()
	defer fl.Mu.Unlock()

	arr, error := storage.Load(fl.Path)
	if error != nil {
		return error
	}

	targetID := strconv.Itoa(id)
	found := false

	for i, note := range arr {
		if note.ID == targetID {
			
			arr = storage.Del(i, arr)
			found = true
			break
		}
	}

	if found == false {
		return fmt.Errorf("note with id %d not found", id)
	}

	error = storage.Save(fl.Path, arr)
	if error != nil {
		return error
	}
	return nil
}

func (fl *FileStore) Update(ctx context.Context, text string, id int) (error) {
	
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	fl.Mu.Lock()
	defer fl.Mu.Unlock()

	arr, error := storage.Load(fl.Path)
	if error != nil {
		return error
	}

	targetID := strconv.Itoa(id)
	found := false

	for i, note := range arr {
		if note.ID == targetID {
			arr = storage.Edit(arr, text, i)
			found = true
			break
		}
	}

	if found == false {
		return fmt.Errorf("note with id %d not found", id)
	}

	error = storage.Save(fl.Path, arr)
	if error != nil {
		return error
	}
	return nil	
}
