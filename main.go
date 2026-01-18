package main

import (
	"fmt"

	"github.com/cl0ky/external-packages-go/model"
	"github.com/cl0ky/external-packages-go/utils"
)

func main() {
	user := model.User{
		ID:    1,
		Name:  "arya",
		Email: "arya@mail.com",
	}

	user.Name = utils.ToUpperName(user.Name)

	fmt.Println(user)
}
