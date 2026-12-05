package services

import (
	"context"

	"github.com/5ylviax/moldedbooks/internal/models"
)

type BookRepository interface {
	GetBooks(ctx context.Context) ([]models.Book, error)
}

type BookService struct {
	repo BookRepository
}

func NewBookService(repo BookRepository) *BookService {
	return &BookService{repo: repo}
}

func (s *BookService) GetBooks(ctx context.Context) ([]models.Book, error) {
	return s.repo.GetBooks(ctx)
}
