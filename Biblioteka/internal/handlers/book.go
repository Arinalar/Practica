package handlers

import (
	"Biblioteka/internal/models"
	"Biblioteka/internal/repositories"
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

type BookHandler struct {
	bookRepo *repositories.BookRepository
}

func NewBookHandler(bookRepo *repositories.BookRepository) *BookHandler {
	return &BookHandler{
		bookRepo: bookRepo,
	}
}

func (h *BookHandler) CreateBook(w http.ResponseWriter, r *http.Request) {
	var req models.CreateBookRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		slog.Error("Failed to decode book", "error", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Валидация
	if req.Title == "" || req.Author == "" || req.ISBN == "" || req.Year <= 0 {
		http.Error(w, "Title, author, ISBN and valid year are required", http.StatusBadRequest)
		return
	}

	book := &models.Book{
		ID:     uuid.New().String(),
		Title:  req.Title,
		Author: req.Author,
		ISBN:   req.ISBN,
		Year:   req.Year,
		Status: "Available",
	}

	if err := h.bookRepo.Create(book); err != nil {
		slog.Error("Failed to create book", "error", err)
		http.Error(w, "Failed to create book", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(book)

	slog.Info("Book created", "id", book.ID, "title", book.Title)
}

func (h *BookHandler) GetBooks(w http.ResponseWriter, r *http.Request) {
	// Пагинация
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	offset := (page - 1) * limit

	author := r.URL.Query().Get("author")
	status := r.URL.Query().Get("status")

	books, err := h.bookRepo.GetAll(limit, offset, author, status)
	if err != nil {
		slog.Error("Failed to get books", "error", err)
		http.Error(w, "Failed to get books", http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"page":  page,
		"limit": limit,
		"total": len(books),
		"books": books,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)

	slog.Info("Books retrieved", "page", page, "limit", limit, "count", len(books))
}

func (h *BookHandler) GetBookByID(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	book, err := h.bookRepo.GetByID(id)
	if err != nil {
		slog.Error("Failed to get book", "error", err)
		http.Error(w, "Failed to get book", http.StatusInternalServerError)
		return
	}

	if book == nil {
		http.Error(w, "Book not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(book)
}

func (h *BookHandler) UpdateBook(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	var req models.UpdateBookRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		slog.Error("Failed to decode book", "error", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	existing, err := h.bookRepo.GetByID(id)
	if err != nil {
		slog.Error("Failed to get book", "error", err)
		http.Error(w, "Failed to get book", http.StatusInternalServerError)
		return
	}

	if existing == nil {
		http.Error(w, "Book not found", http.StatusNotFound)
		return
	}

	// Обновляем только переданные поля
	if req.Title != "" {
		existing.Title = req.Title
	}
	if req.Author != "" {
		existing.Author = req.Author
	}
	if req.ISBN != "" {
		existing.ISBN = req.ISBN
	}
	if req.Year > 0 {
		existing.Year = req.Year
	}

	if err := h.bookRepo.Update(existing); err != nil {
		slog.Error("Failed to update book", "error", err)
		http.Error(w, "Failed to update book", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(existing)

	slog.Info("Book updated", "id", id)
}
