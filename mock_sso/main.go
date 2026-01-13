package main

import (
	"fmt"
	"math/rand"
	"strings"
)

func main() {

	fmt.Println("Redirecting to Identity Provider...")

	var username, password string
	fmt.Print("Enter username: ")
	fmt.Scanln(&username)

	fmt.Print("Enter password: ")
	fmt.Scanln(&password)

	fmt.Println("Login successful at Identity Provider")

	authCode := rand.Intn(900000)
	fmt.Println("Auth Code:", authCode)

	var enteredCode int
	fmt.Print("Enter auth code to exchange for token: ")
	fmt.Scanln(&enteredCode)

	if enteredCode != authCode {
		fmt.Println("Invalid authorization code")
		return
	}

	idToken := "header.user:" + username + ".signature"
	accessToken := "access.payload.signature"

	fmt.Println("\nTokens issued:")
	fmt.Println("ID Token:", idToken)
	fmt.Println("Access Token:", accessToken)

	fmt.Println("\nVerifying token...")

	if idToken == "" {
		fmt.Println("Invalid Token: empty")
		return
	}

	parts := strings.Split(idToken, ".")
	if len(parts) != 3 {
		fmt.Println("Invalid Token: wrong structure")
		return
	}

	if !strings.Contains(idToken, username) {
		fmt.Println("Invalid Token: claims mismatch")
		return
	}

	fmt.Println("Token Verified")
}
