package handlers

import (
	"errors"
	"strconv"
	"strings"
	"time"

	"subscription-aggregator/internal/domain"
	"subscription-aggregator/internal/storage"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
)

type subscriptionCreateRequest struct {
	ServiceName string  `json:"service_name"`
	Price       int     `json:"price"`
	UserID      string  `json:"user_id"`
	StartDate   string  `json:"start_date"`
	EndDate     *string `json:"end_date,omitempty"`
}

type subscriptionUpdateRequest struct {
	ServiceName string  `json:"service_name"`
	Price       int     `json:"price"`
	UserID      string  `json:"user_id"`
	StartDate   string  `json:"start_date"`
	EndDate     *string `json:"end_date,omitempty"`
}

type subscriptionPatchRequest struct {
	ServiceName *string `json:"service_name,omitempty"`
	Price       *int    `json:"price,omitempty"`
	UserID      *string `json:"user_id,omitempty"`
	StartDate   *string `json:"start_date,omitempty"`
	EndDate     *string `json:"end_date,omitempty"`
}

type subscriptionResponse struct {
	ID          string  `json:"id"`
	ServiceName string  `json:"service_name"`
	Price       int     `json:"price"`
	UserID      string  `json:"user_id"`
	StartDate   string  `json:"start_date"`
	EndDate     *string `json:"end_date,omitempty"`
	CreatedAt   string  `json:"created_at"`
	UpdatedAt   string  `json:"updated_at"`
}

type totalResponse struct {
	Total       int64   `json:"total"`
	From        string  `json:"from"`
	To          string  `json:"to"`
	UserID      *string `json:"user_id,omitempty"`
	ServiceName *string `json:"service_name,omitempty"`
}

type errorResponse struct {
	Message string `json:"message"`
}

type SubscriptionHandler struct {
	log  zerolog.Logger
	repo *storage.SubscriptionRepo
}

func NewSubscriptionHandler(log zerolog.Logger, repo *storage.SubscriptionRepo) *SubscriptionHandler {
	return &SubscriptionHandler{log: log, repo: repo}
}

func toResponse(s domain.Subscription) subscriptionResponse {
	var end *string
	if s.EndDate != nil {
		v := domain.FormatMonthYear(*s.EndDate)
		end = &v
	}
	return subscriptionResponse{
		ID:          s.ID.String(),
		ServiceName: s.ServiceName,
		Price:       s.Price,
		UserID:      s.UserID.String(),
		StartDate:   domain.FormatMonthYear(s.StartDate),
		EndDate:     end,
		CreatedAt:   s.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:   s.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func badRequest(c *fiber.Ctx, msg string) error {
	return c.Status(fiber.StatusBadRequest).JSON(errorResponse{Message: msg})
}

func notFound(c *fiber.Ctx) error {
	return c.Status(fiber.StatusNotFound).JSON(errorResponse{Message: "not found"})
}

func internalErr(c *fiber.Ctx) error {
	return c.Status(fiber.StatusInternalServerError).JSON(errorResponse{Message: "internal error"})
}

// Create godoc
// @Summary      Create subscription
// @Description  Create a subscription record
// @Tags         subscriptions
// @Accept       json
// @Produce      json
// @Param        body body subscriptionCreateRequest true "Subscription"
// @Success      201 {object} subscriptionResponse
// @Failure      400 {object} errorResponse
// @Failure      500 {object} errorResponse
// @Router       /api/v1/subscriptions/ [post]
func (h *SubscriptionHandler) Create(c *fiber.Ctx) error {
	var req subscriptionCreateRequest
	if err := c.BodyParser(&req); err != nil {
		return badRequest(c, "invalid json")
	}

	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		return badRequest(c, "invalid user_id (uuid)")
	}

	start, err := domain.ParseMonthYear(req.StartDate)
	if err != nil {
		return badRequest(c, err.Error())
	}

	var end *time.Time
	if req.EndDate != nil {
		if strings.TrimSpace(*req.EndDate) != "" {
			e, err := domain.ParseMonthYear(*req.EndDate)
			if err != nil {
				return badRequest(c, err.Error())
			}
			end = &e
		}
	}

	if err := domain.ValidateSubscriptionFields(req.ServiceName, req.Price, start, end); err != nil {
		return badRequest(c, err.Error())
	}

	s := domain.Subscription{
		ServiceName: req.ServiceName,
		Price:       req.Price,
		UserID:      userID,
		StartDate:   start,
		EndDate:     end,
	}

	created, err := h.repo.Create(c.UserContext(), s)
	if err != nil {
		h.log.Error().Err(err).Msg("create subscription failed")
		return internalErr(c)
	}

	h.log.Info().
		Str("subscription_id", created.ID.String()).
		Str("user_id", created.UserID.String()).
		Str("service_name", created.ServiceName).
		Msg("subscription created")

	return c.Status(fiber.StatusCreated).JSON(toResponse(created))
}

// Get godoc
// @Summary      Get subscription by id
// @Tags         subscriptions
// @Produce      json
// @Param        id path string true "Subscription ID (uuid)"
// @Success      200 {object} subscriptionResponse
// @Failure      400 {object} errorResponse
// @Failure      404 {object} errorResponse
// @Failure      500 {object} errorResponse
// @Router       /api/v1/subscriptions/{id} [get]
func (h *SubscriptionHandler) Get(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return badRequest(c, "invalid id (uuid)")
	}

	s, err := h.repo.Get(c.UserContext(), id)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			return notFound(c)
		}
		h.log.Error().Err(err).Msg("get subscription failed")
		return internalErr(c)
	}

	return c.JSON(toResponse(s))
}

