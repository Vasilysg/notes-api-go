package service

import (
	"api_proj/internal/models"
	"context"
	"errors"
	"testing"
)

type mockStore struct {
	GetAllError error
	GetError error
	CreateError error
	DeleteAllError error
	DeleteError error
	UpdateError error
	
	getByIdResult models.BodyNote
	getResult []models.BodyNote

	text string
	id int
}

func (m *mockStore) GetAll(ctx context.Context) ([]models.BodyNote, error) {
	return m.getResult, m.GetAllError
}

func (m *mockStore) GetById(ctx context.Context, id int) (models.BodyNote, error) {
	m.id = id
	return m.getByIdResult, m.GetError
}

func (m *mockStore) Create(ctx context.Context, text string) (error) {
	m.text = text
	return m.CreateError
}

func (m *mockStore) DeleteAll(ctx context.Context) (error) {
	return m.DeleteAllError
}

func (m *mockStore) DeleteById(ctx context.Context, id int) (error) {
	m.id = id
	return m.DeleteError
}

func (m *mockStore) Update(ctx context.Context, text string, id int) (error) {
	m.text = text
	m.id = id
	return m.UpdateError
}

func TestGetAllSrv(t *testing.T) {
	mock := &mockStore{
		getResult: []models.BodyNote{{ID: "1", Content: "first"}, {ID: "2", Content: "second"}},
		GetAllError: nil,
	}

	svc := NewNoteService(mock)

	result, err := svc.GetAllSrv(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(result) != 2 {
		t.Errorf("expected 2 notes, got %d", len(result))
	}

}

func TestGetByIdSrv(t *testing.T) {
	tests := []struct {
		name string
		id int
		Err error
		wantErr bool
	}{
		{name: "with out err", id: 1, Err: nil, wantErr: false},
		{name: "with err", id: 1, Err: errors.New("err with db"), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &mockStore{
				GetError: tt.Err,
				getByIdResult: models.BodyNote{ID: "1", Content: "test"},
			}
			svc := NewNoteService(mock)

			result, err := svc.GetByIdSrv(context.Background(), tt.id)

			if (err != nil) != tt.wantErr {
				t.Errorf("error = %v, wantErr = %v", err, tt.wantErr)
			}

			if !tt.wantErr {
                if len(result) != 1 {
                    t.Fatalf("expected 1 note, got %d", len(result))
                }
                if result[0].ID != mock.getByIdResult.ID || result[0].Content != mock.getByIdResult.Content {
                    t.Errorf("got %+v, want %+v", result[0], mock.getByIdResult)
                }
                
                if mock.id != tt.id {
                    t.Errorf("GetById called with id %d, want %d", mock.id, tt.id)
                }
            }
		})
	}
}

func TestAddSrv(t *testing.T) {
	tests := []struct{
		name string
		note string
		Err error
		wantErr bool
	}{ 
		{ name: "with out Err", note: "first", Err: nil, wantErr: false},
		{ name: "with Err", note: "second", Err: errors.New("err with db"), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &mockStore{CreateError: tt.Err}
			svc := NewNoteService(mock)

			note := models.BodyNote{Content: tt.note}
			err := svc.AddSrv(context.Background(), note)
			
			if (err != nil) != tt.wantErr {
				t.Errorf("error = %v, wantErr = %v", err, tt.wantErr)
			}
			if mock.text != tt.note {
				t.Errorf("create called with %q, want %q", mock.text, tt.note)
			}
		})
	}
}

func TestDelAllSrv(t *testing.T) {
	mock := &mockStore{
		DeleteAllError: nil,
	}

	svc := NewNoteService(mock)

	err := svc.DelAllSrv(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestDelByIdSrv(t *testing.T) {
	tests := []struct {
		name string
		id int
		Err error
		wantErr bool
	}{
		{name: "with out err", id: 1, Err: nil, wantErr: false},
		{name: "with err", id: 1, Err: errors.New("err with db"), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &mockStore{
				DeleteError: tt.Err,
			}
			svc := NewNoteService(mock)

			err := svc.DelByIdSrv(context.Background(), tt.id)

			if (err != nil) != tt.wantErr {
				t.Errorf("error = %v, wantErr = %v", err, tt.wantErr)
			}

			if mock.id != tt.id {
                t.Errorf("GetById called with id %d, want %d", mock.id, tt.id)
            }
		})
	}
}

func TestUpdateSrv(t *testing.T) {
	tests := []struct {
		name string
		id int
		text string
		Err error
		wantErr bool
	}{
		{name: "with out err", id: 1, text: "content", Err: nil, wantErr: false},
		{name: "with err", id: 1, text: "content", Err: errors.New("err with db"), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &mockStore{
				UpdateError: tt.Err,
			}
			svc := NewNoteService(mock)

			note := models.UpdateRequest{Content: tt.text}
			err := svc.UpdateSrv(context.Background(), note, tt.id)

			if (err != nil) != tt.wantErr {
				t.Errorf("error = %v, wantErr = %v", err, tt.wantErr)
			}

			if !tt.wantErr {
                if mock.text != tt.text {
                    t.Errorf("update called with text %q, want %q", mock.text, tt.text)
                }
                if mock.id != tt.id {
                    t.Errorf("update called with id %d, want %d", mock.id, tt.id)
                }
            }
		})
	}
}