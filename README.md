
# social-network

## 📘 Project Overview

This project is a lightweight, full-stack **Facebook-like social network** built for educational and demonstrative purposes. It includes core features such as user profiles, followers, group management, posts, real-time chats, and notifications.

Designed for **students, educators, and full-stack web developers**, this project helps demonstrate how modern social platforms are architected using frontend frameworks and a Go-based backend, along with Docker and containerized services.

Whether you're exploring full-stack development, preparing for a software engineering interview, or learning about scalable system design — this project serves as a practical, hands-on resource.


## 🚀 Features

- 🧑‍🤝‍🧑 User registration and authentication (JWT)
- 🖼️ Profile pages with avatars and banners
- 📝 Post creation with media support (image, GIF)
- 💬 Real-time chat and group messaging (WebSockets)
- 🔔 Notifications (e.g., comments, group invites)
- 👥 Group creation and invites
- 🔎 User & post search
- Followers
- Profile
- Posts
- Groups
- Notification
- Chats

---
## 🌐 Front-end

The frontend of this project is built using **Vue.js**, a modern JavaScript framework known for its simplicity, flexibility, and performance. Vue allows us to create reactive components and a dynamic user interface that interacts seamlessly with the backend.## ⚙️ Backend (Golang)

The backend is built with **Go (Golang)**, providing RESTful APIs and real-time WebSocket communication. It manages user accounts, groups, posts, notifications, chat, and media files using a modular and scalable architecture.

### 📂 Key Directories


---

### 🔐 Authentication

- User sessions are managed with **JWT tokens**
- `login`, `register`, and `validateToken` handlers handle auth lifecycle
- Middleware verifies token validity before granting access

---

### 🔌 WebSocket Support

Real-time features are implemented using native WebSocket handlers:
- `chat_ws.go`: 1-to-1 messaging
- `group_chat_ws.go`: Group chats
- `notification_ws.go`: Real-time notifications

---

### 🛢️ Database

- **SQLite** database used for simplicity
- Schema managed via `.sql` migrations
- Stored at `backend/pkg/db/sqlite/socialdb.db`

Key tables:
- `users`, `posts`, `groups`, `followers`, `messages`, `notifications`, etc.

---

### 🖼️ Media Handling

User-uploaded media (avatars, post images, comment GIFs) are stored in:

### 🧪 Running the Backend

```bash
go run .
```


## 📁 Project Structure

```text
.
├── frontend/         # Vue.js (SPA) with components, views, services
│   └── Vue/vue-project/
├── backend/          # Golang backend with db, handlers, models
│   ├── pkg/
│   ├── handlers/
│   ├── models/
│   └── server.go
├── database/         # SQLite DB + SQL migration scripts
├── docker-compose.yml
├── nginx.conf
├── main.go           # Entry point
```


## 🐳 Docker
```To run backend using Docker:
docker-compose up --build
```
## Authors

- [@falsayya](https://learn.reboot01.com/git/falsayya)
- [@dalhayki](https://learn.reboot01.com/git/dalhayki)
- [@msagheer](https://learn.reboot01.com/git/msagheer)
- [@mohani](https://learn.reboot01.com/git/mohani)

