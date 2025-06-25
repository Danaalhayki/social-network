package handlers

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

// Custom claims structure (this would typically contain user ID and exp)
type Claims struct {
	UserID int `json:"user_id"`
	Exp    int `json:"exp"`
}

func decodeJWT(token string) (*Claims, error) {
	// Split the token into its three parts: header, payload, and signature
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, errors.New("invalid token format")
	}

	// Decode the payload (second part)
	decodedPayload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, err
	}

	// Parse the decoded payload into the Claims struct
	var claims Claims
	if err := json.Unmarshal(decodedPayload, &claims); err != nil {
		return nil, err
	}

	return &claims, nil
}

func validateToken(token string) (int, error) {
	// Decode the JWT and check if it's expired
	claims, err := decodeJWT(token)
	if err != nil {
		return 0, err
	}

	// Check if the token is expired
	currentTime := int(time.Now().Unix())
	if claims.Exp < currentTime {
		return 0, errors.New("token expired")
	}

	// Return the user ID (or any other data you need)
	return claims.UserID, nil
}
