package api

import (
	"fmt"
	"strconv"

	"gin-demo/model"
	"github.com/gin-gonic/gin"
)

type Customer struct {
}

func (cu *Customer) GetAll(c *gin.Context) {
	var customer model.Customer
	ans := customer.GetAll()
	c.JSON(200, gin.H{
		"message": "查询所有用户",
		"data":    ans,
	})
}

func (cu *Customer) CreateCustomer(c *gin.Context) {
	var param model.CustomerCreateParams
	if err := c.ShouldBind(&param); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	var customer model.Customer
	customer.Create(&param)
	c.JSON(200, gin.H{
		"message": "创建用户成功",
	})
}

func (cu *Customer) UpdateCustomer(c *gin.Context) {
	// id路径参数
	id, _ := strconv.Atoi(c.Param("id"))

	// json参数
	var param model.CustomerUpdateParams
	if err := c.ShouldBind(&param); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	var customer model.Customer
	customer.Update(&param, id)
	c.JSON(200, gin.H{
		"message": "更新用户成功",
		"id":      id,
	})
}

func (cu *Customer) DeleteCustomer(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var customer model.Customer
	customer.Delete(id)
	c.JSON(200, gin.H{
		"message": "删除用户成功",
	})
}

func (cu *Customer) DeleteCustomerList(c *gin.Context) {
	var param model.CustomerDeleteParam
	fmt.Println(param)
	if err := c.ShouldBind(&param); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	fmt.Println(param)
	var customer model.Customer
	customer.DeleteList(&param)
	c.JSON(200, gin.H{"message": "删除多选成功"})
}
