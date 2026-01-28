package entity

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewUser(t *testing.T) {
	password := "securepassword"
	user, err := NewUser("John Doe", "john.doe@example.com", password)
	assert.Nil(t, err)
	assert.NotNil(t, user)
	assert.NotEmpty(t, user.ID)
	assert.Equal(t, "John Doe", user.Name)
	assert.Equal(t, "john.doe@example.com", user.Email)
	assert.NotEqual(t, password, user.Password) // Password should be hashed
}

func TestCheckPassword(t *testing.T) {
	password := "securepassword"
	user, err := NewUser("Jane Doe", "jane.doe@example.com", password)
	assert.Nil(t, err)
	assert.True(t, user.CheckPassword(password))
	assert.False(t, user.CheckPassword("wrongpassword"))
}
