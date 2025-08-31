package userController

import (
	userService "challenge/internal/user/service"
	"challenge/models"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"net/http"
)

type UserFilter struct {
	Keyword string       `form:"keyword"`
	Query   models.Query `bson:"inline"`
}

func GetUsers(c *gin.Context) {
	var query UserFilter
	err := c.BindQuery(&query)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.Response{
			Status:  http.StatusBadRequest,
			Message: err.Error(),
		})
		return
	}

	filter := bson.M{}

	if query.Keyword != "" {
		filter["name"] = bson.M{"$regex": query.Keyword, "$options": "i"}
		filter["email"] = bson.M{"$regex": query.Keyword, "$options": "i"}
	}

	opts := options.Find().SetProjection(bson.M{"password": 0})

	results, pagination, err := userService.GetUsers(filter, opts, query.Query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.Response{
			Status:  http.StatusInternalServerError,
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.Response{
		Status:  http.StatusOK,
		Message: "success",
		Data: map[string]interface{}{
			"users":      results,
			"pagination": pagination,
		},
	})
}

func GetUser(c *gin.Context) {
	id := c.Param("id")

	result, err := userService.GetUser(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.Response{Status: http.StatusInternalServerError, Message: err.Error()})
		return
	}

	c.JSON(http.StatusOK, models.Response{Status: http.StatusOK, Message: "success", Data: result})
}

func CreateUser(c *gin.Context) {
	var user models.User
	err := c.BindJSON(&user)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.Response{Status: http.StatusBadRequest, Message: err.Error()})
		return
	}

	result, err := userService.CreateUser(&user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.Response{
			Status:  http.StatusInternalServerError,
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.Response{
		Status:  http.StatusOK,
		Message: "success",
		Data:    result,
	})
}

func UpdateUser(c *gin.Context) {
	id := c.Param("id")

	var request map[string]interface{}
	err := c.BindJSON(&request)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.Response{Status: http.StatusBadRequest, Message: err.Error()})
		return
	}

	result, err := userService.UpdateUser(id, request)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.Response{Status: http.StatusInternalServerError, Message: err.Error()})
		return
	}

	c.JSON(http.StatusOK, models.Response{Status: http.StatusOK, Message: "success", Data: result})
}

func DeleteUser(c *gin.Context) {
	id := c.Param("id")

	err := userService.DeleteUser(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.Response{Status: http.StatusInternalServerError, Message: err.Error()})
		return
	}

	c.JSON(http.StatusOK, models.Response{Status: http.StatusOK, Message: "success"})
}
