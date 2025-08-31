package playlistApi

import (
	playlistController "challenge/internal/playlist/controller"
	"github.com/gin-gonic/gin"
)

func RegisterPlaylistRoutes(r *gin.Engine) {
	playlistGroup := r.Group("/api/playlists")
	{
		playlistGroup.GET("", playlistController.GetPlaylists)
		playlistGroup.POST("", playlistController.CreatePlaylist)
		playlistGroup.GET("/:id", playlistController.GetPlaylist)
		playlistGroup.PATCH("/:id", playlistController.UpdatePlaylist)
		playlistGroup.DELETE("/:id", playlistController.DeletePlaylist)
	}
}
