package models

type Playlist struct {
	Id        string `json:"id" bson:"id"`
	Title     string `json:"title" bson:"title"`
	BasicDate `bson:",inline"`
}
