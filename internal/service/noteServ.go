package service

import (
	"api_proj/internal/models"
	"api_proj/internal/repository"
	"context"
)

type NoteService struct {
	store repository.NoteStore
}

func NewNoteService(store repository.NoteStore) *NoteService {
	return &NoteService{store: store}
}

func (s NoteService) GetAllSrv(ctx context.Context) ([]models.BodyNote, error) {
	arr, error := s.store.GetAll(ctx)

	if error != nil {
		return nil, error
	}
	
	return arr, nil
}

func (s NoteService) GetByIdSrv(ctx context.Context, id int) ([]models.BodyNote, error) {

	el , error := s.store.GetById(ctx, id)

	if error != nil {
		return nil, error
	}

	return []models.BodyNote{el}, nil
}

func (s NoteService) AddSrv(ctx context.Context, content models.BodyNote) (error) {
	
	if error := s.store.Create(ctx, content.Content); error != nil {
		return error
	} else {
		return nil
	}
}

func (s NoteService) DelAllSrv(ctx context.Context) (error) {

	return s.store.DeleteAll(ctx)

}

func (s NoteService) DelByIdSrv(ctx context.Context, id int) (error) {

	return s.store.DeleteById(ctx, id)
}

func (s NoteService) UpdateSrv(ctx context.Context, content models.UpdateRequest, id int) (error) {

	return s.store.Update(ctx, content.Content, id)
}
