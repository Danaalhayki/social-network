<script>
import Vue3EmojiPicker from 'vue3-emoji-picker';
import 'vue3-emoji-picker/css';
import { useNotifications } from '@/composables/useNotifications';
import { watch } from 'vue';

export default {
  components: {
    Vue3EmojiPicker
  },
  setup() {
    const {
      setInChatView,
      clearChatNotifications,
      chatNotifications,
      addNotification,
      initializeRealTimeNotifications,
      fetchInitialNotifications
    } = useNotifications()
    return {
      setInChatView,
      clearChatNotifications,
      chatNotifications,
      addNotification,
      initializeRealTimeNotifications,
      fetchInitialNotifications
    }
  },
  data() {
    return {
      socket: null,
      messages: [],
      newMessage: "",
      users: [],
      usersIN: [],
      activeUser: null,
      myId: null,
      showEmojiPicker: false,
      selectedImage: null,
      selectedGif: null,
      showImageModal: false,
      modalImageSrc: "",
      // In-page notification system
      inPageNotifications: [],
      notificationIdCounter: 0,
    };
  },
  computed: {
    uniqueUsers() {
      // Create a Map to store unique users with userID as key
      const uniqueUsersMap = new Map();
      
      // First, add users with interactions (usersIN) - preserve backend order (most recent first)
      this.usersIN.forEach(user => {
        uniqueUsersMap.set(user.userID, {
          ...user,
          hasInteractions: true
        });
      });
      
      // Then, add users without interactions (users) - these should be at the bottom
      this.users.forEach(user => {
        if (!uniqueUsersMap.has(user.userID)) {
          uniqueUsersMap.set(user.userID, {
            ...user,
            hasInteractions: false
          });
        }
      });
      
      // Convert map values back to array
      return Array.from(uniqueUsersMap.values());
    },
    
    usersWithChatHistory() {
      // Preserve the order from usersIN (most recent first)
      return this.usersIN.map(user => ({
        ...user,
        hasInteractions: true
      }));
    },
    
    usersWithoutChatHistory() {
      // Only sort users without chat history alphabetically
      return this.uniqueUsers.filter(user => !user.hasInteractions)
        .sort((a, b) => a.username.localeCompare(b.username));
    },
    canSendMessage() {
      return this.newMessage.trim() || this.selectedImage || this.selectedGif;
    },

    // Get unread message count for a specific user
    getUnreadCountForUser() {
      return (userId) => {
        return this.chatNotifications.filter(notif => notif.sender_id === userId).length;
      };
    },

    // Get unread counts for all users as an object
    unreadCounts() {
      const counts = {};
      console.log("🔢 Computing unread counts. Chat notifications:", this.chatNotifications);
      this.chatNotifications.forEach(notif => {
        counts[notif.sender_id] = (counts[notif.sender_id] || 0) + 1;
      });
      console.log("🔢 Computed unread counts:", counts);
      return counts;
    },
  },
  methods: {
    connectWebSocket() {
      const token = localStorage.getItem("session_token");
      if (!token) {
        console.error("Session token missing. Cannot open WebSocket.");
        return;
      }

      // If socket already exists and is open, don't recreate
      if (this.socket && this.socket.readyState === WebSocket.OPEN) {
        console.log("Chat WebSocket already connected.");
        return;
      }

      this.socket = new WebSocket(`ws://localhost:8080/ws?session_token=${token}`);

      this.socket.onopen = () => {
        console.log("Connected to Chat WebSocket");
      };

      this.socket.onerror = (err) => {
        console.error("Chat WebSocket error:", err);
      };

      this.socket.onclose = (event) => {
        console.warn(`Chat WebSocket connection closed: ${event.code} - ${event.reason}`);
      };

      this.socket.onmessage = (event) => {
        const data = JSON.parse(event.data);

        if (data.type === "userList") {
          this.myId = parseInt(data.currentusrID);

          this.users = (data.users || [])
            .filter(user => user.userID !== this.myId)
            .map(user => ({
              ...user,
              status: Boolean(user.status)
            }));

          this.usersIN = (data.usersIN || [])
            .filter(user => user.userID !== this.myId)
            .map(user => ({
              ...user,
              status: Boolean(user.status)
            }));
        } else if (data.type === "fetchHistory") {
          this.messages = data.history.map(msg => ({
            ...msg,
            timestamp: new Date(msg.timestamp || msg.createdAt)
          })).reverse();
        } else if (data.type === "message") {
          console.log("Received real-time message:", data);

          // If this message is for the current active user, add it to messages
          if (this.activeUser && (data.senderId === this.activeUser.userID || data.receiverID === this.activeUser.userID)) {
            this.messages.push({
              ...data,
              timestamp: new Date(data.timestamp)
            });
          } else if (data.receiverID === this.myId) {
            // This is a message for me from a non-active user
            // Add to global notification store for sidebar badges
            const chatNotification = {
              type: 'chat_message',
              sender_id: data.senderId,
              receiver_id: data.receiverID,
              user_nickname: data.senderUsername || 'Unknown User',
              chat_preview: data.text || (data.image ? '📷 Photo' : (data.gif ? '🎬 GIF' : 'New message')),
              image_preview: data.image,
              gif_preview: data.gif,
              created_at: new Date().toISOString()
            };

            // Add to global notification store
            this.addNotification(chatNotification);

            // Also show in-page notification
            this.handleIncomingMessage(data);
          }
        }
      };
    },
    selectUser(user) {
      this.activeUser = user;
      this.messages = []; // Clear old messages

      // Clear chat notifications for this user from global store
      this.clearChatNotifications(user.userID);

      // Add any existing unread chat notifications for this user to messages
      this.chatNotifications.forEach(notif => {
        if (notif.sender_id === user.userID) {
          this.messages.push({
            senderId: notif.sender_id,
            receiverID: notif.receiver_id,
            text: notif.chat_preview,
            timestamp: new Date(notif.created_at),
            senderUsername: notif.user_nickname, // Assuming nickname is available
          });
        }
      });
      // Sort messages by timestamp, then fetch history to get full context
      this.messages.sort((a, b) => a.timestamp.getTime() - b.timestamp.getTime());


      const historyRequest = {
        type: "fetchHistory",
        senderId: this.myId,
        receiverID: user.userID,
        offset: 0,
        limit: 50,
      };

      this.socket.send(JSON.stringify(historyRequest));
    },
    async sendMessage() {
      if (!this.canSendMessage || !this.activeUser) return;

      // If there are files to upload, use the upload endpoint
      if (this.selectedImage || this.selectedGif) {
        await this.sendMessageWithFiles();
      } else {
        // Send text-only message via WebSocket
        const message = {
          type: "message",
          senderId: this.myId,
          receiverID: this.activeUser.userID,
          text: this.newMessage.trim(),
        };

        this.socket.send(JSON.stringify(message));
        this.newMessage = "";
      }
    },

    async sendMessageWithFiles() {
      const formData = new FormData();
      const token = localStorage.getItem("session_token");

      formData.append("session_token", token);
      formData.append("receiver_id", this.activeUser.userID.toString());
      formData.append("content", this.newMessage.trim());

      if (this.selectedImage) {
        formData.append("image", this.selectedImage.file);
      }
      if (this.selectedGif) {
        formData.append("gif", this.selectedGif.file);
      }

      try {
        const response = await fetch("http://localhost:8080/api/chat/upload", {
          method: "POST",
          body: formData,
        });

        if (response.ok) {
          const result = await response.json();
          console.log("File uploaded successfully:", result);

          // Add the message to the local messages array
          this.messages.push({
            ...result.message,
            timestamp: new Date(result.message.timestamp)
          });

          // Clear form
          this.newMessage = "";
          this.selectedImage = null;
          this.selectedGif = null;
        } else {
          console.error("Failed to upload file:", response.statusText);
        }
      } catch (error) {
        console.error("Error uploading file:", error);
      }
    },
    formatMessageDate(timestamp) {
      if (!timestamp) return '';
      const date = new Date(timestamp);
      const today = new Date();
      const yesterday = new Date(today);
      yesterday.setDate(yesterday.getDate() - 1);
      
      if (date.toDateString() === today.toDateString()) {
        return 'Today';
      } else if (date.toDateString() === yesterday.toDateString()) {
        return 'Yesterday';
      } else {
        return date.toLocaleDateString();
      }
    },
    toggleEmojiPicker() {
      this.showEmojiPicker = !this.showEmojiPicker;
    },
    
    onSelectEmoji(emoji) {
      this.newMessage += emoji.i;
      this.showEmojiPicker = false;
    },

    handleImageSelect(event) {
      const file = event.target.files[0];
      if (file) {
        this.selectedImage = {
          file: file,
          preview: URL.createObjectURL(file)
        };
        // Clear GIF selection if image is selected
        this.selectedGif = null;
      }
    },

    handleGifSelect(event) {
      const file = event.target.files[0];
      if (file) {
        this.selectedGif = {
          file: file,
          preview: URL.createObjectURL(file)
        };
        // Clear image selection if GIF is selected
        this.selectedImage = null;
      }
    },

    removeSelectedImage() {
      if (this.selectedImage) {
        URL.revokeObjectURL(this.selectedImage.preview);
        this.selectedImage = null;
      }
    },

    removeSelectedGif() {
      if (this.selectedGif) {
        URL.revokeObjectURL(this.selectedGif.preview);
        this.selectedGif = null;
      }
    },

    openImageModal(imageSrc) {
      this.modalImageSrc = `http://localhost:8080${imageSrc}`;
      this.showImageModal = true;
    },

    closeImageModal() {
      this.showImageModal = false;
      this.modalImageSrc = "";
    },

    // In-page notification methods
    addInPageNotification(notification) {
      // Limit the number of simultaneous notifications
      if (this.inPageNotifications.length >= 3) {
        // Remove the oldest notification
        const oldestNotif = this.inPageNotifications[0];
        this.dismissInPageNotification(oldestNotif.id);
      }

      const inPageNotif = {
        id: ++this.notificationIdCounter,
        senderId: notification.sender_id,
        senderName: notification.user_nickname,
        message: notification.chat_preview,
        imagePreview: notification.image_preview,
        gifPreview: notification.gif_preview,
        timestamp: new Date(),
        visible: true
      };

      this.inPageNotifications.push(inPageNotif);

      // Play notification sound (optional)
      this.playNotificationSound();

      // Auto-dismiss after 5 seconds
      setTimeout(() => {
        this.dismissInPageNotification(inPageNotif.id);
      }, 5000);
    },

    dismissInPageNotification(notificationId) {
      const index = this.inPageNotifications.findIndex(n => n.id === notificationId);
      if (index !== -1) {
        this.inPageNotifications[index].visible = false;
        // Remove from array after animation completes
        setTimeout(() => {
          const currentIndex = this.inPageNotifications.findIndex(n => n.id === notificationId);
          if (currentIndex !== -1) {
            this.inPageNotifications.splice(currentIndex, 1);
          }
        }, 300); // Match CSS transition duration
      }
    },

    switchToNotificationSender(senderId) {
      // Find the user in our user lists
      const user = this.uniqueUsers.find(u => u.userID === senderId);
      if (user) {
        this.selectUser(user);
        // Dismiss all notifications from this sender
        this.inPageNotifications.forEach(notif => {
          if (notif.senderId === senderId) {
            this.dismissInPageNotification(notif.id);
          }
        });
      }
    },

    dismissAllInPageNotifications() {
      this.inPageNotifications.forEach(notif => {
        this.dismissInPageNotification(notif.id);
      });
    },

    // Enhanced notification handling with sound (optional)
    playNotificationSound() {
      // Optional: Add a subtle notification sound
      // You can uncomment this if you want audio notifications
      /*
      try {
        const audio = new Audio('/notification-sound.mp3');
        audio.volume = 0.3;
        audio.play().catch(e => console.log('Could not play notification sound:', e));
      } catch (e) {
        console.log('Notification sound not available');
      }
      */
    },

    handleIncomingMessage(data) {
      // Check if this message is from a user who is NOT currently active
      if (this.activeUser && data.senderId !== this.activeUser.userID) {
        // This is a message from a non-active user - show in-page notification
        const notification = {
          sender_id: data.senderId,
          user_nickname: data.senderUsername || 'Unknown User',
          chat_preview: data.text || (data.image ? '📷 Photo' : (data.gif ? '🎬 GIF' : 'New message')),
          image_preview: data.image,
          gif_preview: data.gif
        };
        this.addInPageNotification(notification);
      }
    },

    // Global keyboard shortcut handler
    handleGlobalKeydown(event) {
      // Ctrl/Cmd + Shift + D to dismiss all notifications
      if ((event.ctrlKey || event.metaKey) && event.shiftKey && event.key === 'D') {
        event.preventDefault();
        this.dismissAllInPageNotifications();
      }

      // Ctrl/Cmd + Shift + T to test notifications (temporary)
      if ((event.ctrlKey || event.metaKey) && event.shiftKey && event.key === 'T') {
        event.preventDefault();
        this.testNotifications();
      }
    },

    // Temporary test function for notifications
    testNotifications() {
      console.log("🧪 Testing notifications...");
      const testNotification = {
        type: 'chat_message',
        sender_id: 999, // Use a fake user ID
        receiver_id: this.myId,
        user_nickname: 'Test User',
        chat_preview: 'This is a test notification message',
        created_at: new Date().toISOString()
      };

      this.addNotification(testNotification);
      console.log("🧪 Test notification added:", testNotification);
    },
  },
  mounted() {
    console.log("ChatComponent mounted. Setting inChatView to true.");
    this.connectWebSocket();
    this.setInChatView(true);

    // Initialize notification system
    this.initializeRealTimeNotifications();
    this.fetchInitialNotifications();

    // Add keyboard event listener for global shortcuts
    document.addEventListener('keydown', this.handleGlobalKeydown);

    // Watch for new chat notifications from the global store
    watch(this.chatNotifications, (newNotifications, oldNotifications) => {
      console.log("Global chatNotifications changed:", newNotifications);

      // Find new notifications that weren't in the old list
      const oldIds = (oldNotifications || []).map(n => `${n.sender_id}-${n.created_at}`);
      const newNotifs = newNotifications.filter(n =>
        !oldIds.includes(`${n.sender_id}-${n.created_at}`)
      );

      newNotifs.forEach(notif => {
        if (this.activeUser && notif.sender_id === this.activeUser.userID) {
          // If the new notification is for the currently active user, add to messages
          if (!this.messages.some(msg => msg.id === notif.id && msg.timestamp.getTime() === new Date(notif.created_at).getTime())) {
            this.messages.push({
              senderId: notif.sender_id,
              receiverID: notif.receiver_id,
              text: notif.chat_preview,
              timestamp: new Date(notif.created_at),
              senderUsername: notif.user_nickname,
            });
            this.messages.sort((a, b) => a.timestamp.getTime() - b.timestamp.getTime());
            this.clearChatNotifications(notif.sender_id);
          }
        } else if (notif.sender_id !== this.activeUser?.userID) {
          // This is a notification from a non-active user - show in-page notification
          this.addInPageNotification(notif);
        }
      });
    }, { deep: true });
  },
  unmounted() {
    console.log("ChatComponent unmounted. Setting inChatView to false.");
    this.setInChatView(false);

    // Remove keyboard event listener
    document.removeEventListener('keydown', this.handleGlobalKeydown);

    // Explicitly close the WebSocket connection when the component is unmounted
    if (this.socket && this.socket.readyState === WebSocket.OPEN) {
      console.log("Closing Chat WebSocket connection.");
      this.socket.close(1000, "Component unmounted"); // Code 1000 for normal closure
    }
  },
};
</script>
<template>
  <div class="chat-container">
    <!-- Users Sidebar -->
    <div class="users">
      <!-- Recent Chats Section -->
      <div class="users-section" v-if="usersWithChatHistory.length > 0">
        <div class="users-section-title">Recent Chats</div>
        <div
          v-for="user in usersWithChatHistory"
          :key="user.userID"
          :class="['user-item', { active: user.userID === activeUser?.userID, online: Boolean(user.status) }]"
          @click="selectUser(user)"
        >
          <div class="user-info">
            <span class="username">{{ user.username }}</span>
            <!-- Debug: Show user ID and count -->
            <span v-if="unreadCounts[user.userID] && unreadCounts[user.userID] > 0"
                  :class="['notification-badge', { 'large-count': unreadCounts[user.userID] > 9 }]"
                  :title="`User ID: ${user.userID}, Count: ${unreadCounts[user.userID]}`">
              {{ unreadCounts[user.userID] > 99 ? '99+' : unreadCounts[user.userID] }}
            </span>
          </div>
          <span v-if="Boolean(user.status)" class="status-indicator">●</span>
        </div>
      </div>

      <!-- Other Users Section -->
      <div class="users-section" v-if="usersWithoutChatHistory.length > 0">
        <div class="users-section-title">Other Users</div>
        <div
          v-for="user in usersWithoutChatHistory"
          :key="user.userID"
          :class="['user-item', { active: user.userID === activeUser?.userID, online: Boolean(user.status) }]"
          @click="selectUser(user)"
        >
          <div class="user-info">
            <span class="username">{{ user.username }}</span>
            <!-- Debug: Show user ID and count -->
            <span v-if="unreadCounts[user.userID] && unreadCounts[user.userID] > 0"
                  :class="['notification-badge', { 'large-count': unreadCounts[user.userID] > 9 }]"
                  :title="`User ID: ${user.userID}, Count: ${unreadCounts[user.userID]}`">
              {{ unreadCounts[user.userID] > 99 ? '99+' : unreadCounts[user.userID] }}
            </span>
          </div>
          <span v-if="Boolean(user.status)" class="status-indicator">●</span>
        </div>
      </div>
    </div>

    <!-- Chat Window -->
    <div class="chat-window" v-if="activeUser" :key="activeUser.userID">
      <div class="chat-header">
        <h3>{{ activeUser.username }}</h3>
        <span v-if="Boolean(activeUser.status)" class="online-status">Online</span>
      </div>
      <div class="messages">
        <div class="sent-container">
          <div
            v-for="(msg, index) in messages"
            :key="index"
            :class="{ sent: msg.senderId === myId, received: msg.senderId !== myId }"
          >
            <div class="message-date" v-if="index === 0 || new Date(messages[index - 1].timestamp).toDateString() !== new Date(msg.timestamp).toDateString()">
              {{ formatMessageDate(msg.timestamp) }}
            </div>

            <!-- Display image if present -->
            <div v-if="msg.image" class="message-image">
              <img :src="`http://localhost:8080${msg.image}`" alt="Shared image" @click="openImageModal(msg.image)" />
            </div>

            <!-- Display GIF if present -->
            <div v-if="msg.gif" class="message-gif">
              <img :src="`http://localhost:8080${msg.gif}`" alt="Shared GIF" @click="openImageModal(msg.gif)" />
            </div>

            <!-- Display text if present -->
            <div v-if="msg.text" class="message-text">
              {{ msg.text }}
            </div>
          </div>
        </div>
      </div>

      <div class="input">
        <button @click="toggleEmojiPicker" class="emoji-button">😀</button>

        <!-- File upload buttons -->
        <input type="file" ref="imageInput" @change="handleImageSelect" accept="image/*" style="display: none" />
        <input type="file" ref="gifInput" @change="handleGifSelect" accept="image/gif" style="display: none" />

        <button @click="$refs.imageInput.click()" class="file-button" title="Upload Image">📷</button>
        <button @click="$refs.gifInput.click()" class="file-button" title="Upload GIF">🎬</button>

        <input
          v-model="newMessage"
          @keyup.enter="sendMessage"
          placeholder="Type a message..."
        />
        <Button @click="sendMessage" :disabled="!canSendMessage">
          <img src="../assets/send.png" alt="send" class="send-icon">
        </Button>

        <!-- Preview selected files -->
        <div v-if="selectedImage || selectedGif" class="file-preview">
          <div v-if="selectedImage" class="preview-item">
            <img :src="selectedImage.preview" alt="Selected image" />
            <button @click="removeSelectedImage" class="remove-file">×</button>
          </div>
          <div v-if="selectedGif" class="preview-item">
            <img :src="selectedGif.preview" alt="Selected GIF" />
            <button @click="removeSelectedGif" class="remove-file">×</button>
          </div>
        </div>

        <div v-if="showEmojiPicker" class="emoji-picker-container">
          <Vue3EmojiPicker
            @select="onSelectEmoji"
            :native="true"
            :hide-search="false"
            :hide-group-icons="false"
          />
        </div>
      </div>
    </div>

    <!-- In-Page Notifications -->
    <div class="in-page-notifications">
      <!-- Notification counter (optional) -->
      <div v-if="inPageNotifications.length > 1" class="notification-counter">
        {{ inPageNotifications.length }} new messages
      </div>

      <transition-group name="notification" tag="div">
        <div
          v-for="notification in inPageNotifications"
          :key="notification.id"
          :class="['notification-toast', { 'notification-exit': !notification.visible }]"
          @click="switchToNotificationSender(notification.senderId)"
          role="alert"
          :aria-label="`New message from ${notification.senderName}`"
          tabindex="0"
          @keydown.enter="switchToNotificationSender(notification.senderId)"
          @keydown.escape="dismissInPageNotification(notification.id)"
        >
          <div class="notification-header">
            <div class="notification-sender">{{ notification.senderName }}</div>
            <button
              class="notification-close"
              @click.stop="dismissInPageNotification(notification.id)"
            >
              ×
            </button>
          </div>

          <div class="notification-content">
            <!-- Show image preview if available -->
            <div v-if="notification.imagePreview" class="notification-media">
              <img :src="`http://localhost:8080${notification.imagePreview}`" alt="Image preview" />
              <span class="media-label">📷 Photo</span>
            </div>

            <!-- Show GIF preview if available -->
            <div v-else-if="notification.gifPreview" class="notification-media">
              <img :src="`http://localhost:8080${notification.gifPreview}`" alt="GIF preview" />
              <span class="media-label">🎬 GIF</span>
            </div>

            <!-- Show text message -->
            <div v-else class="notification-message">
              {{ notification.message }}
            </div>
          </div>

          <div class="notification-action">
            <span class="click-hint">Click to view conversation</span>
          </div>
        </div>
      </transition-group>
    </div>
  </div>
