package book

import (
	"context"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"go-grafana-prometheus/internal/metric"

	"go-grafana-prometheus/internal/author"
	"go-grafana-prometheus/internal/book/dto"
	internalError "go-grafana-prometheus/internal/error"
	"go-grafana-prometheus/internal/model"
)

//go:generate mockgen -destination=../mocks/mock_book_service.go -package=mocks go-boilerplate-rest-api-chi/internal/book BookService
type BookService interface {
	CreateBook(ctx context.Context, req *dto.CreateBookRequest) (*model.Book, error)
	GetAllBooks(ctx context.Context) ([]*model.Book, error)
	GetBookByID(ctx context.Context, bookID uuid.UUID) (*model.Book, error)
	UpdateBook(ctx context.Context, req *dto.UpdateBookRequest, bookID uuid.UUID) error
	DeleteBook(ctx context.Context, bookID uuid.UUID) error
}

type bookService struct {
	repository       BookRepository
	authorRepository author.AuthorRepository
	logger           zerolog.Logger
}

func NewBookService(repository BookRepository, authorRepository author.AuthorRepository, logger zerolog.Logger) BookService {
	return &bookService{
		repository:       repository,
		authorRepository: authorRepository,
		logger:           logger,
	}
}

func (s *bookService) CreateBook(ctx context.Context, req *dto.CreateBookRequest) (*model.Book, error) {
	authorID, err := uuid.Parse(req.AuthorID)
	if err != nil {
		metric.BookCreateRejected.
			WithLabelValues("invalid_author_id").
			Inc()
		return nil, internalError.InvalidAuthorID
	}

	exists, err := s.authorRepository.Exists(ctx, authorID)
	if err != nil {
		metric.BookCreateRejected.
			WithLabelValues("author_exists_check_failed").
			Inc()
		return nil, err
	}

	if !exists {
		metric.BookCreateRejected.
			WithLabelValues("author_not_found").
			Inc()
		return nil, internalError.AuthorNotFound
	}

	book := &model.Book{
		Title:       req.Title,
		Description: req.Description,
		AuthorID:    authorID,
	}

	newBook, err := s.repository.Create(ctx, book)
	if err != nil {
		return nil, err
	}

	return s.repository.GetByID(ctx, newBook.ID)
}

func (s *bookService) GetAllBooks(ctx context.Context) ([]*model.Book, error) {
	books, err := s.repository.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	if len(books) == 0 {
		return nil, internalError.BookNotFound
	}
	return books, nil
}

func (s *bookService) GetBookByID(ctx context.Context, bookID uuid.UUID) (*model.Book, error) {
	book, err := s.repository.GetByID(ctx, bookID)
	if err != nil {
		return nil, err
	}

	return book, nil
}

func (s *bookService) UpdateBook(ctx context.Context, req *dto.UpdateBookRequest, bookID uuid.UUID) error {
	updates := map[string]interface{}{
		"description": req.Description,
	}

	return s.repository.Update(ctx, bookID, updates)
}

func (s *bookService) DeleteBook(ctx context.Context, bookID uuid.UUID) error {
	return s.repository.Delete(ctx, bookID)
}
