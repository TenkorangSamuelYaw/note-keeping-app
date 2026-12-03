package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"notes-api/internal/model"
	"notes-api/internal/repository"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type NoteHandler struct {
	repo *repository.NoteRepository
}

func NewNoteHandler (repo *repository.NoteRepository) *NoteHandler {
	return &NoteHandler{
		repo: repo,
	}
}

func (h * NoteHandler) CreateNote(w http.ResponseWriter, r *http.Request) {
	var note model.Note
	err := json.NewDecoder(r.Body).Decode(&note)
	if err != nil {
		http.Error(w, "Invalid JSON payload", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10 * time.Second)
	defer cancel()

	err = h.repo.CreateNote(ctx, &note)
	if err != nil {
		http.Error(w, "Failed to save note", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(note) // Return the created note as JSON response
	
}

func (h *NoteHandler) GetNotes(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10 * time.Second)
	defer cancel()

	notes, err := h.repo.GetAllNotes(ctx)
	if err != nil {
		http.Error(w, "Failed to retrieve notes", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-type", "application/json")
	json.NewEncoder(w).Encode(notes) // Return the list of notes as JSON response

}

func (h *NoteHandler) GetNoteByID(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3 * time.Second)
	defer cancel()

	// Extract the note ID from the URL path
	id := r.URL.Path[len("/notes/"):] // Assuming the URL path is in the format /notes/{id}
	fmt.Printf("Note ID: %s", id)
	fmt.Println()
	fmt.Printf("Request URL: %s", r.URL.Path)
	fmt.Println()

	note, err := h.repo.GetNoteByID(ctx, id)
	if err != nil {
		if err == repository.ErrorNoteNotFound {
			http.Error(w, "Note not found", http.StatusNotFound)
		} else {
			http.Error(w, "Failed to retrieve note", http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-type", "application/json")
	json.NewEncoder(w).Encode(note) // Return the retrieved note as JSON response
}

func (h *NoteHandler) DeleteNote(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3 * time.Second)
	defer cancel()

	id := r.URL.Path[len("/notes/"):]
	err := h.repo.DeleteNote(ctx, id)
	if err != nil {
		if err == repository.ErrorNoteNotFound {
			http.Error(w, "Note not found", http.StatusNotFound)
		} else {
			http.Error(w, "Failed to delete note", http.StatusInternalServerError)
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *NoteHandler) UpdateNote(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3 * time.Second)
	defer cancel()

	var note model.Note
	err := json.NewDecoder(r.Body).Decode(&note)
	if err != nil {
		http.Error(w, "Invalid JSON payload", http.StatusBadRequest)
		return
	}

	id := r.URL.Path[len("/notes/"):]
	note.ID, err = bson.ObjectIDFromHex(id)
	if err != nil {
		http.Error(w, "Invalid note ID", http.StatusBadRequest)
		return
	}

	err = h.repo.UpdateNote(ctx, &note)
	if err != nil {
		if err == repository.ErrorNoteNotFound {
			http.Error(w, "Note not found", http.StatusNotFound)
		} else {
			http.Error(w, "Failed to update note", http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-type", "application/json")
	json.NewEncoder(w).Encode(note) // Return the updated note as JSON response
}