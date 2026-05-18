package handlers

import (
	"Biblioteka/internal/models"
	"Biblioteka/internal/repositories"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"
)

type IssueHandler struct {
	bookRepo  *repositories.BookRepository
	userRepo  *repositories.UserRepository
	issueRepo *repositories.IssueRepository
}

func NewIssueHandler(bookRepo *repositories.BookRepository, userRepo *repositories.UserRepository, issueRepo *repositories.IssueRepository) *IssueHandler {
	return &IssueHandler{
		bookRepo:  bookRepo,
		userRepo:  userRepo,
		issueRepo: issueRepo,
	}
}

func (h *IssueHandler) IssueBook(w http.ResponseWriter, r *http.Request) {
	var req models.IssueBookRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		slog.Error("Failed to decode request", "error", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Проверяем существование книги
	book, err := h.bookRepo.GetByID(req.BookID)
	if err != nil {
		slog.Error("Failed to get book", "error", err)
		http.Error(w, "Failed to get book", http.StatusInternalServerError)
		return
	}

	if book == nil {
		http.Error(w, "Book not found", http.StatusNotFound)
		return
	}

	// Проверяем, что книга доступна
	if book.Status != "Available" {
		http.Error(w, "Book is not available", http.StatusConflict)
		return
	}

	// Проверяем существование пользователя
	user, err := h.userRepo.GetByID(req.UserID)
	if err != nil {
		slog.Error("Failed to get user", "error", err)
		http.Error(w, "Failed to get user", http.StatusInternalServerError)
		return
	}

	if user == nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	// Создаем запись о выдаче
	issue := &models.Issue{
		BookID:    req.BookID,
		UserID:    req.UserID,
		IssueDate: time.Now(),
		DueDate:   time.Now().AddDate(0, 0, 14), // +14 дней
	}

	if err := h.issueRepo.Create(issue); err != nil {
		slog.Error("Failed to create issue", "error", err)
		http.Error(w, "Failed to create issue", http.StatusInternalServerError)
		return
	}

	// Обновляем статус книги
	if err := h.bookRepo.UpdateStatus(req.BookID, "Issued"); err != nil {
		slog.Error("Failed to update book status", "error", err)
		http.Error(w, "Failed to update book status", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(issue)

	slog.Info("Book issued", "book_id", req.BookID, "user_id", req.UserID, "due_date", issue.DueDate)
}

func (h *IssueHandler) ReturnBook(w http.ResponseWriter, r *http.Request) {
	var req models.ReturnBookRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		slog.Error("Failed to decode request", "error", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Находим активную выдачу
	issue, err := h.issueRepo.GetActiveIssueByBook(req.BookID)
	if err != nil {
		slog.Error("Failed to get active issue", "error", err)
		http.Error(w, "Failed to get active issue", http.StatusInternalServerError)
		return
	}

	if issue == nil {
		http.Error(w, "No active issue found for this book", http.StatusNotFound)
		return
	}

	// Возвращаем книгу
	if err := h.issueRepo.ReturnBook(issue.ID); err != nil {
		slog.Error("Failed to return book", "error", err)
		http.Error(w, "Failed to return book", http.StatusInternalServerError)
		return
	}

	// Обновляем статус книги
	if err := h.bookRepo.UpdateStatus(req.BookID, "Available"); err != nil {
		slog.Error("Failed to update book status", "error", err)
		http.Error(w, "Failed to update book status", http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"message":     "Book returned successfully",
		"book_id":     req.BookID,
		"return_date": time.Now(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)

	slog.Info("Book returned", "book_id", req.BookID, "issue_id", issue.ID)
}
