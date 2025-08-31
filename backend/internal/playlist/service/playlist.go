package playlistService

import (
	playlistRepository "challenge/internal/playlist/repository"
	"challenge/models"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"time"
)

func GetPlaylists(filter bson.M, opt *options.FindOptionsBuilder, query models.Query) ([]models.Playlist, *models.Pagination, error) {
	if query.Page == 0 {
		query.Page = 1
	}

	return playlistRepository.GetPlaylists(filter, opt, query)
}

func GetPlaylist(id string) (*models.Playlist, error) {
	return playlistRepository.GetPlaylist(id)
}

func CreatePlaylist(user *models.Playlist) (*models.Playlist, error) {
	user.Id = uuid.New().String()
	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()

	resUser, err := playlistRepository.CreatePlaylist(*user)
	if err != nil {
		return nil, err
	}

	return resUser, nil
}

func UpdatePlaylist(id string, user map[string]interface{}) (*models.Playlist, error) {
	user["updatedAt"] = time.Now()

	resUser, err := playlistRepository.UpdatePlaylist(id, user)
	if err != nil {
		return nil, err
	}
	
	return resUser, nil
}

func DeletePlaylist(id string) error {
	return playlistRepository.DeletePlaylist(id)
}
