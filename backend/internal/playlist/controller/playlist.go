package playlistController

import (
	playlistService "challenge/internal/playlist/service"
	"challenge/models"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"net/http"
)

type PlaylistFilter struct {
	Keyword string       `form:"keyword"`
	Query   models.Query `bson:"inline"`
}

func GetPlaylists(c *gin.Context) {
	var query PlaylistFilter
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

	results, pagination, err := playlistService.GetPlaylists(filter, opts, query.Query)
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
			"playlists":  results,
			"pagination": pagination,
		},
	})
}
func GetPlaylist(c *gin.Context) {
	id := c.Param("id")

	result, err := playlistService.GetPlaylist(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.Response{Status: http.StatusInternalServerError, Message: err.Error()})
		return
	}

	c.JSON(http.StatusOK, models.Response{Status: http.StatusOK, Message: "success", Data: result})
}

func CreatePlaylist(c *gin.Context) {
	var request models.Playlist
	err := c.BindJSON(&request)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.Response{Status: http.StatusBadRequest, Message: err.Error()})
		return
	}

	result, err := playlistService.CreatePlaylist(&request)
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

func UpdatePlaylist(c *gin.Context) {
	id := c.Param("id")

	var request map[string]interface{}
	err := c.BindJSON(&request)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.Response{Status: http.StatusBadRequest, Message: err.Error()})
		return
	}

	result, err := playlistService.UpdatePlaylist(id, request)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.Response{Status: http.StatusInternalServerError, Message: err.Error()})
		return
	}

	c.JSON(http.StatusOK, models.Response{Status: http.StatusOK, Message: "success", Data: result})
}

func DeletePlaylist(c *gin.Context) {
	id := c.Param("id")

	err := playlistService.DeletePlaylist(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.Response{Status: http.StatusInternalServerError, Message: err.Error()})
		return
	}

	c.JSON(http.StatusOK, models.Response{Status: http.StatusOK, Message: "success"})
}
