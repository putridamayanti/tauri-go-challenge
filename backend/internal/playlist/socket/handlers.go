package playlistHandlers

import (
	playlistService "challenge/internal/playlist/service"
	userController "challenge/internal/user/controller"
	"challenge/models"
	"encoding/json"
	"fmt"
	socketio "github.com/googollee/go-socket.io"
	"go.mongodb.org/mongo-driver/v2/bson"
	"log"
	"reflect"
)

func RegisterPlaylistHandlers(s *socketio.Server) {
	s.OnEvent("/", "playlist:list", func(c socketio.Conn, data interface{}) string {
		log.Println("Received playlist:list event with payload:", data)

		var query userController.UserFilter
		log.Println("data type", reflect.TypeOf(data))
		switch v := data.(type) {
		case map[string]interface{}:
			b, _ := json.Marshal(v)
			if err := json.Unmarshal(b, &query); err != nil {
				log.Println("Error mapping:", err)
				return ""
			}
		case string:
			if err := json.Unmarshal([]byte(v), &query); err != nil {
				log.Println("Error decoding:", err)
				return ""
			}
		default:
			log.Println("Unexpected payload type:", v)
			return ""
		}

		filter := bson.M{}

		if query.Keyword != "" {
			filter["name"] = bson.M{"$regex": query.Keyword, "$options": "i"}
			filter["email"] = bson.M{"$regex": query.Keyword, "$options": "i"}
		}

		results, pagination, err := playlistService.GetPlaylists(filter, nil, query.Query)
		if err != nil {
			log.Println("Error line 50: ", err)
			return ""
		}

		b, _ := json.Marshal(map[string]interface{}{
			"playlists":  results,
			"pagination": pagination,
		})

		return string(b)
	})

	s.OnEvent("/", "playlist:one", func(c socketio.Conn, id interface{}) string {
		log.Println("Received playlist:one event with payload:", id)
		log.Println("data type user one", reflect.TypeOf(id))

		if reflect.TypeOf(id).Name() != "string" {
			return ""
		}

		result, err := playlistService.GetPlaylist(id.(string))
		if err != nil {
			return ""
		}

		b, _ := json.Marshal(result)

		return string(b)
	})

	s.OnEvent("/", "playlist:create", func(c socketio.Conn, data map[string]interface{}) string {
		log.Println("Received playlist:create event with payload:", data)

		var request models.Playlist
		a, _ := json.Marshal(data)
		err := json.Unmarshal(a, &request)
		if err != nil {
			return ""
		}

		result, err := playlistService.CreatePlaylist(&request)
		if err != nil {
			return ""
		}

		b, _ := json.Marshal(result)

		return string(b)
	})

	s.OnEvent("/", "playlist:update", func(c socketio.Conn, data map[string]interface{}) string {
		log.Println("Received playlist:update event with payload:", data)

		if data["id"] == nil {
			return ""
		}

		result, err := playlistService.UpdatePlaylist(fmt.Sprint(data["id"]), data)
		if err != nil {
			return ""
		}

		b, _ := json.Marshal(result)

		return string(b)
	})

	s.OnEvent("/", "playlist:delete", func(c socketio.Conn, id string) string {
		err := playlistService.DeletePlaylist(id)
		if err != nil {
			return ""
		}

		return "success"
	})
}
