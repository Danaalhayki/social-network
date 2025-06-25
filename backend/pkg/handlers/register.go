package handlers

import (
	"database/sql"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"social/backend/pkg/db"
	"social/backend/pkg/models"
	"strings"

	"github.com/mattn/go-sqlite3"
	"golang.org/x/crypto/bcrypt"
)

// validatePassword validates password according to security requirements
func validatePassword(password string) []string {
	var errors []string

	// Check minimum length
	if len(password) < 8 {
		errors = append(errors, "Password must be at least 8 characters long")
	}

	// Check for whitespace
	if regexp.MustCompile(`\s`).MatchString(password) {
		errors = append(errors, "Password cannot contain spaces or whitespace")
	}

	return errors
}

// validateRegistrationInput validates all registration input fields
func validateRegistrationInput(email, password, firstName, lastName, nickname string) []string {
	var errors []string

	// Validate email
	if strings.TrimSpace(email) == "" {
		errors = append(errors, "Email is required")
	} else {
		emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@(gmail|hotmail|outlook|yahoo)\.com$`)
		if !emailRegex.MatchString(email) {
			errors = append(errors, "Invalid email format. Only gmail, hotmail, outlook, and yahoo emails are allowed")
		}
	}

	// Validate password
	if strings.TrimSpace(password) == "" {
		errors = append(errors, "Password is required")
	} else {
		passwordErrors := validatePassword(password)
		errors = append(errors, passwordErrors...)
	}

	// Validate first name
	if strings.TrimSpace(firstName) == "" {
		errors = append(errors, "First name is required")
	} else {
		nameRegex := regexp.MustCompile(`^[a-zA-Z0-9_]+$`)
		if !nameRegex.MatchString(firstName) {
			errors = append(errors, "First name cannot contain special characters")
		}
	}

	// Validate last name
	if strings.TrimSpace(lastName) == "" {
		errors = append(errors, "Last name is required")
	} else {
		nameRegex := regexp.MustCompile(`^[a-zA-Z0-9_]+$`)
		if !nameRegex.MatchString(lastName) {
			errors = append(errors, "Last name cannot contain special characters")
		}
	}

	// Validate nickname
	if strings.TrimSpace(nickname) == "" {
		errors = append(errors, "Username is required")
	} else {
		if len(nickname) > 30 {
			errors = append(errors, "Username should not exceed 30 characters")
		}
		nameRegex := regexp.MustCompile(`^[a-zA-Z0-9_]+$`)
		if !nameRegex.MatchString(nickname) {
			errors = append(errors, "Username cannot contain special characters")
		}
	}

	return errors
}

func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	models.EnableCors(&w)
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	log.Println("Received registration request")

	// Parse the form data
	err := r.ParseMultipartForm(10 << 20) // 10 MB limit
	if err != nil {
		http.Error(w, "Unable to parse form", http.StatusBadRequest)
		log.Println("Error parsing form:", err)
		return
	}

	// Get the form data
	email := r.FormValue("email")
	password := r.FormValue("password")
	firstName := r.FormValue("firstName")
	lastName := r.FormValue("lastName")
	dateOfBirth := r.FormValue("dateOfBirth")
	nickname := r.FormValue("nickname")
	about := r.FormValue("about")
	isPrivate := r.FormValue("isPrivate") == "Private"

	// Validate input data
	validationErrors := validateRegistrationInput(email, password, firstName, lastName, nickname)
	if len(validationErrors) > 0 {
		errorMessage := strings.Join(validationErrors, "; ")
		http.Error(w, errorMessage, http.StatusBadRequest)
		log.Printf("Validation errors: %v", validationErrors)
		return
	}

	// Additional validation for date of birth
	if strings.TrimSpace(dateOfBirth) == "" {
		http.Error(w, "Date of birth is required", http.StatusBadRequest)
		return
	}

	// Check for existing email
	var existingEmail string
	err = db.DB.QueryRow("SELECT email FROM users WHERE email = ?", email).Scan(&existingEmail)
	if err != nil && err != sql.ErrNoRows {
		http.Error(w, "Database error", http.StatusInternalServerError)
		log.Println("Error checking email:", err)
		return
	}
	if existingEmail != "" {
		http.Error(w, "Email already exists", http.StatusConflict)
		return
	}

	// Check for existing nickname
	var existingNickname string
	err = db.DB.QueryRow("SELECT nickname FROM users WHERE nickname = ?", nickname).Scan(&existingNickname)
	if err != nil && err != sql.ErrNoRows {
		http.Error(w, "Database error", http.StatusInternalServerError)
		log.Println("Error checking nickname:", err)
		return
	}
	if existingNickname != "" {
		http.Error(w, "Nickname already exists", http.StatusConflict)
		return
	}

	// Hash the password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "Error processing password", http.StatusInternalServerError)
		log.Println("Error hashing password:", err)
		return
	}

	// Set the default avatar path
	avatarPath := "/backend/pkg/db/Img/Avatars/default_avatar.jpg" // Web-accessible path for the default avatar

	// Handle avatar upload
	if file, header, err := r.FormFile("avatar"); err == nil {
		// Use the nickname to avoid filename collisions
		avatarFilename := nickname + "_avatar" + filepath.Ext(header.Filename)
		avatarDir := filepath.Join("backend", "pkg", "db", "Img", "Avatars")
		avatarPathOnDisk := filepath.Join(avatarDir, avatarFilename)

		// Create the avatars directory if it doesn't exist
		if err := os.MkdirAll(avatarDir, 0755); err != nil {
			log.Println("Error creating avatar directory:", err)
		}

		// Save the avatar file to the avatars directory
		out, err := os.Create(avatarPathOnDisk)
		if err != nil {
			log.Println("Error creating avatar file:", err)
		} else {
			defer out.Close()
			_, err = io.Copy(out, file)
			if err != nil {
				log.Println("Error copying avatar file:", err)
			} else {
				// Set the avatar path to the newly uploaded avatar
				avatarPath = "/backend/pkg/db/Img/Avatars/" + avatarFilename // Web-accessible path for the uploaded avatar
			}
		}
	}

	// Begin transaction
	tx, err := db.DB.Begin()
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		log.Println("Error starting transaction:", err)
		return
	}

	// Prepare statement
	stmt, err := tx.Prepare(`
		INSERT INTO users (
			email, password, first_name, last_name, 
			date_of_birth, avatar, nickname, about, is_private
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		tx.Rollback()
		http.Error(w, "Database error", http.StatusInternalServerError)
		log.Println("Error preparing statement:", err)
		return
	}
	defer stmt.Close()

	// Execute statement and get the inserted user ID
	result, err := stmt.Exec(
		email, string(hashedPassword), firstName, lastName,
		dateOfBirth, avatarPath, nickname, about, isPrivate,
	)
	if err != nil {
		tx.Rollback()
		if sqliteErr, ok := err.(*sqlite3.Error); ok && sqliteErr.Code == sqlite3.ErrConstraint {
			http.Error(w, "Email or nickname already exists", http.StatusConflict)
			log.Printf("Constraint violation: %v", err)
			return
		}
		http.Error(w, "Database error", http.StatusInternalServerError)
		log.Printf("Error executing statement: %v", err)
		return
	}

	// Get the inserted user ID
	userID, err := result.LastInsertId()
	if err != nil {
		tx.Rollback()
		http.Error(w, "Error retrieving user ID", http.StatusInternalServerError)
		log.Println("Error retrieving user ID:", err)
		return
	}

	// Commit transaction
	if err = tx.Commit(); err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		log.Println("Error committing transaction:", err)
		return
	}

	// Use the CreateSession function to ensure only one session per user
	sessionToken, err := models.CreateSession(w, r, db.DB, int(userID))
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Send the response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message":       "User registered successfully",
		"userId":        userID,
		"session_token": sessionToken,
	})
}
