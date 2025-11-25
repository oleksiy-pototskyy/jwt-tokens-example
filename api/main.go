package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var accessSecret = []byte("ACCESS_SECRET_KEY_DEMO")
var refreshSecret = []byte("REFRESH_SECRET_KEY_DEMO")

// Simple user for demo
var demoUser = struct {
	Username string
	Password string
}{
	Username: "admin",
	Password: "password123",
}

func main() {
	http.HandleFunc("/api/login", loginHandler)
	http.HandleFunc("/api/protected", protectedHandler)
	http.HandleFunc("/api/refresh", refreshHandler)

	fmt.Println("Server running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}qu

// ------------------------- LOGIN -------------------------

func loginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}

	var credentials struct {
		Username string
		Password string
	}

	json.NewDecoder(r.Body).Decode(&credentials)

	if credentials.Username != demoUser.Username || credentials.Password != demoUser.Password {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}

	accessToken, err := createAccessToken(credentials.Username)
	if err != nil {
		http.Error(w, "token error", http.StatusInternalServerError)
		return
	}

	refreshToken, err := createRefreshToken(credentials.Username)
	if err != nil {
		http.Error(w, "token error", http.StatusInternalServerError)
		return
	}

	resp := map[string]string{
		"access_token":  accessToken,
		"refresh_token": refreshToken,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// ------------------------- CREATE TOKENS -------------------------

func createAccessToken(username string) (string, error) {
	claims := jwt.MapClaims{
		"sub":  username,
		"iat":  time.Now().Unix(),
		"exp":  time.Now().Add(1 * time.Minute).Unix(), // short-lived for demo
		"role": "admin",
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(accessSecret)
}

func createRefreshToken(username string) (string, error) {
	claims := jwt.MapClaims{
		"sub": username,
		"iat": time.Now().Unix(),
		"exp": time.Now().Add(7 * 24 * time.Hour).Unix(), // 7 days
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(refreshSecret)
}

// ------------------------- PROTECTED ENDPOINT -------------------------

func protectedHandler(w http.ResponseWriter, r *http.Request) {
	tokenString := extractToken(r)
	if tokenString == "" {
		http.Error(w, "missing token", http.StatusUnauthorized)
		return
	}

	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
		return accessSecret, nil
	})

	if err != nil || !token.Valid {
		http.Error(w, "invalid or expired token", http.StatusUnauthorized)
		return
	}

	w.Write([]byte("You have accessed a PROTECTED resource. Token is valid."))
}

// ------------------------- REFRESH -------------------------

func refreshHandler(w http.ResponseWriter, r *http.Request) {
	refreshToken := extractToken(r)
	if refreshToken == "" {
		http.Error(w, "missing refresh token", http.StatusUnauthorized)
		return
	}

	token, err := jwt.Parse(refreshToken, func(t *jwt.Token) (interface{}, error) {
		return refreshSecret, nil
	})

	if err != nil || !token.Valid {
		http.Error(w, "invalid refresh token", http.StatusUnauthorized)
		return
	}

	claims := token.Claims.(jwt.MapClaims)
	username := claims["sub"].(string)

	newAccessToken, _ := createAccessToken(username)

	resp := map[string]string{
		"access_token": newAccessToken,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// ------------------------- HELPERS -------------------------

func extractToken(r *http.Request) string {
	bearer := r.Header.Get("Authorization")
	if bearer == "" {
		return ""
	}

	var token string
	fmt.Sscanf(bearer, "Bearer %s", &token)
	return token
}
