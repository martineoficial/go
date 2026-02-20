package model

import (
	"crypto/md5"
	"encoding/hex"

	"github.com/martineoficial/go.git/src/controller/model/response"
)

type UserDomainInterface interface {
	GetEmail() string
	GetPassword() string
	GetName() string
	GetAge() int8
	GetUser() response.UserResponse

	EncryptPassword()
}

func NewUserDomain(
	email, password, name string,
	age int8,
) *userDomain {
	return &userDomain{
		email, password, name, age,
	}
}

type userDomain struct {
	email, password, name string
	age                   int8
}

func (ud *userDomain) GetEmail() string {
	return ud.email
}

func (ud *userDomain) GetPassword() string {
	return ud.password
}

func (ud *userDomain) GetName() string {
	return ud.name
}

func (ud *userDomain) GetAge() int8 {
	return ud.age
}

func (ud *userDomain) GetUser() response.UserResponse {
	return response.UserResponse{
		Email: ud.email,
		Name:  ud.name,
		Age:   ud.age,
	}
}

func (ud *userDomain) EncryptPassword() {
	hash := md5.New()
	defer hash.Reset()
	hash.Write([]byte(ud.password))
	ud.password = hex.EncodeToString(hash.Sum(nil))
}
