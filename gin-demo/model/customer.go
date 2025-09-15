package model

import "gorm.io/gorm"

type Customer struct {
	gorm.Model
	Name    string `grom:"column:name;" json:"name"`
	State   string `grom:"column:state" json:"state"`
	Address string `grom:"column:address" json:"address"`
}

type CustomerCreateParams struct {
	Name    string `json:"name" binding:"required"`
	State   string `json:"state" binding:"-"`
	Address string `json:"address" binding:"-"`
}

type CustomerUpdateParams struct {
	ID      int    `json:"id" binding:"-"`
	Name    string `json:"name" binding:"-"`
	State   string `json:"state" binding:"-"`
	Address string `json:"address" binding:"-"`
}

type CustomerDeleteParam struct {
	Ids []int `json:"ids" binding:"required"`
}

func (cu *Customer) GetAll() *[]Customer {
	var customer []Customer
	// DB.Raw("select * from customer").Scan(&customer)
	DB.Find(&customer)
	return &customer
}

func (cu *Customer) GetOne(id int) *Customer {
	var customer Customer
	DB.Raw("select * from customer where id = ?", id).Scan(&customer)
	return &customer
}

func (cu *Customer) Create(param *CustomerCreateParams) {
	customer := Customer{
		Name:    param.Name,
		State:   param.State,
		Address: param.Address,
	}

	DB.Create(&customer)
}

func (cu *Customer) Update(param *CustomerUpdateParams, id int) {
	customer := Customer{
		Name:    param.Name,
		State:   param.State,
		Address: param.Address,
	}

	DB.Where("id = ?", id).Updates(&customer)

	// var customer Customer
	// DB.Raw("update customer set name = ?, state = ?, address = ?, updated_at = ? where id = ?", param.Name, param.State, param.Address, time.Now(), id).Scan(&customer)
	// return &customer
}

func (cu *Customer) Delete(id int) {
	DB.Exec("delete from customer where id = ?", id)
}

func (cu *Customer) DeleteList(param *CustomerDeleteParam) {
	DB.Exec("delete from customer where id in ?", param.Ids)
}
