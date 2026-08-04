package main

import (
	"context"
	"fmt"
	"log"
	"time"

	config "github.com/ballinwza/scraper-dashboard/be/config"
	_ "github.com/ballinwza/scraper-dashboard/be/docs"
	"github.com/ballinwza/scraper-dashboard/be/internal/delivery/http"
	"github.com/ballinwza/scraper-dashboard/be/internal/delivery/http/handler"
	"github.com/ballinwza/scraper-dashboard/be/internal/domain"
	"github.com/ballinwza/scraper-dashboard/be/internal/repository/mongodb"
	"github.com/ballinwza/scraper-dashboard/be/internal/repository/scraper"
	usecase_rental_estate "github.com/ballinwza/scraper-dashboard/be/internal/usecase/rental_estate"
	"github.com/ballinwza/scraper-dashboard/be/pkg/logger"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.uber.org/zap"
)

// @title           Scraper & Data Aggregator API
// @version         1.0
// @description     API Service สำหรับจัดการข้อมูล Scraping และแสดงผลบน Dashboard
// @host            localhost:8080
// @BasePath        /api/v1
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	// # Initialize ENV
	cfg, err := config.LoadConfig(".")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	log.Printf("⚙️ App initialized in [%s] mode", cfg.Environment)

	// # Initialize Logger
	logger.InitLogger(cfg.Environment)
	defer logger.Sync()

	logger.Info("🚀 Starting Scraper Backend Application...",
		zap.String("env", cfg.Environment),
		zap.String("port", cfg.ServerPort),
	)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// 2. Connect MongoDB
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(cfg.MongoURI))
	if err != nil {
		logger.Fatal("Failed to connect to MongoDB", zap.Error(err))
	}

	// Ping เพื่อเช็คว่าเชื่อมต่อได้จริงไหม
	if err := client.Ping(ctx, nil); err != nil {
		logger.Fatal("MongoDB ping failed", zap.Error(err))
	}

	// 3. ดึง *mongo.Database ออกมาจาก Client (ตัวแปร db จะเกิดขึ้นที่จุดนี้)
	db := client.Database("scraper_dashboard")

	// # Dependencies Injection setup
	mongoRealEstateRepo := mongodb.NewMongoGenericRepository[domain.RentalEstate](db)
	scraperRealEstateRepo := scraper.NewDotpropertyScraperRepository()

	// Usecases
	// scraperRentalEstateUsecase := usecase_rental_estate.NewScraperRentalEstateUsecase(scraperRealEstateRepo, mongoRealEstateRepo)
	rentalEstateUsecase := usecase_rental_estate.NewScraperRentalEstateUsecase(scraperRealEstateRepo, mongoRealEstateRepo)

	// Handlers
	scraperHandler := handler.NewScraperHandler(rentalEstateUsecase)
	rentalHandler := handler.NewRentalEstateHandler(rentalEstateUsecase)

	// # Initialize Router
	r := http.SetupRouter(
		scraperHandler,
		rentalHandler,
	)

	serverAddr := fmt.Sprintf(":%s", cfg.ServerPort)
	log.Printf("🚀 Server running on http://localhost%s", serverAddr)

	if err := r.Run(serverAddr); err != nil {
		log.Fatalf("Failed to run server: %v", err)
	}
}
