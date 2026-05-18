package handlers

import (
	"Biblioteka/internal/middleware"
	"Biblioteka/internal/repositories"
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/gorilla/mux"
)

type UserHandler struct {
	userRepo  *repositories.UserRepository
	issueRepo *repositories.IssueRepository
}

func NewUserHandler(userRepo *repositories.UserRepository, issueRepo *repositories.IssueRepository) *UserHandler {
	return &UserHandler{
		userRepo:  userRepo,
		issueRepo: issueRepo,
	}
}

func (h *UserHandler) GetUserBooks(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID := vars["id"]

	// Проверяем права: пользователь может смотреть только свои книги
	requestUserID := r.Context().Value(middleware.UserIDKey)
	userRole := r.Context().Value(middleware.UserRoleKey)

	if requestUserID != userID && userRole != "admin" {
		http.Error(w, "Access denied", http.StatusForbidden)
		return
	}

	books, err := h.issueRepo.GetActiveIssuesByUser(userID)
	if err != nil {
		slog.Error("Failed to get user books", "error", err)
		http.Error(w, "Failed to get user books", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(books)

	slog.Info("User books retrieved", "user_id", userID, "count", len(books))
}
