package auth_test

import (
	"testing"

	"github.com/yelaco/chirpy/internal/auth"
)

func TestHashPassword(t *testing.T) {
	password := "my-secret-password"

	hash, err := auth.HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}

	if hash == "" || hash == password {
		t.Fatal("invalid password hash")
	}

	match, err := auth.CheckPasswordHash(password, hash)
	if err != nil {
		t.Fatal(err)
	}

	if !match {
		t.Fatal("correct password should match")
	}

	match, err = auth.CheckPasswordHash("wrong-password", hash)
	if err != nil {
		t.Fatal(err)
	}

	if match {
		t.Error("incorrect password should not match")
	}
}
