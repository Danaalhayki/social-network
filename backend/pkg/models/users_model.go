package models

type User struct {
	ID          int    `json:"id"`
	Email       string `json:"email"`
	Username    string `json:"username"`
	Password    string `json:"password"` // Encrypted
	PasswordRep string `json:"password-rep"`
	Firstname   string `json:"firstname"`
	Lastname    string `json:"lastname"`
	Gender      string `json:"gender"`
	Age         string `json:"age"`
	IsOnline    bool   `json:"is_online"`
}
