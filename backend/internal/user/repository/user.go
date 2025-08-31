package userRepository

import (
	"challenge/config/mongo"
	"challenge/models"
	"context"
	"errors"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"strconv"
	"strings"
)

const UserCollection = "users"

func GetUsers(filter bson.M, opts *options.FindOptionsBuilder, query models.Query) ([]models.User, *models.Pagination, error) {
	opts.SetSkip(int64(query.Page * query.Limit))
	opts.SetLimit(int64(query.Limit))

	if query.Sort != "" {
		splitSort := strings.Split(query.Sort, ",")
		sortValue, _ := strconv.ParseInt(splitSort[1], 10, 64)
		sortOptions := bson.D{{Key: splitSort[0], Value: sortValue}}
		opts.SetSort(sortOptions)
	}

	cursor, err := mongo.Database.Collection(UserCollection).Find(context.Background(), filter, opts)
	if err != nil {
		return nil, nil, err
	}

	var results []models.User
	if err = cursor.All(context.Background(), &results); err != nil {
		return nil, nil, err
	}

	count, err := mongo.Database.Collection(UserCollection).CountDocuments(context.TODO(), filter)
	if err != nil {
		return nil, nil, err
	}

	totalPage := 1
	if query.Limit > 0 {
		totalPage = int((count + int64(query.Limit) - 1) / int64(query.Limit))
	}

	pagination := &models.Pagination{
		Page:       query.Page,
		Limit:      query.Limit,
		TotalPage:  totalPage,
		TotalCount: int(count),
	}

	return results, pagination, nil
}

func CreateUser(request models.User) (*models.User, error) {
	_, err := mongo.Database.Collection(UserCollection).InsertOne(context.Background(), request)
	if err != nil {
		return nil, err
	}

	return &request, nil
}

func GetUser(id string) (*models.User, error) {
	var data models.User
	err := mongo.Database.
		Collection(UserCollection).
		FindOne(context.Background(), bson.D{{Key: "id", Value: id}}).
		Decode(&data)
	if err != nil {
		return nil, err
	}

	return &data, nil
}

func UpdateUser(id string, request interface{}) (*models.User, error) {
	filters := bson.M{"id": id}

	res := mongo.Database.Collection(UserCollection).
		FindOneAndUpdate(context.Background(), filters, bson.M{"$set": request}, options.FindOneAndUpdate().SetReturnDocument(options.After))
	if res == nil {
		return nil, errors.New("data not found")
	}

	var data models.User
	err := res.Decode(&data)
	if err != nil {
		return nil, err
	}

	return &data, nil
}

func DeleteUser(id string) error {
	_, err := mongo.Database.Collection(UserCollection).DeleteOne(context.Background(), bson.M{"id": id})
	if err != nil {
		return err
	}
	return nil
}
