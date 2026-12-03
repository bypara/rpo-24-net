package models

import "errors"

var ErrUserNotFound = errors.New("user not found")

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Age  int    `json:"age"`
}

type ReqUser struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}
