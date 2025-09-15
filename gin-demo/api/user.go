package api

import (
	"strconv"

	"gin-demo/model"
	"github.com/gin-gonic/gin"
)

type User struct {
}

func (u *User) FindAllUsers(c *gin.Context) {
	var user model.User
	ans := user.GetAll()
	c.JSON(200, gin.H{
		"code":    200,
		"message": "查询成功",
		"data":    ans,
	})
}

func (u *User) FindUserById(c *gin.Context) {
	var user model.User
	id, _ := strconv.Atoi(c.Param("id"))
	ans := user.GetById(id)
	c.JSON(200, gin.H{
		"code":    200,
		"massage": "查询成功",
		"data":    ans,
	})
}

func (u *User) UpdateUser(c *gin.Context) {
	var user model.User
	// id路径参数
	id, _ := strconv.Atoi(c.Param("id"))
	ans := user.GetById(id)
	if ans.ID == 0 {
		c.JSON(404, gin.H{"message": "id未找到"})
		return
	}

	// 绑定json参数
	if err := c.ShouldBind(&ans); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	// sql
	ans.Update()
	c.JSON(200, gin.H{
		"code":    200,
		"message": "更新成功",
		"id":      ans.ID,
	})
}
