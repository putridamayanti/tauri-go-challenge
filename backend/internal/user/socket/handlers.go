package userHandlers

import (
	userController "challenge/internal/user/controller"
	userService "challenge/internal/user/service"
	"challenge/models"
	"encoding/json"
	"fmt"
	socketio "github.com/googollee/go-socket.io"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"log"
	"reflect"
)

func RegisterUserHandlers(s *socketio.Server) {
	s.OnEvent("/", "user:list", func(c socketio.Conn, data interface{}) string {
		log.Println("Received user:list event with payload:", data)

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

		opts := options.Find().SetProjection(bson.M{"password": 0})

		results, pagination, err := userService.GetUsers(filter, opts, query.Query)
		if err != nil {
			log.Println("Error line 46: ", err)
			return ""
		}

		d, _ := json.Marshal(map[string]interface{}{
			"users":      results,
			"pagination": pagination,
		})

		return string(d)
	})

	s.OnEvent("/", "user:one", func(c socketio.Conn, id interface{}) string {
		log.Println("Received user:one event with payload:", id)
		log.Println("data type user one", reflect.TypeOf(id))

		if reflect.TypeOf(id).Name() != "string" {
			return ""
		}

		result, err := userService.GetUser(id.(string))
		if err != nil {
			return ""
		}

		b, _ := json.Marshal(result)

		return string(b)
	})

	s.OnEvent("/", "user:create", func(c socketio.Conn, data map[string]interface{}) string {
		log.Println("Received user:create event with payload:", data)

		var request models.User
		a, _ := json.Marshal(data)
		err := json.Unmarshal(a, &request)
		if err != nil {
			return ""
		}

		result, err := userService.CreateUser(&request)
		if err != nil {
			return ""
		}

		b, _ := json.Marshal(result)

		return string(b)
	})

	s.OnEvent("/", "user:update", func(c socketio.Conn, data map[string]interface{}) string {
		log.Println("Received user:update event with payload:", data)

		if data["id"] == nil {
			return ""
		}

		result, err := userService.UpdateUser(fmt.Sprint(data["id"]), data)
		if err != nil {
			return ""
		}

		b, _ := json.Marshal(result)

		return string(b)
	})

	s.OnEvent("/", "user:delete", func(c socketio.Conn, id string) string {
		err := userService.DeleteUser(id)
		if err != nil {
			return ""
		}

		return "success"
	})

}
