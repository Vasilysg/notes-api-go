package handlers

import (
	"api_proj/internal/models"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type mockService struct {
	name string
	id string

	getAllError error
	getAllCalled bool
	getAllResult []models.BodyNote

	getByIdError error
	getByIdCalled bool
	getByIdResult []models.BodyNote

	createError error
	createCalled bool
	createResult []models.BodyNote

	deleteAllError error
	deleteAllCalled bool

	deleteByIdError error
	deleteByIdCalled bool

	updateError error
	updateCalled bool

}

func (m *mockService) GetAllSrv(ctx context.Context) ([]models.BodyNote, error) {
	m.getAllCalled = true
	return m.getAllResult, m.getAllError
}

func (m *mockService) GetByIdSrv(ctx context.Context, id int) ([]models.BodyNote, error) {
	m.getByIdCalled = true
	return m.getByIdResult, m.getByIdError
}

func (m *mockService) AddSrv(ctx context.Context, content models.BodyNote) (error) {
	m.createCalled = true
	return m.createError
}

func (m *mockService) DelAllSrv(ctx context.Context) (error) {
	m.deleteAllCalled = true
	return m.deleteAllError
}

func (m *mockService) DelByIdSrv(ctx context.Context, id int) (error) {
	m.deleteByIdCalled = true
	return m.deleteByIdError
}

func (m *mockService) UpdateSrv(ctx context.Context, content models.UpdateRequest, id int) (error) {
	m.updateCalled = true
	return m.updateError
}

func TestGetAll(t *testing.T) {
	mockSVC := &mockService{
		getAllError: nil,
		getAllResult: []models.BodyNote{
			{ID: "1", Content: "note1"},
			{ID: "2", Content: "note2"},
		},
	}

	handler := NewNoteHandler(mockSVC)

	req := httptest.NewRequest(http.MethodGet, "/notes", nil)
	rr := httptest.NewRecorder()

	handler.GetAll(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rr.Code)
	}

	expectedBody := `[{"id":"1","content":"note1"},{"id":"2","content":"note2"}]`
	if strings.TrimSpace(rr.Body.String()) != expectedBody {
		t.Errorf("body = %q, want %q", rr.Body.String(), expectedBody)
	}

	if !mockSVC.getAllCalled {
		t.Errorf("GetAll was not called on service")
	}
}

func TestGetById(t *testing.T) {
	tests := []struct {
		name string
		id string
		mockServiceErr error
		mockServiceNote []models.BodyNote

		wantStatus int
		wantBodySubstr string
	} {
		{
			name: "success",
			id: "1",
			mockServiceErr: nil,
			mockServiceNote: []models.BodyNote{{ID: "1", Content: "note1"}},
			wantStatus: http.StatusOK,
			wantBodySubstr: `[{"id":"1","content":"note1"}]`,
		},
		{
			name: "not found",
			id: "999",
			mockServiceErr: errors.New("index out of range"),
			wantStatus: http.StatusNotFound,
			wantBodySubstr: "index out of range",
		},
		{
			name: "internal error",
			id: "1",
			mockServiceErr: errors.New("internal server error"),
			wantStatus: http.StatusInternalServerError,
			wantBodySubstr: "internal server error",
		},
	}

	for _, tt := range tests{
		t.Run(tt.name, func (t *testing.T)  {
			mockSVC := &mockService{
			getByIdError: tt.mockServiceErr,
			getByIdResult: tt.mockServiceNote,
		}

		handler := NewNoteHandler(mockSVC)

		req := httptest.NewRequest(http.MethodGet, "/notes/1", nil)
		rr := httptest.NewRecorder()

		req.SetPathValue("id",tt.id)

		handler.GetById(rr, req)

		if rr.Code != tt.wantStatus {
			t.Errorf("expected %d, got %d", tt.wantStatus, rr.Code)
		}

		if strings.TrimSpace(rr.Body.String()) != tt.wantBodySubstr {
			t.Errorf("got body = %v, want %v ", rr.Body.String(), tt.wantBodySubstr)
		}

		})
	}
}

func TestAdd(t *testing.T) {
	tests := []struct {
		name string
		id string
		mockService error
		mockServiceNote []models.BodyNote

		wantStatus int
		wantBodySubstr string 
	} {
		{
			name: "success", 
			id: "1", 
			mockService: nil,
			mockServiceNote: []models.BodyNote{{ID: "1", Content: "note1"}},
			wantStatus: http.StatusCreated,
			wantBodySubstr: `{"status":"created"}`,
		},
		{
			name: "err",
			id: "1",
			mockService: errors.New("internal server error"),
			wantStatus: http.StatusInternalServerError,
			wantBodySubstr: `internal server error`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockSvc := &mockService{
				createError: tt.mockService,
				createResult: tt.mockServiceNote,
			}

			handler := NewNoteHandler(mockSvc)

			str := `{"content":"Buy bread"}`
			reader := strings.NewReader(str)

			req := httptest.NewRequest(http.MethodPost, "/notes", reader)
			rr := httptest.NewRecorder()

			req.Header.Set("Content-Type", "application/json")

			handler.Add(rr, req)

			if rr.Code != tt.wantStatus {
				t.Errorf("expected %d, got %d", tt.wantStatus, rr.Code)
			}

			if strings.TrimSpace(rr.Body.String()) != tt.wantBodySubstr {
				t.Errorf("got body %v, want %v", rr.Body.String(), tt.wantBodySubstr)
			}

			if !mockSvc.createCalled {
				t.Error("func not called")
			}
		})
	}
}

