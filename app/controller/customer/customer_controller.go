package customer

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"lion_logistik/domain/api/customer"
	"lion_logistik/domain/api/customer/model"
	"lion_logistik/domain/api/customer/repository"
	generalRepository "lion_logistik/domain/api/general/repository"
	"lion_logistik/lib/form"
	"lion_logistik/lib/response"
	"net/http"
	"strings"
)

type customerController struct {
	CustomerService customer.CustomerServiceInterface
}

func NewCustomerController(db *gorm.DB) *customerController {
	return &customerController{
		CustomerService: customer.NewCustomerService(repository.NewCustomerRepository(db), generalRepository.NewGeneralRepository(db)),
	}
}

func (c *customerController) Register(ctx *gin.Context) {
	var reqBody model.RegisterCustomerRequest
	if err := ctx.ShouldBindJSON(&reqBody); err != nil {
		response.Error(ctx, http.StatusBadRequest, err.Error())
		return
	}
	if len(reqBody.Password) < 8 {
		response.Error(ctx, http.StatusBadRequest, "password tidak valid")
		return
	}
	if len(reqBody.Password) > 50 { //validate max 50 char SN-738
		response.Error(ctx, http.StatusBadRequest, "password tidak valid")
		return
	}
	checkNewPassword := form.ValidatePassword(reqBody.Password)
	if !checkNewPassword {
		response.Error(ctx, http.StatusBadRequest, "password tidak valid")
		return
	}
	reqBody.Email = strings.ReplaceAll(reqBody.Email, " ", "") // trim space in email
	responseCode, err := c.CustomerService.Register(reqBody)
	if err != nil {
		response.Error(ctx, responseCode, err.Error())
		return
	}
	response.Json(ctx, responseCode, nil)
}

func (c *customerController) Login(ctx *gin.Context) {
	var reqBody model.LoginRequest
	if err := ctx.ShouldBindJSON(&reqBody); err != nil {
		response.Error(ctx, http.StatusBadRequest, err.Error())
		return
	}
	reqBody.Email = strings.ReplaceAll(reqBody.Email, " ", "")
	resBody, statusCode, err := c.CustomerService.Login(reqBody)
	if err != nil {
		response.Error(ctx, statusCode, err.Error())
		return
	}
	response.Json(ctx, statusCode, resBody)
}

func (c *customerController) GetCustomerById(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		response.Error(ctx, http.StatusBadRequest, "invalid value")
		return
	}
	data, responseCode, err := c.CustomerService.GetCustomerById(id)
	if err != nil {
		response.Error(ctx, responseCode, err.Error())
		return
	}
	response.Json(ctx, responseCode, data)
}

func (c *customerController) UpdateCustomerById(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		response.Error(ctx, http.StatusBadRequest, "invalid value")
		return
	}
	var reqBody model.UpdateRequest
	if err := ctx.ShouldBindJSON(&reqBody); err != nil {
		response.Error(ctx, http.StatusBadRequest, err.Error())
		return
	}
	responseCode, err := c.CustomerService.UpdateCustomerById(id, reqBody)
	if err != nil {
		response.Error(ctx, responseCode, err.Error())
		return
	}
	response.Json(ctx, responseCode, "")
}

func (c *customerController) DeleteCustomerById(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		response.Error(ctx, http.StatusBadRequest, "invalid value")
		return
	}
	responseCode, err := c.CustomerService.DeleteCustomerById(id)
	if err != nil {
		response.Error(ctx, responseCode, err.Error())
		return
	}
	response.Json(ctx, responseCode, "")
}
