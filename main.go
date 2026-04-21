package main

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type User struct {
	ID   int    `json:id`
	Name string `json:"id"`
	Age  int    `json:"age"`
}

var users = []User{
	{ID: 1, Name: "Nurbolot", Age: 25},
	{ID: 2, Name: "Daniar", Age: 23},
}

func main() {
	r := gin.Default()
	
	r.GET("/", )
	r.GET("/users", getUsers)
	r.GET("/users/:id", getUser)

	fmt.Println("Запущен на порте 8080")
	r.Run(":8080")
}

func getUsers(c *gin.Context){
	c.JSON(http.StatusOK,users)
}


func getUser(c *gin.Context){
	id ,_:= strconv.Atoi(c.Param("id"))

	for _,user := range users{
		if user.ID == id {
			c.JSON(http.StatusOK,user)
			return
		}
	}

	c.JSON(http.StatusNotFound,gin.H{
		"error": "user not found",
	})
}


