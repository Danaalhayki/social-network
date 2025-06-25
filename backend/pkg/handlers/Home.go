package handlers

import (
	"net/http"
	"social/backend/pkg/db"
	"social/backend/pkg/models"
)

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	models.EnableCors(&w)
	if r.Method == http.MethodOptions {
		return
	}

	// Verify the session and redirect to login if not authenticated
	_, err := models.VerifySessionAndRedirect(w, r, db.DB)
	if err != nil {
		// Already redirected to login, just return
		return
	}

	// If session is valid, continue serving the home page
	http.ServeFile(w, r, "frontend/Vue/vue-project/dist/index.html")
}

func AboutHandler(w http.ResponseWriter, r *http.Request) {
	models.EnableCors(&w)
	if r.Method == http.MethodOptions {
		return
	}

	// Verify the session and redirect to login if not authenticated
	_, err := models.VerifySessionAndRedirect(w, r, db.DB)
	if err != nil {
		// Already redirected to login, just return
		return
	}

	// Serve the about page if the session is valid
	http.ServeFile(w, r, "frontend/Vue/vue-project/dist/about.html")
}
