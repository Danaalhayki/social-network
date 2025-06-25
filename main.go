package main

import (
	"encoding/json"
	"log"
	"net/http"
	"social/backend/pkg/handlers"
	"strings"
	"time"

	"social/backend/pkg/db"
	"social/backend/pkg/models"

	_ "github.com/mattn/go-sqlite3"
)

func GetAllUsersHandler(w http.ResponseWriter, r *http.Request) {
	models.EnableCors(&w)
	if r.Method == http.MethodOptions {
		return
	}

	// Get token from Authorization header
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		http.Error(w, "No authorization header", http.StatusUnauthorized)
		return
	}

	// Remove "Bearer " prefix
	token := strings.TrimPrefix(authHeader, "Bearer ")

	// Verify session token
	var userID int
	err := db.DB.QueryRow("SELECT user_id FROM sessions WHERE token = ? AND expires_at > ?",
		token, time.Now()).Scan(&userID)
	if err != nil {
		http.Error(w, "Invalid or expired session", http.StatusUnauthorized)
		return
	}

	// Fetch all users
	rows, err := db.DB.Query(`
        SELECT id, nickname 
        FROM users`)
	if err != nil {
		http.Error(w, "Error fetching users", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var users []struct {
		ID       int    `json:"id"`
		Nickname string `json:"nickname"`
	}

	for rows.Next() {
		var user struct {
			ID       int    `json:"id"`
			Nickname string `json:"nickname"`
		}
		err := rows.Scan(&user.ID, &user.Nickname)
		if err != nil {
			http.Error(w, "Error reading users", http.StatusInternalServerError)
			return
		}
		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		http.Error(w, "Error fetching users", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

func authDebugMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := r.Header.Get("Authorization")
		log.Printf("Auth Debug - Token: %s", token)

		var count int
		err := db.DB.QueryRow("SELECT COUNT(*) FROM sessions WHERE token = ?", token).Scan(&count)
		log.Printf("Session exists: %v (error: %v)", count > 0, err)

		next(w, r)
	}
}

func main() {
	// go func() {
	// 	for {
	// 		_, err := db.DB.Exec(`
	// 			DELETE FROM sessions
	// 			WHERE datetime(expires_at) < datetime('now')
	// 		`)
	// 		if err != nil {
	// 			log.Printf("Session cleanup error: %v", err)
	// 		}
	// 		time.Sleep(1 * time.Hour)
	// 	}
	// }()
	db.InitDB()
	// Delete expired sessions before starting the server
	err := models.DeleteExpiredSessions(db.DB)
	if err != nil {
		log.Printf("Error deleting expired sessions: %v", err)
	}

	// Health check endpoint for Docker
	http.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"healthy","timestamp":"` + time.Now().Format(time.RFC3339) + `"}`))
	})

	// API routes
	http.HandleFunc("/api/register", handlers.RegisterHandler)
	http.HandleFunc("/api/profile/update-privacy", handlers.UpdatePrivacyHandler)
	http.HandleFunc("/api/login", handlers.LoginHandler)
	http.HandleFunc("/api/profile", handlers.ProfileHandler)
	http.HandleFunc("/api/profile/me", handlers.GetMyProfileHandler) // NEW
	http.HandleFunc("/api/logout", handlers.LogoutHandler)
	http.HandleFunc("/api/about", handlers.AboutHandler)
	http.HandleFunc("/api/users", GetAllUsersHandler)
	http.HandleFunc("/api/users/search", handlers.SearchUsersHandler)
	http.HandleFunc("/api/otherprofile", handlers.OtherProfileHandler)
	http.HandleFunc("/api/newest-users", handlers.GetNewestUsersHandler)
	http.HandleFunc("/api/newest-groups", handlers.GetNewestGroupsHandler)
	http.HandleFunc("/api/postcount", handlers.GetPostCountHandler)
	http.HandleFunc("/api/posts/", handlers.GetPostHandler) // Note the trailing slash
	http.HandleFunc("/api/userposts", handlers.GetUserPostsHandler)
	http.HandleFunc("/api/otheruserposts", handlers.GetOtherUserPostsHandler)
	// http.HandleFunc("/api/follow", handlers.FollowHandler)
	// http.HandleFunc("/follow", func(w http.ResponseWriter, r *http.Request) {
	// 	handlers.FollowHandler(w, r)
	// })
	http.HandleFunc("/follow", handlers.FollowHandler)
	http.HandleFunc("/unfollow", handlers.UnfollowHandler) // Add this line
	http.HandleFunc("/api/followstatus", handlers.FollowStatusHandler)
	http.HandleFunc("/api/followcount", handlers.GetFollowersCountHandler)
	http.HandleFunc("/api/myfollowcount", handlers.GetMyFollowCountHandler) // NEW
	// http.HandleFunc("/api/profile", handlers.ProfileHandler)
	// http.HandleFunc("/api/myfollowcount", handlers.GetMyFollowersCountHandler)
	// New endpoints for follow requests
	http.HandleFunc("/api/follow-requests", handlers.GetFollowRequestsHandler)
	http.HandleFunc("/api/process-request", handlers.ProcessFollowRequestHandler)
	http.HandleFunc("/api/followers-list", handlers.FollowersListHandler)
	http.HandleFunc("/api/following-list", handlers.FollowingListHandler)
	http.HandleFunc("/api/followers", handlers.GetFollowersHandler)
	http.HandleFunc("/api/userfollowcount", handlers.GetUserFollowCountHandler)
	// Group core
	http.HandleFunc("/api/groups/all", handlers.GetAllGroupsHandler)
	http.HandleFunc("/api/groups/create", handlers.CreateGroupsHandler)
	http.HandleFunc("/api/groups/user", handlers.GetUserGroupsHandler)
	// http.HandleFunc("/api/groups/user2", handlers.GetUserGroupsHandler2)
	http.HandleFunc("/group-ws", handlers.GroupWebsocketHandler)
	http.HandleFunc("/api/user-groups", handlers.GetUserGroupsHandler2)
	http.HandleFunc("/api/groups/request", handlers.RequestToJoinGroupHandler)
	http.HandleFunc("/api/group/handle-request", handlers.HandleJoinRequestDecisionHandler)
	http.HandleFunc("/api/notifications", handlers.GetNotificationsHandler)
	http.HandleFunc("/api/notifications/cleanup", handlers.CleanupDuplicateNotificationsHandler)
	http.HandleFunc("/api/notifications/mark-seen", handlers.MarkNotificationAsSeenHandler)
	http.HandleFunc("/api/test-notification", handlers.TestNotificationHandler)
	http.HandleFunc("/api/groups/details", handlers.GetGroupDetailsHandler)
	http.HandleFunc("/api/groups/", handlers.GetGroupDetailsHandler) // fallback for /groups/:id
	http.HandleFunc("/group-images/", handlers.ServeGroupImage)
	http.HandleFunc("/api/groups/invite", handlers.InviteToGroupHandler)
	http.HandleFunc("/api/groups/pending-invites", handlers.GetPendingInvitesHandler)
	http.HandleFunc("/api/groups/invite/", handlers.CancelGroupInviteHandler)
	http.HandleFunc("/api/groupinvitenotifications", handlers.GetGroupInvitesNotificationsHandler)
	http.HandleFunc("/api/groupeventsnotifications", handlers.GetGroupEventsNotificationsHandler)
	http.HandleFunc("/api/groupinvitenotifications/mark-read", handlers.MarkNotificationAsReadHandler)
	// Accept or decline group invite
	http.HandleFunc("/api/group/handle-group-request2", handlers.HandleJoinRequestDecisionHandler)
	http.HandleFunc("/api/group/join", handlers.JoinGroupHandler)
	http.HandleFunc("/api/group/cancel-invite2", handlers.DeclineGroupInviteHandler)

	http.HandleFunc("/api/group/cancel-invite", handlers.CancelGroupInviteHandler)
	http.HandleFunc("/api/group/handle-group-request", handlers.HandleGroupRequestHandler)
	http.HandleFunc("/api/users/emails", db.GetUserEmailsHandler)
	// http.HandleFunc("/api/group/decline-invite", handlers.DeclineGroupInviteHandler2)
	http.HandleFunc("/api/groups/remove-invite", handlers.RemoveGroupInviteHandler)
	http.HandleFunc("/api/groups/decline-invite", handlers.DeclineGroupInviteHandler)
	http.HandleFunc("/api/groups/accept-invite", handlers.AcceptGroupInviteHandler)
	// likes
	http.HandleFunc("/api/post/likes", handlers.GetPostLikesHandler)
	http.HandleFunc("/api/post/like", handlers.LikePostHandler)
	http.HandleFunc("/api/posts/liked", handlers.GetLikedPostsHandler)
	http.HandleFunc("/api/debug/liked-posts", handlers.GetLikedPostsDebugHandler)
	// Add this to your router configuration
	http.HandleFunc("/api/user/liked-posts", handlers.GetUserLikedPostsHandler)

	// Group Posts
	http.HandleFunc("/api/groups/posts/create", handlers.CreateGroupPostHandler)
	http.HandleFunc("/api/groups/posts/get", handlers.GetGroupPostsHandler)

	// Group Comments
	http.HandleFunc("/api/groups/comments", handlers.AddGroupCommentHandler)

	// Group Events
	http.HandleFunc("/api/groups/events/create", handlers.CreateGroupEventHandler)
	http.HandleFunc("/api/groups/events/get", handlers.GetGroupEventsHandler)

	// RSVP to Event
	http.HandleFunc("/api/groups/rsvp", handlers.RSVPEventHandler)

	// Post
	// http.HandleFunc("/api/posts", authDebugMiddleware(handlers.CreatePostHandler))
	http.HandleFunc("/api/posts", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "GET":
			handlers.GetPostsHandler(w, r)
		case "POST":
			authDebugMiddleware(handlers.CreatePostHandler)(w, r)
		}
	})
	http.HandleFunc("/api/post-follower-list", handlers.PostFollowersListHandler)
	http.HandleFunc("/api/debug/session", handlers.DebugSessionHandler)
	http.HandleFunc("/api/debug/tables", handlers.DebugTablesHandler)
	http.HandleFunc("/api/postprofile", handlers.PostProfileHandler)

	// Comment endpoints
	http.HandleFunc("/api/comments", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "GET":
			handlers.GetCommentsHandler(w, r)
		case "POST":
			handlers.AddCommentHandler(w, r)
		}
	})
	http.HandleFunc("/api/comments/", handlers.DeleteCommentHandler)
	http.HandleFunc("/api/user/comments", handlers.GetUserCommentsHandler)

	// go cleanupSessions()

	// WS
	http.HandleFunc("/ws", handlers.WebsocketHandler)
	http.HandleFunc("/notifications-ws", handlers.NotificationWebsocketHandler)

	// Chat file upload
	http.HandleFunc("/api/chat/upload", handlers.ChatUploadHandler)

	//redirect /home to homepage
	http.HandleFunc("/home", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/", http.StatusFound)
	})

	// Serve static files from the dist directory
	fs := http.FileServer(http.Dir("frontend/Vue/vue-project/dist"))
	http.Handle("/assets/", fs)
	http.Handle("/static/", fs)

	// Serve the static images (avatars and default avatar)
	http.Handle("/backend/pkg/db/Img/", http.StripPrefix("/backend/pkg/db/Img/", http.FileServer(http.Dir("./backend/pkg/db/Img/"))))

	// Handle all other routes
	http.HandleFunc("/", handlers.SpaHandler)

	log.Println("Server starting on http://localhost:8080/")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal("Error starting server:", err)
	}
}