// Delete godoc
// @Summary      Delete subscription
// @Tags         subscriptions
// @Param        id path string true "Subscription ID (uuid)"
// @Success      204
// @Failure      400 {object} errorResponse
// @Failure      404 {object} errorResponse
// @Failure      500 {object} errorResponse
// @Router       /api/v1/subscriptions/{id} [delete]
func (h *SubscriptionHandler) Delete(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return badRequest(c, "invalid id (uuid)")
	}

	if err := h.repo.Delete(c.UserContext(), id); err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			return notFound(c)
		}
		h.log.Error().Err(err).Msg("delete subscription failed")
		return internalErr(c)
	}

	h.log.Info().Str("subscription_id", id.String()).Msg("subscription deleted")
	return c.SendStatus(fiber.StatusNoContent)
}

// Put godoc
// @Summary      Replace subscription (PUT)
// @Tags         subscriptions
// @Accept       json
// @Produce      json
// @Param        id path string true "Subscription ID (uuid)"
// @Param        body body subscriptionUpdateRequest true "Subscription"
// @Success      200 {object} subscriptionResponse
// @Failure      400 {object} errorResponse
// @Failure      404 {object} errorResponse
// @Failure      500 {object} errorResponse
// @Router       /api/v1/subscriptions/{id} [put]
func (h *SubscriptionHandler) Put(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return badRequest(c, "invalid id (uuid)")
	}

	var req subscriptionUpdateRequest
	if err := c.BodyParser(&req); err != nil {
		return badRequest(c, "invalid json")
	}

	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		return badRequest(c, "invalid user_id (uuid)")
	}

	start, err := domain.ParseMonthYear(req.StartDate)
	if err != nil {
		return badRequest(c, err.Error())
	}

	var end *time.Time
	if req.EndDate != nil {
		if strings.TrimSpace(*req.EndDate) != "" {
			e, err := domain.ParseMonthYear(*req.EndDate)
			if err != nil {
				return badRequest(c, err.Error())
			}
			end = &e
		}
	}

	if err := domain.ValidateSubscriptionFields(req.ServiceName, req.Price, start, end); err != nil {
		return badRequest(c, err.Error())
	}

	s := domain.Subscription{
		ID:          id,
		ServiceName: req.ServiceName,
		Price:       req.Price,
		UserID:      userID,
		StartDate:   start,
		EndDate:     end,
	}

	updated, err := h.repo.Update(c.UserContext(), s)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			return notFound(c)
		}
		h.log.Error().Err(err).Msg("update subscription failed")
		return internalErr(c)
	}

	h.log.Info().Str("subscription_id", updated.ID.String()).Msg("subscription updated (PUT)")
	return c.JSON(toResponse(updated))
}

// Patch godoc
// @Summary      Update subscription partially (PATCH)
// @Tags         subscriptions
// @Accept       json
// @Produce      json
// @Param        id path string true "Subscription ID (uuid)"
// @Param        body body subscriptionPatchRequest true "Fields to update"
// @Success      200 {object} subscriptionResponse
// @Failure      400 {object} errorResponse
// @Failure      404 {object} errorResponse
// @Failure      500 {object} errorResponse
// @Router       /api/v1/subscriptions/{id} [patch]
func (h *SubscriptionHandler) Patch(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return badRequest(c, "invalid id (uuid)")
	}

	var req subscriptionPatchRequest
	if err := c.BodyParser(&req); err != nil {
		return badRequest(c, "invalid json")
	}

	cur, err := h.repo.Get(c.UserContext(), id)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			return notFound(c)
		}
		h.log.Error().Err(err).Msg("get for patch failed")
		return internalErr(c)
	}

	if req.ServiceName != nil {
		cur.ServiceName = *req.ServiceName
	}
	if req.Price != nil {
		cur.Price = *req.Price
	}
	if req.UserID != nil {
		u, err := uuid.Parse(*req.UserID)
		if err != nil {
			return badRequest(c, "invalid user_id (uuid)")
		}
		cur.UserID = u
	}
	if req.StartDate != nil {
		start, err := domain.ParseMonthYear(*req.StartDate)
		if err != nil {
			return badRequest(c, err.Error())
		}
		cur.StartDate = start
	}
	if req.EndDate != nil {
		if strings.TrimSpace(*req.EndDate) == "" {
			cur.EndDate = nil
		} else {
			e, err := domain.ParseMonthYear(*req.EndDate)
			if err != nil {
				return badRequest(c, err.Error())
			}
			cur.EndDate = &e
		}
	}

	if err := domain.ValidateSubscriptionFields(cur.ServiceName, cur.Price, cur.StartDate, cur.EndDate); err != nil {
		return badRequest(c, err.Error())
	}

	updated, err := h.repo.Update(c.UserContext(), cur) // CHANGED: c.Context() -> c.UserContext()
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			return notFound(c)
		}
		h.log.Error().Err(err).Msg("patch subscription failed")
		return internalErr(c)
	}

	h.log.Info().Str("subscription_id", updated.ID.String()).Msg("subscription updated (PATCH)")
	return c.JSON(toResponse(updated))
}

