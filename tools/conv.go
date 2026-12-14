package tools

import "myapp/graph/model"

func ToUserPublic(user model.User) model.UserPublic {
	return model.UserPublic{
		ID:   user.ID,
		Nama: user.Nama,
	}
}