</template>

<style scoped>
.p-button:hover{
  background-color: black !important;
  box-shadow: rgba(0, 0, 0, 0.24) 0px 3px 8px;
  border: none !important;
}
.send-icon {
  width: 15px; /* Adjust the size as needed */
  height: auto;
}
.chat-container {
  display: flex;
  height: 100vh;
  border: 1px solid #ccc;
  border-radius: 8px;
  overflow: hidden;
  font-family: Arial, sans-serif;
  padding-top: 80px;
}
.users {
  width: 25%;
  background: #f4f4f4;
  /* padding: 1rem; */
  overflow-y: auto;
}

.users::-webkit-scrollbar {
    display: none; /* Hides the scrollbar */
}

/* .users-section {
  margin-bottom: 20px;
} */
.users-section-title {
  padding: 10px 15px;
  font-weight: bold;
  color: #666;
  background-color: #f4f4f4;
  border-bottom: 1px solid #ddd;
  font-size: 12px;
  text-transform: uppercase;
  letter-spacing: 0.5px;
}

.users-section:not(:last-child) {
  border-bottom: 2px solid #e0e0e0;
}

.user-item {
  padding: 18px;
  border-bottom: 1px solid #ddd;
  cursor: pointer;
  background-color: white;
  color: black;
  display: flex;
  justify-content: space-between;
  align-items: center;
  transition: background-color 0.2s ease;
}

