package controller

import (
	"app/src/model"
	"app/src/response"
	"app/src/service"
	"app/src/validation"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"math"
	"strconv"
)

type UserSearchQueriesController struct {
	Service service.UserSearchQueriesService
}

func NewUserSearchQueriesController(s service.UserSearchQueriesService) *UserSearchQueriesController {
	return &UserSearchQueriesController{Service: s}
}

// GetAll godoc
// @Summary Get all user search queries
// @Tags UserSearchQueries
// @Security BearerAuth
// @Produce json
// @Param page query int false "Page number"
// @Param limit query int false "Items per page"
// @Success 200 {object} response.SuccessWithData[[]model.UserSearchQuery]
// @Router /user-search-queries [get]
func (ctl *UserSearchQueriesController) GetAll(c *fiber.Ctx) error {
	query := &validation.QueryNews{
		Page:  c.QueryInt("page", 1),
		Limit: c.QueryInt("limit", 10),
	}
	queries, err := ctl.Service.GetAll(c, query)
	if err != nil {
		return err
	}
	return c.Status(fiber.StatusOK).JSON(response.SuccessWithData[[]model.UserSearchQuery]{
		Code:    fiber.StatusOK,
		Status:  "success",
		Message: "Get all user search queries successfully",
		Data:    queries,
	})
}

// GetByID godoc
// @Summary Get user search query by ID
// @Tags UserSearchQueries
// @Security BearerAuth
// @Produce json
// @Param id path string true "Query UUID"
// @Success 200 {object} response.SuccessWithData[model.UserSearchQuery]
// @Router /user-search-queries/{id} [get]
func (ctl *UserSearchQueriesController) GetByID(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid UUID format")
	}
	data, err := ctl.Service.GetByID(c, id)
	if err != nil {
		return err
	}
	return c.Status(fiber.StatusOK).JSON(response.SuccessWithData[model.UserSearchQuery]{
		Code:    fiber.StatusOK,
		Status:  "success",
		Message: "Get data successfully",
		Data:    *data,
	})
}

// Create godoc
// @Summary Create a new user search query
// @Tags UserSearchQueries
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param data body validation.CreateUserSearchQueryRequest true "User Search Query"
// @Success 201 {object} response.SuccessWithData[model.UserSearchQuery]
// @Router /user-search-queries [post]
func (ctl *UserSearchQueriesController) Create(c *fiber.Ctx) error {
	var body validation.CreateUserSearchQueryRequest
	if err := c.BodyParser(&body); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}
	u, ok := c.Locals("user").(*model.User)
	if !ok || u == nil {
		return fiber.NewError(fiber.StatusUnauthorized, "User not found in token")
	}
	body.UserID = u.ID.String()
	query, err := ctl.Service.Create(c, &body)
	if err != nil {
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(response.SuccessWithData[model.UserSearchQuery]{
		Code:    fiber.StatusCreated,
		Status:  "success",
		Message: "Data created successfully",
		Data:    *query,
	})
}

// Preview godoc
// @Summary Preview news data based on search query (without saving)
// @Tags UserSearchQueries
// @Security BearerAuth
// @Description This endpoint previews news data without saving it to the database
// @Accept json
// @Produce json
// @Param data body validation.CreateUserSearchQueryRequest true "Search query parameters"
// @Success 200 {object} response.SuccessWithPaginate[model.NewsWithMedia]
// @Router /user-search-queries/preview [post]
func (ctl *UserSearchQueriesController) Preview(c *fiber.Ctx) error {
	var body validation.CreateUserSearchQueryRequest
	if err := c.BodyParser(&body); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}
	u, ok := c.Locals("user").(*model.User)
	if !ok || u == nil {
		return fiber.NewError(fiber.StatusUnauthorized, "User not found in token")
	}
	body.UserID = u.ID.String()
	news, total, page, limit, err := ctl.Service.Preview(c, &body)
	if err != nil {
		return err
	}
	if len(news) == 0 {
		return fiber.NewError(fiber.StatusNotFound, "No news found")
	}
	return c.Status(fiber.StatusOK).JSON(response.SuccessWithPaginate[model.NewsWithMedia]{
		Code:         fiber.StatusOK,
		Status:       "success",
		Message:      "Preview news successfully",
		Results:      news,
		Page:         page,
		Limit:        limit,
		TotalPages:   int64(math.Ceil(float64(total) / float64(limit))),
		TotalResults: total,
	})
}

// Update godoc
// @Summary Update a user search query
// @Tags UserSearchQueries
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Query UUID"
// @Param data body model.UserSearchQuery true "User Search Query"
// @Success 200 {object} response.Common
// @Router /user-search-queries/{id} [put]
func (ctl *UserSearchQueriesController) Update(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid UUID format")
	}
	var body model.UserSearchQuery
	if err := c.BodyParser(&body); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}
	if err := ctl.Service.Update(c, id, &body); err != nil {
		return err
	}
	return c.Status(fiber.StatusOK).JSON(response.Common{
		Code:    fiber.StatusOK,
		Status:  "success",
		Message: "Data updated successfully",
	})
}

// Delete godoc
// @Summary Delete a user search query
// @Security BearerAuth
// @Tags UserSearchQueries
// @Param id path string true "Query UUID"
// @Success 200 {object} response.Common
// @Router /user-search-queries/{id} [delete]
func (ctl *UserSearchQueriesController) Delete(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid UUID format")
	}
	if err := ctl.Service.Delete(c, id); err != nil {
		return err
	}
	return c.Status(fiber.StatusOK).JSON(response.Common{
		Code:    fiber.StatusOK,
		Status:  "success",
		Message: "Data deleted successfully",
	})
}

// PreviewByID godoc
// @Summary Preview news data by existing search query ID
// @Tags UserSearchQueries
// @Security BearerAuth
// @Produce json
// @Param id path string true "Search Query UUID"
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Success 200 {object} response.SuccessWithPaginate[model.NewsWithMedia]
// @Router /user-search-queries/{id}/preview [get]
func (ctl *UserSearchQueriesController) PreviewByID(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid UUID format")
	}

	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))

	news, total, page, limit, err := ctl.Service.PreviewByID(c, id, page, limit)
	if err != nil {
		return err
	}

	if len(news) == 0 {
		return fiber.NewError(fiber.StatusNotFound, "No news found")
	}

	return c.Status(fiber.StatusOK).JSON(response.SuccessWithPaginate[model.NewsWithMedia]{
		Code:         fiber.StatusOK,
		Status:       "success",
		Message:      "Preview news successfully",
		Results:      news,
		Page:         page,
		Limit:        limit,
		TotalPages:   int64(math.Ceil(float64(total) / float64(limit))),
		TotalResults: total,
	})
}
