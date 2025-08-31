package userService

import (
	userRepository "challenge/internal/user/repository"
	"challenge/lib"
	"challenge/models"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"time"
)

func GetUsers(filter bson.M, opt *options.FindOptionsBuilder, query models.Query) ([]models.User, *models.Pagination, error) {
	if query.Page == 0 {
		query.Page = 1
	}

	return userRepository.GetUsers(filter, opt, query)
}

func GetUser(userId string) (*models.User, error) {
	return userRepository.GetUser(userId)
}

func CreateUser(user *models.User) (*models.User, error) {
	user.Id = uuid.New().String()
	user.Password = lib.HashAndSalt(user.Password)
	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()

	resUser, err := userRepository.CreateUser(*user)
	if err != nil {
		return nil, err
	}

	resUser.Password = ""

	return resUser, nil
}

func UpdateUser(id string, user map[string]interface{}) (*models.User, error) {
	user["updatedAt"] = time.Now()

	if user["password"] != nil {
		user["password"] = lib.HashAndSalt(user["password"].(string))
	}

	resUser, err := userRepository.UpdateUser(id, user)
	if err != nil {
		return nil, err
	}

	resUser.Password = ""

	return resUser, nil
}

func DeleteUser(id string) error {
	return userRepository.DeleteUser(id)
}
