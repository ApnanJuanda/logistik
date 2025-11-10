package customer

import (
	"errors"
	"fmt"
	"gorm.io/gorm"
	accountModel "lion_logistik/domain/api/account/model"
	"lion_logistik/domain/api/customer/model"
	"lion_logistik/domain/api/customer/repository"
	generalRepository "lion_logistik/domain/api/general/repository"
	"lion_logistik/lib/encrypt"
	"lion_logistik/lib/utils"
	"log"
	"net/http"
	"strings"
)

type CustomerServiceInterface interface {
	Register(req model.RegisterCustomerRequest) (responseCode int, err error)
	Login(req model.LoginRequest) (resp model.LoginResponse, responseCode int, err error)
	GetCustomerById(id string) (resp model.Customer, responseCode int, err error)
	UpdateCustomerById(id string, request model.UpdateRequest) (responseCode int, err error)
	DeleteCustomerById(id string) (responseCode int, err error)
}

type customerService struct {
	Repository  repository.CustomerRepositoryInterface
	GeneralRepo generalRepository.GeneralRepositoryInterface
}

func NewCustomerService(repository repository.CustomerRepositoryInterface, generalRepo generalRepository.GeneralRepositoryInterface) CustomerServiceInterface {
	return &customerService{
		Repository:  repository,
		GeneralRepo: generalRepo,
	}
}

func (s *customerService) Register(req model.RegisterCustomerRequest) (responseCode int, err error) {
	req.Email = strings.ToLower(req.Email)
	if _, err = s.Repository.Take([]string{"id"}, &model.Customer{Email: req.Email}); err == nil {
		responseCode = http.StatusBadRequest
		err = errors.New("email sudah digunakan")
		return
	}
	if req.Password != req.PasswordConfirmation {
		responseCode = http.StatusBadRequest
		err = errors.New("password tidak sesuai")
		return
	}
	encryptedPassword, err := encrypt.GenerateFromPassword(req.Password)
	if err != nil {
		log.Printf("ERROR GenerateFromPassword %v : %v", req.Email, err)
		responseCode = http.StatusInternalServerError
		return
	}
	seqNumber, err := s.GeneralRepo.GetDataSequence(nil, "CO")
	if err != nil {
		log.Printf("ERROR GetDataSeq customer %v : %v", req.Email, err)
		responseCode = http.StatusInternalServerError
		return
	}
	customerID := fmt.Sprintf("%s%04d", "CO", seqNumber)
	newCustomer := model.Customer{
		ID:                customerID,
		Name:              req.Name,
		Email:             req.Email,
		Phone:             req.Phone,
		EncryptedPassword: encryptedPassword,
		CreatedAt:         utils.GetLocaltime(),
		CreatedBy:         req.Email,
	}
	err = s.Repository.CreateCustomer(newCustomer)
	if err != nil {
		log.Printf("ERROR CreateAccount customer %v : %v", req.Email, err)
		responseCode = http.StatusInternalServerError
		return
	}
	responseCode = http.StatusOK
	return
}

func (s *customerService) Login(req model.LoginRequest) (resp model.LoginResponse, responseCode int, err error) {
	var Customer model.Customer
	req.Email = strings.ToLower(req.Email)

	Customer, err = s.Repository.Take([]string{"id", "email", "encrypted_password", "name"},
		&model.Customer{Email: req.Email})
	if err != nil {
		log.Printf("ERROR GetAccount seller %v : %v", req.Email, err)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			responseCode = http.StatusBadRequest
			err = errors.New("customer is not found")
			return
		}
		responseCode = http.StatusInternalServerError
		return
	}
	if err = encrypt.CompareHashAndPassword(&Customer.EncryptedPassword, &req.Password); err != nil {
		log.Printf("ERROR Login seller %v : %v", req.Email, err)
		responseCode = http.StatusBadRequest
		err = errors.New("incorrect password")
		return
	}
	account := accountModel.Account{
		Id:    Customer.ID,
		Name:  Customer.Name,
		Email: Customer.Email,
	}
	token, err := encrypt.GenerateTokenLogin(account)
	if err != nil {
		log.Printf("ERROR Login seller %v : %v", req.Email, err)
		responseCode = http.StatusInternalServerError
		return
	}
	resp.Token = token
	responseCode = http.StatusOK
	return
}

func (s *customerService) GetCustomerById(id string) (resp model.Customer, responseCode int, err error) {
	resp, err = s.Repository.GetCustomerById(id)
	if err != nil {
		responseCode = http.StatusInternalServerError
		return
	}
	responseCode = http.StatusOK
	return
}

func (s *customerService) UpdateCustomerById(id string, request model.UpdateRequest) (responseCode int, err error) {
	customer, err := s.Repository.GetCustomerById(id)
	if err != nil {
		return http.StatusInternalServerError, err
	}
	customer.Name = request.Name
	customer.Phone = request.Phone

	err = s.Repository.UpdateCustomerById(&customer)
	if err != nil {
		responseCode = http.StatusInternalServerError
		return
	}
	responseCode = http.StatusOK
	return
}

func (s *customerService) DeleteCustomerById(id string) (responseCode int, err error) {
	err = s.Repository.DeleteCustomerById(id)
	if err != nil {
		responseCode = http.StatusInternalServerError
		return
	}
	responseCode = http.StatusOK
	return
}
