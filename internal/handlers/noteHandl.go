package handlers

import (
	"api_proj/internal/models"
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

type NoteService interface {
    GetAllSrv(ctx context.Context) ([]models.BodyNote, error)
    GetByIdSrv(ctx context.Context, id int) ([]models.BodyNote, error)
    AddSrv(ctx context.Context, note models.BodyNote) (error)
    DelByIdSrv(ctx context.Context, id int) (error)
    DelAllSrv(ctx context.Context) (error)
    UpdateSrv(ctx context.Context, note models.UpdateRequest, id int) (error)
}

type NoteHandler struct {
	srv NoteService
}

func NewNoteHandler(srv NoteService) *NoteHandler{
	return &NoteHandler{srv: srv}
}

func (h *NoteHandler) GetAll(w http.ResponseWriter, r *http.Request) {

	notes, err := h.srv.GetAllSrv(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(notes)
}

func (h *NoteHandler) GetById(w http.ResponseWriter, r *http.Request) {

	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	notes, err := h.srv.GetByIdSrv(r.Context(), id)
	if err != nil {
		if err.Error() == "index out of range" {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(notes)
}

func (h *NoteHandler) Add(w http.ResponseWriter, r *http.Request) {

	var content models.BodyNote

	if err := json.NewDecoder(r.Body).Decode(&content); err != nil {
    	http.Error(w, "invalid JSON", http.StatusBadRequest)
    	return
	}

	err := h.srv.AddSrv(r.Context(), content)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"status": "created"})
}

func (h *NoteHandler) DelAll(w http.ResponseWriter, r *http.Request) {

	err := h.srv.DelAllSrv(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "deleted"})
}

func (h *NoteHandler) DelById(w http.ResponseWriter, r *http.Request) {
	
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	err = h.srv.DelByIdSrv(r.Context(), id)

	if err != nil && strings.Contains(err.Error(), "not found") {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	} else if err != nil{
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "deleted"})
}

func (h *NoteHandler) Change(w http.ResponseWriter, r *http.Request) {
	
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	var content models.UpdateRequest

	if err := json.NewDecoder(r.Body).Decode(&content); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	err = h.srv.UpdateSrv(r.Context(), content, id)

	if err != nil && strings.Contains(err.Error(), "not found") {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	} else if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "changed"})
}