package models

import "time"

const DateLayout = "2006-01-02"

type User struct {
	ID   int32
	Name string
	DOB  time.Time
}

type UserWithAge struct {
	User User
	Age  int
}

type UserRequest struct {
	Name string `json:"name" validate:"required,min=2,max=100"`
	DOB  string `json:"dob" validate:"required,datetime=2006-01-02"`
}

type UserResponse struct {
	ID   int32  `json:"id"`
	Name string `json:"name"`
	DOB  string `json:"dob"`
}

type UserWithAgeResponse struct {
	ID   int32  `json:"id"`
	Name string `json:"name"`
	DOB  string `json:"dob"`
	Age  int    `json:"age"`
}

type ErrorBody struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Details map[string]string `json:"details,omitempty"`
}

type ErrorResponse struct {
	Error ErrorBody `json:"error"`
}

func NewUserResponse(user User) UserResponse {
	return UserResponse{
		ID:   user.ID,
		Name: user.Name,
		DOB:  user.DOB.Format(DateLayout),
	}
}

func NewUserWithAgeResponse(user UserWithAge) UserWithAgeResponse {
	return UserWithAgeResponse{
		ID:   user.User.ID,
		Name: user.User.Name,
		DOB:  user.User.DOB.Format(DateLayout),
		Age:  user.Age,
	}
}
