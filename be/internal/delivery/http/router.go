package http

import (
	handler "github.com/ballinwza/scraper-dashboard/be/internal/delivery/http/handler"
	middleware "github.com/ballinwza/scraper-dashboard/be/internal/delivery/http/middleware"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func SetupRouter(
	scraperHandler *handler.ScraperHandler,
	rentalEstateHandler *handler.RentalEstateHandler,
) *gin.Engine {
	r := gin.Default()

	r.Use(middleware.RequestLogger())
	r.Use(middleware.RecoveryMiddleware())
	r.Use(middleware.CORSMiddleware())

	r.GET("/docs/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// protectedAPI.Use(middleware.JWTAuthMiddleware(jwtSecret))
	api := r.Group("/api/v1")
	{
		scraperGroup := api.Group("/scraper")
		{
			scraperGroup.POST("/rental-estate", scraperHandler.ScraperRentalEstate)
		}

		rentalEstateGroup := api.Group("/rental")
		{
			rentalEstateGroup.GET("/estates", rentalEstateHandler.RentalEstates)
			rentalEstateGroup.GET("/estates/export", rentalEstateHandler.RentalEstateExportCSV)
			rentalEstateGroup.GET("/estate/:id", rentalEstateHandler.RentalEstateById)
			rentalEstateGroup.DELETE("/estate/:id", rentalEstateHandler.DeleteRentalEstateById)
		}
	}

	return r
}
