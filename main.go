package main

import (
	"fmt"
	"html/template"
	"log"
	"math/rand"
	"net/http"
	"time"

	"golang.org/x/crypto/bcrypt"
)

var templates = template.Must(template.ParseGlob("templates/*.html"))

var users = make(map[string][]byte)

var otpStore = make(map[string]string)

func main() {
	rand.Seed(time.Now().UnixNano())

	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/register", registerHandler)
	http.HandleFunc("/login", loginHandler)
	http.HandleFunc("/otp", otpHandler)

	fmt.Println("Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}


func registerHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		templates.ExecuteTemplate(w, "register.html", nil)
		return
	}

	username := r.FormValue("username")
	password := r.FormValue("password")

	if _, exists := users[username]; exists {
		http.Error(w, "User already exists", http.StatusBadRequest)
		return
	}

	hashed, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	users[username] = hashed

	http.Redirect(w, r, "/login", http.StatusSeeOther)
}


func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	templates.ExecuteTemplate(w, "home.html", nil)
}

func loginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		templates.ExecuteTemplate(w, "login.html", nil)
		return
	}

	username := r.FormValue("username")
	password := r.FormValue("password")

	hashed, exists := users[username]
	if !exists {
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	err := bcrypt.CompareHashAndPassword(hashed, []byte(password))
	if err != nil {
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	otp := generateOTP()
	otpStore[username] = otp

	fmt.Println("OTP for", username, ":", otp)

	http.Redirect(w, r, "/otp?user="+username, http.StatusSeeOther)
}


func otpHandler(w http.ResponseWriter, r *http.Request) {
	username := r.URL.Query().Get("user")

	if r.Method == http.MethodGet {
		templates.ExecuteTemplate(w, "otp.html", username)
		return
	}

	userOTP := r.FormValue("otp")

	if validateOTP(username, userOTP) {
		fmt.Fprintln(w, "Login successful.")
	} else {
		http.Error(w, "Invalid OTP", http.StatusUnauthorized)
	}
}


func generateOTP() string {
	return fmt.Sprintf("%06d", rand.Intn(1000000))
}

func validateOTP(username, otp string) bool {
	stored, exists := otpStore[username]
	if !exists {
		return false
	}
	delete(otpStore, username)
	return stored == otp
}