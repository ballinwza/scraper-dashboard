package usecase

import (
	"context"
	"time"

	"github.com/ballinwza/scraper-dashboard/be/internal/domain"
	"github.com/ballinwza/scraper-dashboard/be/internal/repository/scraper"
	"github.com/ballinwza/scraper-dashboard/be/pkg/logger"
	"go.mongodb.org/mongo-driver/bson"
	"go.uber.org/zap"
)

const collectionName = "rental_estate"

type IScrapedRentalEstateUsecase interface {
	UpsertItems(ctx context.Context, targetURL string, startPage, maxPage int) error
}

type ScrapedRentalEstateUsecase struct {
	scraperRepo scraper.IDotpropertyScraperRepository
	mongodbRepo domain.GenericRepository[domain.RealEstateItem]
}

func NewScraperRentalEstateUsecase(
	scraperRepo scraper.IDotpropertyScraperRepository,
	mongodbRepo domain.GenericRepository[domain.RealEstateItem],
) IScrapedRentalEstateUsecase {
	return &ScrapedRentalEstateUsecase{
		scraperRepo: scraperRepo,
		mongodbRepo: mongodbRepo,
	}
}

// Implement UpsertItems
func (u *ScrapedRentalEstateUsecase) UpsertItems(ctx context.Context, targetURL string, startPage, maxPage int) error {
	if startPage == 0 {
		startPage = 1
	}

	if maxPage == 0 {
		maxPage = 1
	}

	// Scrapping
	items, err := u.scraperRepo.ScrapeMainPage(targetURL, startPage, maxPage)
	if err != nil {
		logger.Log.Error("Failed to run scraper job in usecase", zap.Error(err))
		return domain.ErrInternalServer
	}

	if len(items) == 0 {
		return domain.ErrInvalidInput
	}

	// Upsert
	now := time.Now()
	bulkModels := make([]domain.BulkUpsertModel, 0, len(items))

	for _, item := range items {
		if item.SourceURL == "" {
			continue
		}

		if item.CreatedAt.IsZero() {
			item.CreatedAt = now
		}
		item.UpdatedAt = now

		filter := bson.M{"source_url": item.SourceURL}

		update := bson.M{
			"$set": item,
		}

		bulkModels = append(bulkModels, domain.BulkUpsertModel{
			Filter: filter,
			Update: update,
		})
	}

	u.mongodbRepo.BulkUpsert(ctx, collectionName, bulkModels)

	logger.Log.Info("UpsertItems complete", zap.Int("total", len(items)))
	return nil
}
