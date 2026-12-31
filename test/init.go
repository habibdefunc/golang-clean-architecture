package test

import (
	"log/slog"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/habibdefunc/golang-clean-architecture/internal/config"
	"github.com/habibdefunc/golang-clean-architecture/internal/entity"
	"github.com/spf13/viper"
	"gorm.io/gorm"
)

var (
	app         *fiber.App
	db          *gorm.DB
	viperConfig *viper.Viper
	log         *slog.Logger
	validate    *validator.Validate
)

func init() {
	viperConfig = config.NewViper()
	log, _ = config.NewLogger(viperConfig)
	validate = config.NewValidator()
	app = config.NewFiber(viperConfig, log)
	db = config.NewDatabase(viperConfig, log)

	config.Bootstrap(&config.BootstrapConfig{
		DB:       db,
		App:      app,
		Log:      log,
		Validate: validate,
		Config:   viperConfig,
	})
}

func ClearExamples() {
	if db == nil {
		return
	}
	if err := db.Where("1 = 1").Delete(&entity.Example{}).Error; err != nil {
		log.Error("failed to clear examples table", slog.Any("error", err))
	}
}