.user-info {
  display: flex;
  align-items: center;
  gap: 8px;
  flex: 1;
}

.username {
  flex: 1;
}

.notification-badge {
  background-color: #ff4444;
  color: white;
  border-radius: 50%;
  min-width: 18px;
  height: 18px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 11px;
  font-weight: bold;
  padding: 0 4px;
  box-sizing: border-box;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.3);
  border: 2px solid white;
  margin-left: auto;
  flex-shrink: 0;
}

/* Handle larger numbers */
.notification-badge.large-count {
  min-width: 22px;
  padding: 0 6px;
  border-radius: 11px;
  font-size: 10px;
}

.user-item:hover {
  background-color: #f0f0f0;
}

.user-item.active {
  font-weight: bold;
  background-color: #F7F7F7 !important;
}

.status-indicator {
  color: #4CAF50;
  font-size: 12px;
}

.user-item.online .status-indicator {
  color: #4CAF50;
}

.chat-window {
  flex: 1;
  display: flex;
  flex-direction: column;
}
.messages {
  flex: 1;
  padding: 1rem;
  overflow-y: auto;
  background: #fff;
}

.sent-container {
  display: flex;
  flex-direction: column; /* Stack messages vertically */
  align-items: flex-end; /* Align sent messages to the right */
}

.sent {
  background-color: #000;
    padding: 12px 15PX;
    margin: 2px;
    border-radius: 15px 15px 5px 15px;
    align-self: flex-end;
    color: #fff;
    width: fit-content;
    max-width: 50%;
}

