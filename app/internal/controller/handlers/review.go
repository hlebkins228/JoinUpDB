package handlers

import (
	"JoinUp/internal/controller/dto"
	"JoinUp/internal/exceptions"
	"JoinUp/internal/utils"
	"context"
	"errors"
	"net/http"

	"github.com/labstack/echo/v5"
	"go.uber.org/zap"
)

type ReviewHandler struct {
	ctx       context.Context
	logger    *zap.Logger
	reviewSvc ReviewService
	userSvc   UserService
}

func NewReviewHandler(ctx context.Context, logger *zap.Logger, reviewSvc ReviewService, userSvc UserService) ReviewHandler {
	return ReviewHandler{ctx: ctx, logger: logger, reviewSvc: reviewSvc, userSvc: userSvc}
}

// CreateReview godoc
// @Summary Create review
// @Description Creates a review for a past event by the current user
// @Tags reviews
// @Accept json
// @Produce json
// @Param id path int true "Event ID"
// @Param review body dto.CreateReviewRequest true "Review payload"
// @Success 201 {object} dto.ReviewResponse
// @Failure 400 {object} dto.Msg
// @Failure 401 {object} dto.Msg
// @Failure 403 {object} dto.Msg
// @Failure 404 {object} dto.Msg
// @Failure 409 {object} dto.Msg
// @Failure 500 {object} dto.Msg
// @Security BearerAuth
// @Router /api/v1/events/{id}/reviews [post]
func (h *ReviewHandler) CreateReview(c *echo.Context) error {
	userID := utils.GetUserID(c)
	if userID == nil {
		h.logger.Error("unexpected context state: no user in echo.Context", zap.Error(exceptions.ErrNoUserID))
		return c.JSON(http.StatusInternalServerError, dto.Msg{Msg: MsgInternalServerError})
	}

	var req dto.CreateReviewRequest
	if err := c.Bind(&req); err != nil {
		h.logger.Info("error on create review: bind error", zap.Error(err))
		return c.JSON(http.StatusBadRequest, dto.Msg{Msg: getBindMsg(err)})
	}
	if err := c.Validate(&req); err != nil {
		h.logger.Info("error on create review: validate error", zap.Error(err))
		return c.JSON(http.StatusBadRequest, dto.Msg{Msg: getValidationMsg(err)})
	}

	var author *dto.ReviewAuthor
	if apiVersion(c) == "v2" {
		user, err := h.userSvc.GetUser(c.Request().Context(), *userID)
		if errors.Is(err, exceptions.ErrNotFound) {
			return c.JSON(http.StatusUnauthorized, dto.Msg{Msg: MsgAuthError})
		}
		if err != nil {
			h.logger.Error("error on get review author", zap.Error(err))
			return c.JSON(http.StatusInternalServerError, dto.Msg{Msg: MsgInternalServerError})
		}
		author = &dto.ReviewAuthor{ID: user.ID, Name: user.Name, AvatarID: user.AvatarID}
	}
	resp, err := h.reviewSvc.CreateReview(c.Request().Context(), req.EventID, *userID, req.Rating, req.Text)
	if err != nil {
		return h.createReviewError(c, err)
	}

	response := dto.ReviewFromModel(resp)
	if author != nil {
		response.Author = author
		return c.JSON(http.StatusCreated, dto.ReviewV2FromResponse(response))
	}
	return c.JSON(http.StatusCreated, response)
}

// ListReviews godoc
// @Summary List event reviews
// @Description Returns all reviews for a given event ordered by created_at desc
// @Tags reviews
// @Produce json
// @Param id path int true "Event ID"
// @Success 200 {object} dto.ReviewsResponse
// @Failure 400 {object} dto.Msg
// @Failure 404 {object} dto.Msg
// @Failure 500 {object} dto.Msg
// @Router /api/v1/events/{id}/reviews [get]
func (h *ReviewHandler) ListReviews(c *echo.Context) error {
	var req dto.ReviewIDRequest
	if err := c.Bind(&req); err != nil {
		h.logger.Info("error on list reviews: bind error", zap.Error(err))
		return c.JSON(http.StatusBadRequest, dto.Msg{Msg: getBindMsg(err)})
	}
	if err := c.Validate(&req); err != nil {
		h.logger.Info("error on list reviews: validate error", zap.Error(err))
		return c.JSON(http.StatusBadRequest, dto.Msg{Msg: getValidationMsg(err)})
	}

	resp, err := h.reviewSvc.ListReviews(c.Request().Context(), req.EventID)
	if errors.Is(err, exceptions.ErrNotFound) {
		h.logger.Info("error on list reviews: event not found", zap.Error(err))
		return c.JSON(http.StatusNotFound, dto.Msg{Msg: err.Error()})
	}
	if err != nil {
		h.logger.Error("error on list reviews", zap.Error(err))
		return c.JSON(http.StatusInternalServerError, dto.Msg{Msg: MsgInternalServerError})
	}

	response := dto.ReviewsFromModels(resp.Reviews)
	if apiVersion(c) == "v2" {
		reviews := make([]dto.ReviewResponseV2, 0, len(response.Reviews))
		for _, review := range response.Reviews {
			reviews = append(reviews, dto.ReviewV2FromResponse(review))
		}
		return c.JSON(http.StatusOK, map[string][]dto.ReviewResponseV2{"reviews": reviews})
	}
	return c.JSON(http.StatusOK, response)
}

func (h *ReviewHandler) createReviewError(c *echo.Context, err error) error {
	if errors.Is(err, exceptions.ErrInvalidPayload) {
		h.logger.Info("error on create review: invalid payload", zap.Error(err))
		if apiVersion(c) == "v2" {
			return c.JSON(http.StatusUnprocessableEntity, dto.Msg{Msg: err.Error()})
		}
		return c.JSON(http.StatusBadRequest, dto.Msg{Msg: err.Error()})
	}
	if errors.Is(err, exceptions.ErrNotFound) {
		h.logger.Info("error on create review: event not found", zap.Error(err))
		return c.JSON(http.StatusNotFound, dto.Msg{Msg: err.Error()})
	}
	if errors.Is(err, exceptions.ErrEventNotPassed) {
		h.logger.Info("error on create review: event not passed", zap.Error(err))
		return c.JSON(http.StatusBadRequest, dto.Msg{Msg: err.Error()})
	}
	if errors.Is(err, exceptions.ErrNotParticipant) {
		h.logger.Info("error on create review: user is not a participant", zap.Error(err))
		return c.JSON(http.StatusForbidden, dto.Msg{Msg: err.Error()})
	}
	if errors.Is(err, exceptions.ErrOrganizerCannotReview) {
		h.logger.Info("error on create review: organizer cannot review own event", zap.Error(err))
		return c.JSON(http.StatusForbidden, dto.Msg{Msg: err.Error()})
	}
	if errors.Is(err, exceptions.ErrAlreadyExists) {
		h.logger.Info("error on create review: review already exists", zap.Error(err))
		return c.JSON(http.StatusConflict, dto.Msg{Msg: err.Error()})
	}
	h.logger.Error("error on create review", zap.Error(err))
	return c.JSON(http.StatusInternalServerError, dto.Msg{Msg: MsgInternalServerError})

}
