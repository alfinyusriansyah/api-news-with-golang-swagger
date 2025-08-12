package controller

import (
	"app/src/model"
	"app/src/response"
	"app/src/service"
	"app/src/utils" // ✅ gunakan utils.SplitComma
	"app/src/validation"
	"math"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/xuri/excelize/v2"
)

type NewsController struct {
	NewsService service.NewsService
}

func NewNewsController(newsService service.NewsService) *NewsController {
	return &NewsController{
		NewsService: newsService,
	}
}

// GetNews godoc
// @Summary      Get paginated news
// @Tags         News
// @Produce      json
// @Param        page query int false "Page number"
// @Param        limit query int false "Items per page"
// @Param        media_id query int false "Media IDs (comma-separated)"
// @Param        category query string false "Category"
// @Param        sentiment query string false "Sentiment"
// @Param        date_from query string false "Start date (YYYY-MM-DD)"
// @Param        date_to query string false "End date (YYYY-MM-DD)"
// @Param        search query string false "Search by title, summary, or category"
// @Param        export query bool false "Export to Excel (true/false)"
// @Success      200 {object} example.PaginatedNewsWithMediaResponse
// @Failure      500 {object} response.Common
// @Router       /news [get]
func (n *NewsController) GetNews(c *fiber.Ctx) error {
	export := c.QueryBool("export", false)
	search := c.Query("search")
	query := &validation.QueryNews{
		Page:      c.QueryInt("page", 1),
		Limit:     c.QueryInt("limit", 10),
		Category:  c.Query("category"),
		Sentiment: c.Query("sentiment"),
		DateFrom:  c.Query("date_from"),
		DateTo:    c.Query("date_to"),
		Search:    search,
		Export:    export,
	}

	mediaIDStr := c.Query("media_id")
	if mediaIDStr != "" {
		for _, s := range utils.SplitComma(mediaIDStr) {
			if id, err := strconv.Atoi(s); err == nil {
				query.MediaIDs = append(query.MediaIDs, id)
			}
		}
	}

	news, total, err := n.NewsService.GetNews(c, query)
	if query.Export {
		return exportNewsAsExcel(c, news)
	}
	if err != nil {
		return err
	}

	return c.Status(fiber.StatusOK).JSON(response.SuccessWithPaginate[model.NewsWithMedia]{
		Code:         fiber.StatusOK,
		Status:       "success",
		Message:      "Get news successfully",
		Results:      news,
		Page:         query.Page,
		Limit:        query.Limit,
		TotalPages:   int64(math.Ceil(float64(total) / float64(query.Limit))),
		TotalResults: total,
	})
}

// GetNewsByID godoc
// @Summary      Get news by ID
// @Tags         News
// @Param        id path int true "News ID"
// @Produce      json
// @Success      200 {object} example.NewsWithMediaResponse
// @Failure      400 {object} response.Common
// @Failure      404 {object} response.Common
// @Router       /news/{id} [get]
func (n *NewsController) GetNewsByID(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid news ID")
	}

	news, err := n.NewsService.GetNewsByID(c, id)
	if err != nil {
		return err
	}

	return c.Status(fiber.StatusOK).JSON(response.SuccessWithData[model.NewsWithMedia]{
		Code:    fiber.StatusOK,
		Status:  "success",
		Message: "Get news by ID successfully",
		Data:    *news,
	})
}
func exportNewsAsExcel(c *fiber.Ctx, data []model.NewsWithMedia) error {
	f := excelize.NewFile()
	sheet := "Sheet1"
	f.SetSheetName("Sheet1", sheet)

	headers := []string{"ID", "Title", "Category", "Sentiment", "Published At", "Media"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheet, cell, h)
	}

	for i, news := range data {
		row := i + 2
		f.SetCellValue(sheet, "A"+strconv.Itoa(row), news.ID)
		f.SetCellValue(sheet, "B"+strconv.Itoa(row), news.Title)
		f.SetCellValue(sheet, "C"+strconv.Itoa(row), news.Category)
		f.SetCellValue(sheet, "D"+strconv.Itoa(row), news.Sentiment)
		f.SetCellValue(sheet, "E"+strconv.Itoa(row), news.PublishedAt.Format("2006-01-02"))
		if news.Media != nil {
			f.SetCellValue(sheet, "F"+strconv.Itoa(row), news.Media.RevisedMediaList)
		}
	}

	c.Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Set("Content-Disposition", `attachment; filename="news_export.xlsx"`)

	buf, err := f.WriteToBuffer()
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to generate Excel file")
	}
	return c.SendStream(buf)
}
