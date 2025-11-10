package config

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"lion_logistik/config/collection"
)

func Router(DB *gorm.DB) error {
	router := gin.Default()
	corsConfig(router)

	api := router.Group("/api")
	collection.ApiRouter(DB, api)

	if err := router.Run(); err != nil {
		return err
	}
	return nil
}