func TestDelAll(t *testing.T) {
	tests := []struct {
		name string
		mockServiceErr error

		wantStatus int
		wantBodySubstr string
	} {
		{
			name: "success",
			mockServiceErr: nil,
			wantStatus: http.StatusOK,
			wantBodySubstr: `{"status":"deleted"}`,
		},
		{
			name: "err",
			mockServiceErr: errors.New("internal server error"),
			wantStatus: http.StatusInternalServerError,
			wantBodySubstr: `internal server error`,
		},
	} 

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockSvc := &mockService {
			deleteAllError: tt.mockServiceErr,
		}

		handler := NewNoteHandler(mockSvc)

		req := httptest.NewRequest(http.MethodDelete, "/notes", nil)
		rr := httptest.NewRecorder()

		handler.DelAll(rr, req)

		if rr.Code != tt.wantStatus {
			t.Errorf("expected %d, got %d", tt.wantStatus, rr.Code)
		}

		if strings.TrimSpace(rr.Body.String()) != tt.wantBodySubstr {
			t.Errorf("want body %v, got %v", rr.Body.String(), tt.wantBodySubstr)
		}

		if mockSvc.deleteAllCalled != true {
			t.Error("func deleteAll doesn`t called")
		}
		})
	}
}

func TestDelById(t *testing.T) {
	tests := []struct {
		name string
		id string
		mockServiceErr error

		wantStatus int
		wantBodySubstr string
	}{
		{
			name: "success",
			id: "1",
			mockServiceErr: nil,
			wantStatus: http.StatusOK,
			wantBodySubstr: `{"status":"deleted"}`,
		},
		{
			name: "not found",
			id: "999",
			mockServiceErr: errors.New("not found"),
			wantStatus: http.StatusNotFound,
			wantBodySubstr: "not found",
		},
		{
			name: "internal error",
			id: "1",
			mockServiceErr: errors.New("internal server error"),
			wantStatus: http.StatusInternalServerError,
			wantBodySubstr: "internal server error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockSVC := &mockService{
				deleteByIdError: tt.mockServiceErr,
			}

			handler := NewNoteHandler(mockSVC)
			
			req := httptest.NewRequest(http.MethodDelete, "/notes/{id}", nil)
			rr := httptest.NewRecorder()

			req.SetPathValue("id", tt.id)

			handler.DelById(rr, req)

			if rr.Code != tt.wantStatus {
				t.Errorf("expected %d, got %d", tt.wantStatus, rr.Code)
			}

			if strings.TrimSpace(rr.Body.String()) != tt.wantBodySubstr {
				t.Errorf("got body = %v, want %v ", rr.Body.String(), tt.wantBodySubstr)
			}

			if !mockSVC.deleteByIdCalled {
				t.Error("func not called")
			}

		})
	}
}

func TestUpdate(t *testing.T) {
	tests := []struct {
		name string
		id string 
		mockServiceErr error
		mockServiceNote models.UpdateRequest

		wantStatus int
		wantBodySubstr string
	} {
		{
			name: "success",
			id: "1",
			mockServiceErr: nil,
			mockServiceNote: models.UpdateRequest{Content: "pipu"},
			wantStatus: http.StatusOK,
			wantBodySubstr: `{"status":"changed"}`,
		},
		{
			name: "not found",
			id: "999",
			mockServiceErr: errors.New("not found"),
			wantStatus: http.StatusNotFound,
			wantBodySubstr: "not found",
		},
		{
			name: "internal error",
			id: "1",
			mockServiceErr: errors.New("internal server error"),
			wantStatus: http.StatusInternalServerError,
			wantBodySubstr: "internal server error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockSVC := &mockService{
				updateError: tt.mockServiceErr,
			}

			handler := NewNoteHandler(mockSVC)

			str := `{"content":"Buy bread"}`
			reader := strings.NewReader(str)
				
			req := httptest.NewRequest(http.MethodPost, "/notes/{id}", reader)
			rr := httptest.NewRecorder()

			req.SetPathValue("id", tt.id)

			req.Header.Set("Content-Type", "application/json")

			handler.Change(rr, req)

			if rr.Code != tt.wantStatus {
				t.Errorf("expected %d, got %d", tt.wantStatus, rr.Code)
			}

			if strings.TrimSpace(rr.Body.String()) != tt.wantBodySubstr {
				t.Errorf("got body = %v, want %v ", rr.Body.String(), tt.wantBodySubstr)
			}

			if !mockSVC.updateCalled {
				t.Error("func not called")
			}

		})
	}
}