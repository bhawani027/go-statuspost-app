package repository

import "github.com/bhawani027/User/model"

var users []model.User
var nextID = 1

func SaveUser(user model.User) model.User {
	user.ID = uint(nextID)
	nextID++
	users = append(users, user)
	return user
}
func FindByUsername(username string) (*model.User, bool) {
	for i := range users {
		if users[i].Email == username {
			return &users[i], true
		}
	}
	return nil, false
}
