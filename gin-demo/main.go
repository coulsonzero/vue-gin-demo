package main

import (
	"gin-demo/api"
	"gin-demo/middleware"
	"gin-demo/model"
	"github.com/gin-gonic/gin"
)

func main() {
	db := model.InitMysql()
	defer model.CloseMysql(db)

	r := gin.Default()
	// Cors跨域
	r.Use(middleware.Cors(), gin.Recovery())

	r.GET("/ping", func(c *gin.Context) {
		c.String(200, "pong")
	})

	var userApi api.User
	r.GET("/user", userApi.FindAllUsers)
	r.GET("/user/:id", userApi.FindUserById)
	r.POST("/user/:id", userApi.UpdateUser)

	var customerApi api.Customer
	r.GET("/customer", customerApi.GetAll)
	r.POST("/customer", customerApi.CreateCustomer)
	r.PUT("/customer/:id", customerApi.UpdateCustomer)
	r.DELETE("/customer/:id", customerApi.DeleteCustomer)
	r.DELETE("/customer", customerApi.DeleteCustomerList)

	r.Run(":8080")
}
