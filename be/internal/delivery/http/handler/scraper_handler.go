package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	usecase_rental_estate "github.com/ballinwza/scraper-dashboard/be/internal/usecase/rental_estate"
	"github.com/ballinwza/scraper-dashboard/be/pkg/validator"
)

type ScraperHandler struct {
	usecase usecase_rental_estate.IRentalEstateUsecase
}

func NewScraperHandler(usecase usecase_rental_estate.IRentalEstateUsecase) *ScraperHandler {
	return &ScraperHandler{
		usecase: usecase,
	}
}

// TriggerScraper
// @Summary Trigger Scraper Job
// @Description Scrapping Manualy by Target URL
// @Tags Scraper Controls
// @Accept json
// @Produce json
// @Param request body TriggerScraperRentalEstateRequest true "Target URL Payload"
// @Success 202 {object} APIResponse "Scraper job started successfully"
// @Failure 400 {object} ErrorResponse "Invalid request payload"
// @Failure 422 {object} ErrorResponse "Validation error"
// @Failure 500 {object} ErrorResponse "Failed to start scraper job"
// @Router /scraper/trigger [post]
func (h *ScraperHandler) TriggerScraper(c *gin.Context) {
	var req TriggerScraperRentalEstateRequest
	var validator = validator.New()

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload"})
		return
	}

	if errs := validator.ValidateStruct(req); len(errs) > 0 {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"errors": errs})
		return
	}

	err := h.usecase.ScraperRentalEstate(c.Request.Context(), req.TargetURL, req.StartPage, req.MaxPage)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to start scraper job"})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{
		"message": "Scraper job started successfully",
	})
}
