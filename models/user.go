package models

import (
	"errors"
	"fmt"
	"log"

	"github.com/SamandarMadaliev/booking-system/database"
	"github.com/SamandarMadaliev/booking-system/utils"
)

type User struct {
	Id       int64  `json:"id"`
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (u *User) Save() error {
	query := "INSERT INTO users (email, password) VALUES (?, ?)"
	stmt, err := database.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()
	hashedPassword, err := utils.HashPassword(u.Password)
	if err != nil {
		return err
	}
	result, err := stmt.Exec(u.Email, hashedPassword)
	if err != nil {
		return err
	}
	u.Id, err = result.LastInsertId()
	return err
}

func (u *User) ValidateCredentials() error {
	query := "SELECT id, password FROM users WHERE email=?"
	row, err := database.DB.Query(query, u.Email)
	if err != nil {
		fmt.Println("Database Connection error")
		return err
	}
	defer row.Close()
	if row.Next() {
		var retrievedPassword string
		err = row.Scan(&u.Id, &retrievedPassword)
		if err != nil {
			fmt.Println("Error scanning the row")
			return err
		}
		isValidPassword := utils.CheckPasswordHash(u.Password, retrievedPassword)
		log.Println(fmt.Sprintf("Password: %v", isValidPassword))
		if !isValidPassword {
			return errors.New("invalid password given")
		}
		return nil

	}
	return errors.New("no data row found")
}