.received {
  background-color: #DFDFDF;
  padding: 12px 15PX;
  margin: 2px;
  border-radius: 15px 15px 15px 5px;
  color: black;
  align-self: flex-start; /* Align received messages to the left */
  width: fit-content;
  max-width: 50%;
}

/* .sent {
  text-align: right;
  background-color: rgb(0, 255, 140);
  padding: 6px;
  margin: 4px;
  border-radius: 8px;
}
.received {
  text-align: left;
  background-color: rgb(0, 0, 0);
  padding: 6px;
  margin: 4px;
  border-radius: 8px;
  color: white;
} */
.input {
  padding: 10px;
  display: flex;
  background-color: white;
  position: relative;
}
input {
  flex: 1;
    padding: 13px;
    border: 1px solid #DFDFDF;
    border-radius: 10px;
    background-color: white;
    outline: none;
    font-size: 1rem;
    color: black;
    box-sizing: border-box !important;
    word-wrap: break-word !important;
    overflow-wrap: break-word !important;
    min-width: 0 !important; /* Allows flex item to shrink below content size */
}
button{
  margin-left: 10px;
    padding: 10px 20px;
    border-radius: 10px;
    border: none;
    background-color: black;
    color: #fff;
    cursor: pointer;
    box-shadow: rgba(100, 100, 111, 0.2) 0px 7px 29px 0px;
    transition: all 0.4s ease;
}

