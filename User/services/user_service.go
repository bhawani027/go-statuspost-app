package services

import (
	"errors"

	"github.com/bhawani027/User/model"
	"github.com/bhawani027/User/repository"
	util "github.com/bhawani027/User/utils"
)

func RegisterUser(username, password, firstname string, lastname string) (model.User, error) {
	if _, exists := repository.FindByUsername(username); exists {
		return model.User{}, errors.New("User already exists")
	}
	hashed := util.HashPassword(password)

	user := model.User{

		Email:     username,
		Firstname: firstname,
		Lastname:  lastname,
		Password:  hashed,
	}
	return repository.SaveUser(user), nil
}

func LoginUser(username, password string) (model.User, error) {
	user, exists := repository.FindByUsername(username)
	if !exists {

		return model.User{}, errors.New("user not found")
	}

	if !util.CheckPasswordHash(password, user.Password) {
		return model.User{}, errors.New("Invalid Credentials")

	}
	return *user, nil
}
