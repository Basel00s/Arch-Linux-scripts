package main

import (
	"encoding/json"
	"fmt"
)

type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Admin bool   `json:"admin"`
}

func (u User) Label() string {
	role := "user"
	if u.Admin {
		role = "administrator"
	}
	return fmt.Sprintf("%s (%s)", u.Name, role)
}

func (u *User) Rename(name string) {
	u.Name = name
}

func main() {
	user := User{ID: 1, Name: "Basel", Admin: true}
	fmt.Println(user.Label())

	user.Rename("Basel S.")
	fmt.Println(user.Label())

	data, err := json.Marshal(user)
	if err != nil {
		panic(err)
	}
	fmt.Println(string(data))

	var decoded User
	if err := json.Unmarshal(data, &decoded); err != nil {
		panic(err)
	}
	fmt.Println(decoded)
}
