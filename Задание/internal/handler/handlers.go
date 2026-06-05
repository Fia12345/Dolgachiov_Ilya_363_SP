package handler

import (
 "library-api/internal/repository"
 "net/http"
)

type Handler struct {
 Repo *repository.Repo
}

func (h *Handler) CreateBook(w http.ResponseWriter, r *http.Request) {

 h.Repo.AddBook("Test Book", "Author", "ISBN", 2026)
 w.WriteHeader(http.StatusCreated)
}