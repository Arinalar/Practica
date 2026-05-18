package repositories

import (
	"Biblioteka/internal/models"
	"database/sql"
	"fmt"
	"time"
)

type BookRepository struct {
	db *sql.DB
}

func NewBookRepository(db *sql.DB) *BookRepository {
	return &BookRepository{db: db}
}

func (r *BookRepository) Create(book *models.Book) error {
	query := `
        INSERT INTO books (id, title, author, isbn, year, status, created_at, updated_at)
        VALUES (?, ?, ?, ?, ?, ?, ?, ?)
    `
	now := time.Now()
	_, err := r.db.Exec(query, book.ID, book.Title, book.Author, book.ISBN, book.Year, book.Status, now, now)
	if err != nil {
		return fmt.Errorf("failed to create book: %w", err)
	}
	return nil
}

func (r *BookRepository) GetAll(limit, offset int, author, status string) ([]models.Book, error) {
	query := "SELECT id, title, author, isbn, year, status, created_at, updated_at FROM books WHERE 1=1"
	args := []interface{}{}

	if author != "" {
		query += " AND author = ?"
		args = append(args, author)
	}
	if status != "" {
		query += " AND status = ?"
		args = append(args, status)
	}

	query += " ORDER BY created_at DESC LIMIT ? OFFSET ?"
	args = append(args, limit, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query books: %w", err)
	}
	defer rows.Close()

	var books []models.Book
	for rows.Next() {
		var book models.Book
		err := rows.Scan(&book.ID, &book.Title, &book.Author, &book.ISBN, &book.Year, &book.Status, &book.CreatedAt, &book.UpdatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan book: %w", err)
		}
		books = append(books, book)
	}

	return books, nil
}

func (r *BookRepository) GetByID(id string) (*models.Book, error) {
	query := "SELECT id, title, author, isbn, year, status, created_at, updated_at FROM books WHERE id = ?"
	var book models.Book
	err := r.db.QueryRow(query, id).Scan(&book.ID, &book.Title, &book.Author, &book.ISBN, &book.Year, &book.Status, &book.CreatedAt, &book.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get book: %w", err)
	}
	return &book, nil
}

func (r *BookRepository) Update(book *models.Book) error {
	query := `
        UPDATE books 
        SET title = ?, author = ?, isbn = ?, year = ?, status = ?, updated_at = ?
        WHERE id = ?
    `
	_, err := r.db.Exec(query, book.Title, book.Author, book.ISBN, book.Year, book.Status, time.Now(), book.ID)
	if err != nil {
		return fmt.Errorf("failed to update book: %w", err)
	}
	return nil
}

func (r *BookRepository) UpdateStatus(id, status string) error {
	query := "UPDATE books SET status = ?, updated_at = ? WHERE id = ?"
	_, err := r.db.Exec(query, status, time.Now(), id)
	return err
}