.chat-header {
  padding: 15px;
  background-color: #f4f4f4;
  border-bottom: 1px solid #ddd;
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.chat-header h3 {
  margin: 0;
  color: #333;
}

.online-status {
  color: #4CAF50;
  font-size: 0.9em;
}

.message-date {
  text-align: center;
  color: #777;
  font-size: 0.8em;
  margin-bottom: 5px;
}

.emoji-button {
  padding: 8px;
  font-size: 1.2rem;
  background: none;
  border: none;
  cursor: pointer;
  transition: transform 0.2s ease;
}

.emoji-button:hover {
  transform: scale(1.1);
}

.emoji-picker-container {
  position: absolute;
  bottom: 100%;
  right: 0;
  z-index: 1000;
}

/* File upload and preview styles */
.file-button {
  padding: 8px;
  font-size: 1.2rem;
  background: none;
  border: none;
  cursor: pointer;
  transition: transform 0.2s ease;
  margin-left: 5px;
}

.file-button:hover {
  transform: scale(1.1);
}

.file-preview {
  position: absolute;
  bottom: 100%;
  left: 0;
  right: 0;
  background: white;
  border: 1px solid #ddd;
  border-radius: 8px;
  padding: 10px;
  margin-bottom: 5px;
  display: flex;
  gap: 10px;
}

.preview-item {
  position: relative;
  display: inline-block;
}

.preview-item img {
  max-width: 100px;
  max-height: 100px;
  border-radius: 4px;
  object-fit: cover;
}

.remove-file {
  position: absolute;
  top: -5px;
  right: -5px;
  background: red;
  color: white;
  border: none;
  border-radius: 50%;
  width: 20px;
  height: 20px;
  cursor: pointer;
  font-size: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
}

/* Message image styles */
.message-image img,
.message-gif img {
  max-width: 200px;
  max-height: 200px;
  border-radius: 8px;
  cursor: pointer;
  object-fit: cover;
  margin-bottom: 5px;
}

.message-image img:hover,
.message-gif img:hover {
  opacity: 0.8;
}

.message-text {
  margin-top: 5px;
}

/* In-Page Notifications */
.in-page-notifications {
  position: fixed;
  top: 100px;
  right: 20px;
  z-index: 1000;
  pointer-events: none;
}

.notification-counter {
  background: rgba(0, 0, 0, 0.8);
  color: white;
  padding: 6px 12px;
  border-radius: 16px;
  font-size: 12px;
  text-align: center;
  margin-bottom: 10px;
  pointer-events: auto;
  animation: pulse 2s infinite;
}

@keyframes pulse {
  0% { opacity: 0.8; }
  50% { opacity: 1; }
  100% { opacity: 0.8; }
}

.notification-toast {
  background: white;
  border: 1px solid #ddd;
  border-radius: 8px;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
  margin-bottom: 10px;
  max-width: 320px;
  min-width: 280px;
  pointer-events: auto;
  cursor: pointer;
  transition: all 0.3s ease;
  overflow: hidden;
}

.notification-toast:hover {
  box-shadow: 0 6px 16px rgba(0, 0, 0, 0.2);
  transform: translateY(-2px);
}

.notification-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 12px 16px 8px;
  border-bottom: 1px solid #f0f0f0;
}

