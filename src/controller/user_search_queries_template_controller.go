package controller

import (
	"app/src/model"
	"app/src/response"
	"app/src/service"
	"app/src/validation"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type UserSearchQueriesTemplateController struct {
	Service service.UserSearchQueriesTemplateService
}

func NewUserSearchQueriesTemplateController(s service.UserSearchQueriesTemplateService) *UserSearchQueriesTemplateController {
	return &UserSearchQueriesTemplateController{Service: s}
}

// GetAll godoc
// @Summary Get all search query templates
// @Tags UserSearchQueriesTemplate
// @Security BearerAuth
// @Produce json
// @Success 200 {object} response.SuccessWithData[[]model.UserSearchQueriesTemplate]
// @Router /user-search-queries-template [get]
func (ctl *UserSearchQueriesTemplateController) GetAll(c *fiber.Ctx) error {
	data, err := ctl.Service.GetAll(c.Context())
	if err != nil {
		return err
	}
	return c.JSON(response.SuccessWithData[[]model.UserSearchQueriesTemplate]{
		Code:    fiber.StatusOK,
		Status:  "success",
		Message: "Get all templates successfully",
		Data:    data,
	})
}

// GetByID godoc
// @Summary Get template by ID
// @Tags UserSearchQueriesTemplate
// @Security BearerAuth
// @Produce json
// @Param id path string true "Template UUID"
// @Success 200 {object} response.SuccessWithData[model.UserSearchQueriesTemplate]
// @Router /user-search-queries-template/{id} [get]
func (ctl *UserSearchQueriesTemplateController) GetByID(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid UUID")
	}
	data, err := ctl.Service.GetByID(c.Context(), id)
	if err != nil {
		return err
	}
	return c.JSON(response.SuccessWithData[model.UserSearchQueriesTemplate]{
		Code:    fiber.StatusOK,
		Status:  "success",
		Message: "Get template successfully",
		Data:    *data,
	})
}

// Create godoc
// @Summary Create new search query template
// @Tags UserSearchQueriesTemplate
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param data body validation.CreateUserSearchQueriesTemplateRequest true "Template data"
// @Success 201 {object} response.SuccessWithData[model.UserSearchQueriesTemplate]
// @Router /user-search-queries-template [post]
func (ctl *UserSearchQueriesTemplateController) Create(c *fiber.Ctx) error {
	var req validation.CreateUserSearchQueriesTemplateRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}
	u, ok := c.Locals("user").(*model.User)
	if !ok || u == nil {
		return fiber.NewError(fiber.StatusUnauthorized, "User not found in token")
	}
	req.OwnerID = u.ID
	data, err := ctl.Service.Create(c.Context(), &req)
	if err != nil {
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(response.SuccessWithData[model.UserSearchQueriesTemplate]{
		Code:    fiber.StatusCreated,
		Status:  "success",
		Message: "Template created successfully",
		Data:    *data,
	})
}

// Update godoc
// @Summary Update template
// @Tags UserSearchQueriesTemplate
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Template UUID"
// @Param data body validation.UpdateUserSearchQueriesTemplateRequest true "Template data"
// @Success 200 {object} response.Common
// @Router /user-search-queries-template/{id} [put]
func (ctl *UserSearchQueriesTemplateController) Update(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid UUID")
	}
	var req validation.UpdateUserSearchQueriesTemplateRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}
	if err := ctl.Service.Update(c.Context(), id, &req); err != nil {
		return err
	}
	return c.JSON(response.Common{
		Code:    fiber.StatusOK,
		Status:  "success",
		Message: "Template updated successfully",
	})
}

// Delete godoc
// @Summary Delete template
// @Tags UserSearchQueriesTemplate
// @Security BearerAuth
// @Param id path string true "Template UUID"
// @Success 200 {object} response.Common
// @Router /user-search-queries-template/{id} [delete]
func (ctl *UserSearchQueriesTemplateController) Delete(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid UUID")
	}
	if err := ctl.Service.Delete(c.Context(), id); err != nil {
		return err
	}
	return c.JSON(response.Common{
		Code:    fiber.StatusOK,
		Status:  "success",
		Message: "Template deleted successfully",
	})
}
