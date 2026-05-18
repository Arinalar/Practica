package repositories

import (
	"Biblioteka/internal/models"
	"database/sql"
	"fmt"
	"time"
)

type IssueRepository struct {
	db *sql.DB
}

func NewIssueRepository(db *sql.DB) *IssueRepository {
	return &IssueRepository{db: db}
}

func (r *IssueRepository) Create(issue *models.Issue) error {
	query := `
        INSERT INTO issues (book_id, user_id, issue_date, due_date)
        VALUES (?, ?, ?, ?)
    `
	result, err := r.db.Exec(query, issue.BookID, issue.UserID, issue.IssueDate, issue.DueDate)
	if err != nil {
		return fmt.Errorf("failed to create issue: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	issue.ID = int(id)
	return nil
}

func (r *IssueRepository) GetActiveIssueByBook(bookID string) (*models.Issue, error) {
	query := "SELECT id, book_id, user_id, issue_date, due_date, return_date FROM issues WHERE book_id = ? AND return_date IS NULL"
	var issue models.Issue
	err := r.db.QueryRow(query, bookID).Scan(&issue.ID, &issue.BookID, &issue.UserID, &issue.IssueDate, &issue.DueDate, &issue.ReturnDate)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get active issue: %w", err)
	}
	return &issue, nil
}

func (r *IssueRepository) GetActiveIssuesByUser(userID string) ([]models.BookWithDueDate, error) {
	query := `
        SELECT b.id, b.title, b.author, b.isbn, b.year, b.status, b.created_at, b.updated_at, i.due_date
        FROM books b
        JOIN issues i ON b.id = i.book_id
        WHERE i.user_id = ? AND i.return_date IS NULL
    `
	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user issues: %w", err)
	}
	defer rows.Close()

	var books []models.BookWithDueDate
	for rows.Next() {
		var book models.BookWithDueDate
		err := rows.Scan(&book.ID, &book.Title, &book.Author, &book.ISBN, &book.Year, &book.Status, &book.CreatedAt, &book.UpdatedAt, &book.DueDate)
		if err != nil {
			return nil, fmt.Errorf("failed to scan book: %w", err)
		}
		books = append(books, book)
	}

	return books, nil
}

func (r *IssueRepository) ReturnBook(issueID int) error {
	query := "UPDATE issues SET return_date = ? WHERE id = ?"
	_, err := r.db.Exec(query, time.Now(), issueID)
	return err
}
