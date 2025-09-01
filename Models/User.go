package Models

import (
	"errors"
	"example.com/rest-api/DB"
	"example.com/rest-api/utilites"
)

type User struct {
	ID       int64
	Name     string `binding:"required"`
	Email    string `binding:"required"`
	Password string `binding:"required"`
}

type UserLogin struct {
	ID       int64
	Name     string
	Email    string `binding:"required"`
	Password string `binding:"required"`
}

func (user User) Create() error {
	query := `INSERT INTO users(name , email , password) VALUES (?, ?, ?)`
	var hashedPassword string
	stmt, err := DB.DB.Prepare(query)
	if err != nil {
		return err
	}
	hashedPassword, err = utilites.EncryptPassword(user.Password)
	if err != nil {
		return err
	}

	_, err = stmt.Exec(user.Name, user.Email, hashedPassword)
	if err != nil {
		return err
	}
	return nil
}

func (user *UserLogin) Login() error {
	query := `SELECT id, name ,password FROM users WHERE email = ?`
	row := DB.DB.QueryRow(query, user.Email)
	var retrivedPassword string
	err := row.Scan(&user.ID, &user.Name, &retrivedPassword)
	if err != nil {
		return err
	}
	result := utilites.CheckPassword(user.Password, retrivedPassword)
	if !result {
		return errors.New("invalid password")
	}
	return nil
}
