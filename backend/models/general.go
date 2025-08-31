package models

import "time"

type BasicDate struct {
	CreatedAt time.Time `json:"createdAt" bson:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt" bson:"updatedAt"`
}

type Query struct {
	Sort  string `json:"sort" form:"sort"` // Format: <field>,<value> e.g. createdAt,-1
	Limit int    `json:"limit" form:"limit" default:"50"`
	Page  int    `json:"page" form:"page" default:"1"`
}

type Pagination struct {
	Page       int `json:"page" default:"1"`
	Limit      int `json:"limit" default:"50"`
	TotalPage  int `json:"totalPage"`
	TotalCount int `json:"totalCount"`
}

type ResponseData struct {
	Data       interface{} `json:"data"`
	Pagination Pagination  `json:"pagination"`
}

type Response struct {
	Status  int         `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}