.notification-sender {
  font-weight: bold;
  color: #333;
  font-size: 14px;
}

.notification-close {
  background: none;
  border: none;
  font-size: 18px;
  color: #999;
  cursor: pointer;
  padding: 0;
  width: 20px;
  height: 20px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 50%;
  transition: background-color 0.2s ease;
}

.notification-close:hover {
  background-color: #f0f0f0;
  color: #666;
}

.notification-content {
  padding: 8px 16px;
}

.notification-media {
  display: flex;
  align-items: center;
  gap: 10px;
}

.notification-media img {
  width: 40px;
  height: 40px;
  border-radius: 4px;
  object-fit: cover;
}

.media-label {
  font-size: 13px;
  color: #666;
  font-weight: 500;
}

.notification-message {
  font-size: 13px;
  color: #555;
  line-height: 1.4;
  max-height: 60px;
  overflow: hidden;
  text-overflow: ellipsis;
}

.notification-action {
  padding: 8px 16px 12px;
  border-top: 1px solid #f0f0f0;
}

.click-hint {
  font-size: 11px;
  color: #999;
  font-style: italic;
}

/* Notification animations */
.notification-enter-active {
  transition: all 0.3s ease;
}

.notification-leave-active {
  transition: all 0.3s ease;
}

.notification-enter-from {
  opacity: 0;
  transform: translateX(100%);
}

.notification-leave-to {
  opacity: 0;
  transform: translateX(100%);
}

.notification-exit {
  opacity: 0;
  transform: translateX(100%);
}

/* Responsive design for mobile */
@media (max-width: 768px) {
  .in-page-notifications {
    top: 80px;
    right: 10px;
    left: 10px;
  }

  .notification-toast {
    max-width: none;
    min-width: auto;
  }
}
</style>
