package controller

import (
	"app/src/model"
	"app/src/response"
	"app/src/service"
	"app/src/validation"
	"math"
	"strconv"

	"github.com/gofiber/fiber/v2"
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
// @Produce json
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
// @Produce json
// @Param id path int true "Query ID"
// @Success 200 {object} response.SuccessWithData[model.UserSearchQuery]
// @Router /user-search-queries/{id} [get]
func (ctl *UserSearchQueriesController) GetByID(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid ID")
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
// @Param data body model.UserSearchQuery true "User Search Query"
// @Success 201 {object} response.Common
// @Router /user-search-queries [post]
func (ctl *UserSearchQueriesController) Create(c *fiber.Ctx) error {
	var body validation.CreateUserSearchQueryRequest
	if err := c.BodyParser(&body); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}
	// Ambil user_id dari token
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
// @Description This endpoint allows users to preview news data based on search query parameters without saving it
// @Accept json
// @Produce json
// @Param data body validation.CreateUserSearchQueryRequest true "Search query parameters" example({"media_ids":[1,2,3], "type_attributes":"Title only"})
// @Success 200 {object} response.Common
// @Router /user-search-queries/preview [post]
func (ctl *UserSearchQueriesController) Preview(c *fiber.Ctx) error {
	// Parse request body
	var body validation.CreateUserSearchQueryRequest
	if err := c.BodyParser(&body); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}

	// Ambil user dari token (sudah divalidasi di middleware)
	u, ok := c.Locals("user").(*model.User)
	if !ok || u == nil {
		return fiber.NewError(fiber.StatusUnauthorized, "User not found in token")
	}
	body.UserID = u.ID.String()

	// Panggil service
	news, total, page, limit, err := ctl.Service.Preview(c, &body)
	if err != nil {
		return err
	}

	// Kalau tidak ada data
	if len(news) == 0 {
		return fiber.NewError(fiber.StatusNotFound, "No news found")
	}

	// Return response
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
// @Accept json
// @Produce json
// @Param id path int true "Query ID"
// @Param data body model.UserSearchQuery true "User Search Query"
// @Success 200 {object} response.Common
// @Router /user-search-queries/{id} [put]
func (ctl *UserSearchQueriesController) Update(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid ID")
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
// @Tags UserSearchQueries
// @Param id path int true "Query ID"
// @Success 200 {object} response.Common
// @Router /user-search-queries/{id} [delete]
func (ctl *UserSearchQueriesController) Delete(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid ID")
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
