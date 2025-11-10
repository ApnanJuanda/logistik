package repository

import (
	"gorm.io/gorm"
	"lion_logistik/domain/api/customer/model"
)

type CustomerRepositoryInterface interface {
	CreateCustomer(data model.Customer) (err error)
	GetCustomerById(id string) (resp model.Customer, err error)
	UpdateCustomerById(data *model.Customer) (err error)
	DeleteCustomerById(id string) (err error)
	Take(selectParams []string, conditions interface{}) (resp model.Customer, err error)
}

type customerRepository struct {
	DB *gorm.DB
}

func NewCustomerRepository(DB *gorm.DB) CustomerRepositoryInterface {
	return &customerRepository{
		DB: DB,
	}
}

func (r *customerRepository) CreateCustomer(data model.Customer) (err error) {
	err = r.DB.Create(&data).Error
	return
}

func (r *customerRepository) GetCustomerById(id string) (data model.Customer, err error) {
	err = r.DB.Table("customers").Where("id = ?", id).First(&data).Error
	return
}

func (r *customerRepository) UpdateCustomerById(data *model.Customer) (err error) {
	err = r.DB.Table("customers").Save(&data).Error
	return
}

func (r *customerRepository) DeleteCustomerById(id string) (err error) {
	err = r.DB.Table("customers").Where("id = ?", id).Delete(model.Customer{}).Error
	return
}

func (r *customerRepository) Take(selectParams []string, conditions interface{}) (resp model.Customer, err error) {
	err = r.DB.Select(selectParams).Take(&resp, conditions).Error
	return
}