// List godoc
// @Summary      List subscriptions
// @Tags         subscriptions
// @Produce      json
// @Param        user_id query string false "Filter by user_id (uuid)"
// @Param        service_name query string false "Filter by service_name"
// @Param        from query string false "MM-YYYY"
// @Param        to query string false "MM-YYYY"
// @Param        limit query int false "default 20, max 100"
// @Param        offset query int false "default 0"
// @Success      200 {array} subscriptionResponse
// @Failure      400 {object} errorResponse
// @Failure      500 {object} errorResponse
// @Router       /api/v1/subscriptions/ [get]
func (h *SubscriptionHandler) List(c *fiber.Ctx) error {
	var filter storage.ListFilter

	if v := strings.TrimSpace(c.Query("user_id")); v != "" {
		u, err := uuid.Parse(v)
		if err != nil {
			return badRequest(c, "invalid user_id (uuid)")
		}
		filter.UserID = &u
	}
	if v := strings.TrimSpace(c.Query("service_name")); v != "" {
		filter.ServiceName = &v
	}

	fromQ := strings.TrimSpace(c.Query("from"))
	toQ := strings.TrimSpace(c.Query("to"))
	if (fromQ != "" && toQ == "") || (fromQ == "" && toQ != "") {
		return badRequest(c, "both from and to are required together")
	}
	if fromQ != "" && toQ != "" {
		fromM, err := domain.ParseMonthYear(fromQ)
		if err != nil {
			return badRequest(c, err.Error())
		}
		toM, err := domain.ParseMonthYear(toQ)
		if err != nil {
			return badRequest(c, err.Error())
		}
		filter.FromMonth = &fromM
		filter.ToMonth = &toM
	}

	if v := strings.TrimSpace(c.Query("limit")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return badRequest(c, "invalid limit")
		}
		filter.Limit = n
	}
	if v := strings.TrimSpace(c.Query("offset")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return badRequest(c, "invalid offset")
		}
		filter.Offset = n
	}

	items, err := h.repo.List(c.UserContext(), filter)
	if err != nil {
		h.log.Error().Err(err).Msg("list subscriptions failed")
		return internalErr(c)
	}

	out := make([]subscriptionResponse, 0, len(items))
	for _, s := range items {
		out = append(out, toResponse(s))
	}
	return c.JSON(out)
}

// Total godoc
// @Summary      Total cost for period
// @Description  Sum of monthly prices over months in [from..to], considering active months by start/end
// @Tags         subscriptions
// @Produce      json
// @Param        from query string true "MM-YYYY"
// @Param        to query string true "MM-YYYY"
// @Param        user_id query string false "uuid"
// @Param        service_name query string false "service name"
// @Success      200 {object} totalResponse
// @Failure      400 {object} errorResponse
// @Failure      500 {object} errorResponse
// @Router       /api/v1/subscriptions/total [get]
func (h *SubscriptionHandler) Total(c *fiber.Ctx) error {
	fromQ := strings.TrimSpace(c.Query("from"))
	toQ := strings.TrimSpace(c.Query("to"))
	if fromQ == "" || toQ == "" {
		return badRequest(c, "from and to are required")
	}

	fromM, err := domain.ParseMonthYear(fromQ)
	if err != nil {
		return badRequest(c, err.Error())
	}
	toM, err := domain.ParseMonthYear(toQ)
	if err != nil {
		return badRequest(c, err.Error())
	}

	var userID *uuid.UUID
	if v := strings.TrimSpace(c.Query("user_id")); v != "" {
		u, err := uuid.Parse(v)
		if err != nil {
			return badRequest(c, "invalid user_id (uuid)")
		}
		userID = &u
	}

	var serviceName *string
	if v := strings.TrimSpace(c.Query("service_name")); v != "" {
		serviceName = &v
	}

	total, err := h.repo.Total(c.UserContext(), storage.TotalFilter{ // CHANGED: c.Context() -> c.UserContext()
		FromMonth:   fromM,
		ToMonth:     toM,
		UserID:      userID,
		ServiceName: serviceName,
	})
	if err != nil {
		h.log.Error().Err(err).Msg("total calculation failed")
		return internalErr(c)
	}

	var userStr *string
	if userID != nil {
		s := userID.String()
		userStr = &s
	}

	return c.JSON(totalResponse{
		Total:       total,
		From:        fromQ,
		To:          toQ,
		UserID:      userStr,
		ServiceName: serviceName,
	})
}
