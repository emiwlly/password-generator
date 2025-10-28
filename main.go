package main

import (
	"fmt"
	"crypto/rand"
	"math/big"
)

func main () {
	length := 16
	password := generatePassword(length)
	fmt.Println("\nGenerated Password:", password)
}

func generatePassword(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyz" + 
		"ABCDEFGHIJKLMNOPQRSTUVWXYZ" + 
		"0123456789" + 
		"!@#$%^&*()-_=+[]{}|;:,.<>?/`~"

	password := make([]byte, length)

	for i := range password {
		randomIndex, _ := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		password[i] = charset[randomIndex.Int64()]
	}

	return string(password)
}