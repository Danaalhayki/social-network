package handlers

// import (
// 	"fmt"
// 	"github.com/dgrijalva/jwt-go" // Make sure to install this library
// 	"time"
// )

// var secretKey = []byte("your-secret-key") // Secret key for signing the JWT

// // Struct for decoding the JWT claims
// type Claims struct {
// 	UserID int `json:"user_id"`
// 	jwt.StandardClaims
// }

// func validateToken(tokenString string) (*Claims, error) {
// 	// Parse and validate the JWT token
// 	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
// 		// Ensure token method is HMAC
// 		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
// 			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
// 		}
// 		return secretKey, nil
// 	})

// 	if err != nil {
// 		return nil, err
// 	}

// 	// If token is valid, return the claims
// 	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
// 		return claims, nil
// 	}

// 	return nil, fmt.Errorf("invalid token")
// }
