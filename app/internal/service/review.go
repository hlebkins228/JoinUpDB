package service

import (
	"JoinUp/internal/exceptions"
	"JoinUp/internal/models"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	reviewRatingMin = 1
	reviewRatingMax = 5
	reviewTextMin   = 1
	reviewTextMax   = 2000
)

type ReviewList struct {
	Reviews []*models.Review
}

type ReviewService struct {
	reviewRepo ReviewRepo
	eventRepo  EventRepo
	uow        UOW
}

func NewReviewService(uow UOW, reviewRepo ReviewRepo, eventRepo EventRepo) ReviewService {
	return ReviewService{uow: uow, reviewRepo: reviewRepo, eventRepo: eventRepo}
}

func (s *ReviewService) CreateReview(
	ctx context.Context, eventID, authorID, rating int, text string,
) (*models.Review, error) {
	trimmedText := strings.TrimSpace(text)
	if rating < reviewRatingMin || rating > reviewRatingMax {
		return nil, fmt.Errorf("%w: rating must be in [%d..%d], got %d",
			exceptions.ErrInvalidPayload, reviewRatingMin, reviewRatingMax, rating)
	}
	textLen := utf8.RuneCountInString(trimmedText)
	if textLen < reviewTextMin || textLen > reviewTextMax {
		return nil, fmt.Errorf("%w: text length must be in [%d..%d] runes, got %d",
			exceptions.ErrInvalidPayload, reviewTextMin, reviewTextMax, textLen)
	}

	ctx, err := s.uow.BeginTx(ctx)
	if err != nil {
		return nil, err
	}
	defer s.uow.Rollback(ctx)

	if err := s.checkReviewAuthor(ctx, eventID, authorID); err != nil {
		return nil, err
	}

	review := &models.Review{
		EventID:   eventID,
		AuthorID:  authorID,
		Rating:    rating,
		Text:      trimmedText,
		CreatedAt: time.Now().UTC(),
	}

	created, err := s.reviewRepo.Create(ctx, review)
	if err != nil {
		return nil, err
	}

	if err := s.uow.Commit(ctx); err != nil {
		return nil, err
	}

	return created, nil
}

func (s *ReviewService) ListReviews(ctx context.Context, eventID int) (*ReviewList, error) {
	event, err := s.eventRepo.GetEvent(ctx, eventID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: no event with id = %d", exceptions.ErrNotFound, eventID)
	}
	if err != nil {
		return nil, err
	}
	if event.Deleted {
		return nil, fmt.Errorf("%w: event with id = %d is deleted", exceptions.ErrNotFound, eventID)
	}

	reviews, err := s.reviewRepo.ListByEvent(ctx, eventID)
	if err != nil {
		return nil, err
	}

	return &ReviewList{Reviews: reviews}, nil
}

func (s *ReviewService) checkReviewAuthor(ctx context.Context, eventID, authorID int) error {
	event, err := s.eventRepo.GetEvent(ctx, eventID)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("%w: no event with id = %d", exceptions.ErrNotFound, eventID)
	}
	if err != nil {
		return err
	}
	if event.Deleted {
		return fmt.Errorf("%w: event with id = %d is deleted", exceptions.ErrNotFound, eventID)
	}

	if event.EventTime.UTC().After(time.Now().UTC()) {
		return fmt.Errorf("%w: event id = %d is in the future", exceptions.ErrEventNotPassed, eventID)
	}

	if event.CreatorID == authorID {
		return fmt.Errorf("%w: user id = %d is organizer of event id = %d",
			exceptions.ErrOrganizerCannotReview, authorID, eventID)
	}

	exists, err := s.reviewRepo.ExistsByEventAndAuthor(ctx, eventID, authorID)
	if err != nil {
		return err
	}
	if exists {
		return fmt.Errorf("%w: review by user id = %d for event id = %d already exists",
			exceptions.ErrAlreadyExists, authorID, eventID)
	}

	return nil
}
