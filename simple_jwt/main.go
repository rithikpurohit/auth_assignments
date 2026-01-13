package main

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var secretKey = []byte("safe-and-secure-key")

type Claims struct {
	Id   string `json:"sub"`
	Role string `json:"role"`
	jwt.RegisteredClaims
}

func GenerateJWT() (string, error) {

	var userID, role string
	var expiryMinutes int

	fmt.Print("Enter your UserID: ")
	fmt.Scanln(&userID)

	fmt.Print("Enter your role: ")
	fmt.Scanln(&role)

	fmt.Print("Enter expiration (In minutes): ")
	fmt.Scanln(&expiryMinutes)

	fmt.Println("Generating JWT Token...")

	claims := Claims{
		Id:   userID,
		Role: role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(expiryMinutes) * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString(secretKey)
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

func ValidateJWT() (*Claims, error) {

	var tokenString string

	fmt.Print("Enter your token: ")
	fmt.Scanln(&tokenString)

	fmt.Println("Validating the token...")

	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return secretKey, nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}

	return nil, fmt.Errorf("invalid token")
}

func main() {
	fmt.Println("=== JWT Authentication System ===")

	for {
		fmt.Println("1. Create a new token")
		fmt.Println("2. Validate a token")
		fmt.Println("3. Exit")
		fmt.Println("--------------------------------")

		fmt.Print("Enter your choice: ")
		var choice int
		fmt.Scanln(&choice)

		switch choice {
		case 1:
			tokenString, err := GenerateJWT()
			if err != nil {
				fmt.Printf("Error generating token: %v\n", err)
				return
			}
			fmt.Printf("Generated Token:\n%s\n\n", tokenString)
		case 2:
			claims, err := ValidateJWT()
			if err != nil {
				fmt.Printf("Token Invalid: %v\n\n", err)
			} else {
				fmt.Println("Token Valid")
				fmt.Printf("Claims:\n")
				fmt.Printf("  - User ID (sub): %s\n", claims.Id)
				fmt.Printf("  - Role: %s\n", claims.Role)
				fmt.Printf("  - Issued At: %v\n", claims.IssuedAt.Time)
				fmt.Printf("  - Expires At: %v\n\n", claims.ExpiresAt.Time)
			}

		case 3:
			fmt.Println("Exiting...")
			return
		}
	}
}
