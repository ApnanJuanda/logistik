package collection

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"lion_logistik/app/controller/customer"
	"lion_logistik/lib/middleware"
)

func ApiRouter(db *gorm.DB, api *gin.RouterGroup) {
	customerCtrl := customer.NewCustomerController(db)
	customerGroup := api.Group("customer")
	{
		customerGroup.POST("/register", customerCtrl.Register)
		customerGroup.POST("/login", customerCtrl.Login)
		customerGroup.GET("/:id", middleware.WithAuh(), customerCtrl.GetCustomerById)
		customerGroup.PUT("/:id", middleware.WithAuh(), customerCtrl.UpdateCustomerById)
		customerGroup.DELETE("/:id", middleware.WithAuh(), customerCtrl.DeleteCustomerById)
	}
}
