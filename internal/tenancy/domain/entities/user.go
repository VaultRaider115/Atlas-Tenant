package entities

import (
	valueObjects "github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/domain/valueobjects"
)

type User struct {
	ID        valueObjects.ID
	Email     valueObjects.Email
	Password  valueObjects.Password
	firstName string
	lastName  string
	status    valueObjects.UserStatus
}

func ReconstructUser(ID valueObjects.ID, email valueObjects.Email, password valueObjects.Password, firstName string, lastName string, status valueObjects.UserStatus) User {
	return User{
		ID,
		email,
		password,
		firstName,
		lastName,
		status,
	}
}
