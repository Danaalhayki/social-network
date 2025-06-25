<!-- GroupChatComponent.vue -->
<script>
import Vue3EmojiPicker from 'vue3-emoji-picker';
import 'vue3-emoji-picker/css';
import { useRouter } from 'vue-router';

export default {
  components: {
    Vue3EmojiPicker
  },
  setup() {
    const router = useRouter();
    
    const goBack = () => {
      router.go(-1);
    };

    return {
      goBack
    };
  },
  data() {
    return {
      socket: null,
      messages: [],
      newMessage: "",
      groups: [], // List of groups the user is a member of
      activeGroup: null,
      members: [], // Members of the active group
      myId: null,
      showEmojiPicker: false,
      loading: true,
      error: null
    };
  },
  methods: {
    async fetchUserGroups() {
      try {
        const token = localStorage.getItem("session_token");
        if (!token) {
          this.error = "Session token missing. Please log in.";
          return;
        }
        
        const response = await fetch('/api/user-groups', {
          headers: {
            'Authorization': `Bearer ${token}`
          }
        });
        
        if (!response.ok) {
          throw new Error('Failed to fetch groups');
        }
        
        const data = await response.json();
        this.groups = data.groups || [];
        
        if (this.groups.length > 0) {
          // Auto-select the first group
          this.selectGroup(this.groups[0]);
        }
      } catch (err) {
        this.error = `Error loading groups: ${err.message}`;
        console.error("Error fetching groups:", err);
      } finally {
        this.loading = false;
      }
    },
    
    selectGroup(group) {
      // Close previous WebSocket if exists
      if (this.socket && this.socket.readyState === WebSocket.OPEN) {
        this.socket.close();
      }
      
      this.activeGroup = group;
      this.members = [];
      this.messages = [];
      this.connectGroupWebSocket(group.id);
    },
    
    connectGroupWebSocket(groupId) {
      const token = localStorage.getItem("session_token");
      if (!token) {
        this.error = "Session token missing. Cannot open WebSocket.";
        return;
      }

      this.socket = new WebSocket(`ws://localhost:8080/group-ws?session_token=${token}&group_id=${groupId}`);

      this.socket.onopen = () => {
        console.log(`Connected to WebSocket for group ${groupId}`);
        // Request chat history
        this.fetchGroupHistory();
      };

      this.socket.onerror = (err) => {
        console.error("WebSocket error:", err);
        this.error = "Failed to connect to chat server";
      };

      this.socket.onclose = () => {
        console.warn("WebSocket connection closed");
      };

      this.socket.onmessage = (event) => {
        const data = JSON.parse(event.data);
        console.log("Received data:", data);

        if (data.type === "groupPresence") {
          this.members = data.members || [];
          this.myId = parseInt(localStorage.getItem("user_id")); // Get user ID from storage
        } else if (data.type === "fetchHistory") {
          this.messages = data.history ? data.history.reverse() : [];
        } else if (data.type === "message") {
          this.messages.push(data);
          // Auto-scroll to bottom on new message
          this.$nextTick(() => {
            const container = this.$refs.messagesContainer;
            if (container) {
              container.scrollTop = container.scrollHeight;
            }
          });
        }
      };
    },
    
    fetchGroupHistory() {
      if (!this.socket || this.socket.readyState !== WebSocket.OPEN || !this.activeGroup) {
        return;
      }
      
      const historyRequest = {
        type: "fetchHistory",
        groupId: this.activeGroup.id,
        offset: 0,
        limit: 50,
      };

      this.socket.send(JSON.stringify(historyRequest));
    },
    
    sendMessage() {
      if (!this.newMessage.trim() || !this.activeGroup || !this.socket) return;

      const message = {
        type: "message",
        groupId: this.activeGroup.id,
        content: this.newMessage.trim(),
      };

      this.socket.send(JSON.stringify(message));
      this.newMessage = "";
    },
    
    toggleEmojiPicker() {
      this.showEmojiPicker = !this.showEmojiPicker;
    },
    
    onSelectEmoji(emoji) {
      this.newMessage += emoji.i; // Use `emoji.i` for the native emoji character
      this.showEmojiPicker = false;
    },
    
    formatTime(timestamp) {
      if (!timestamp) return '';
      const date = new Date(timestamp);
      const today = new Date();
      const yesterday = new Date(today);
      yesterday.setDate(yesterday.getDate() - 1);
      
      // Format the time
      const timeStr = date.toLocaleTimeString([], {hour: '2-digit', minute:'2-digit'});
      
      // Check if it's today, yesterday, or another date
      if (date.toDateString() === today.toDateString()) {
        return `Today at ${timeStr}`;
      } else if (date.toDateString() === yesterday.toDateString()) {
        return `Yesterday at ${timeStr}`;
      } else {
        return `${date.toLocaleDateString()} at ${timeStr}`;
      }
    }
  },
  mounted() {
    this.fetchUserGroups();
    // Get current user ID
    this.myId = parseInt(localStorage.getItem("user_id") || '0');
  }
};
</script>

<template>
  <div class="group-chat-container">
    <!-- Back button -->
    <div class="back-nav">
      <button class="back-button" @click="goBack">
        ← Back to Groups
      </button>
    </div>

    <!-- Loading / Error states -->
    <div v-if="loading" class="loading-state">
      Loading groups...
    </div>
    
    <div v-if="error" class="error-state">
      {{ error }}
    </div>
    
    <div v-if="!loading && !error" class="chat-layout">
      <!-- Groups Sidebar -->
      <div class="groups-sidebar">
        <h3 class="sidebar-title">Your Groups</h3>
        
        <div v-if="groups.length === 0" class="empty-state">
          You are not a member of any groups.
        </div>
        
        <div v-else class="group-list">
          <div
            v-for="group in groups"
            :key="group.id"
            :class="['group-item', { active: activeGroup?.id === group.id }]"
            @click="selectGroup(group)"
          >
            <div class="group-name">{{ group.name }}</div>
            <div class="group-preview">
              <span v-if="group.last_message" class="last-message">
                <strong>{{ group.last_sender }}:</strong> {{ group.last_message }}
              </span>
              <!-- <span v-else class="no-messages">No messages yet</span> -->
            </div>
            <div class="group-meta">
              <span class="member-count">{{ group.member_count }} members</span>
            </div>
          </div>
        </div>
      </div>

      <!-- Chat Window -->
      <div class="chat-window" v-if="activeGroup">
        <div class="chat-header">
          <h3>{{ activeGroup.name }}</h3>
          <!-- <div class="member-count">{{ members.length }} members online</div> -->
        </div>
        
        <div ref="messagesContainer" class="messages">
          <div v-if="messages.length === 0" class="empty-chat">
            No messages in this group yet. Be the first to say hello!
          </div>
          
          <div v-else class="messages-list">
            <div
              v-for="(msg, index) in messages"
              :key="index"
              :class="['message-item', { 'my-message': msg.senderId === myId }]"
            >
              <div class="message-date" v-if="index === 0 || new Date(messages[index - 1].timestamp).toDateString() !== new Date(msg.timestamp).toDateString()">
                {{ new Date(msg.timestamp).toLocaleDateString() }}
              </div>
              <div class="message-sender" v-if="msg.senderId !== myId">
                {{ msg.senderNickname || msg.senderUsername }}
              </div>
              <div class="message-content">
                {{ msg.content }}
                <span class="message-time">{{ formatTime(msg.timestamp) }}</span>
              </div>
            </div>
          </div>
        </div>

        <div class="input-area">
          <button @click="toggleEmojiPicker" class="emoji-button">😀</button>
          <input
            v-model="newMessage"
            @keyup.enter="sendMessage"
            placeholder="Type a message..."
            class="message-input"
          />
          <button @click="sendMessage" class="send-button">
            <img src="../assets/send.png" alt="send" class="send-icon">
          </button>
          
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
      
      <!-- No group selected state -->
      <div v-else class="no-group-selected">
        <p>Select a group to start chatting</p>
      </div>
      
      <!-- Members Sidebar -->
      <div class="members-sidebar" v-if="activeGroup">
        <!-- <h3 class="sidebar-title">Members ({{ members.length }})</h3> -->
        
        <div class="members-list">
          <div
            v-for="member in members"
            :key="member.userID"
            :class="['member-item', { 'online': member.online }]"
          >
            <div class="member-avatar" v-if="member.avatar">
              <img :src="member.avatar" :alt="member.nickname || member.username">
            </div>
            <div class="avatar-placeholder" v-else></div>
            
            <div class="member-info">
              <div class="member-name">
                {{ member.nickname || member.username }}
                <span v-if="member.userID === activeGroup.creator_id" class="creator-badge">Creator</span>
              </div>
              <div class="member-status">
                {{ member.online ? 'Online' : 'Offline' }}
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.group-chat-container {
  height: 100vh;
  width: 100%;
  display: flex;
  flex-direction: column;
  background-color: #ffffff;
  padding-top: 60px;
}

.back-nav {
  width: 100%;
  padding: 15px;
  background-color: #f8f9fa;
  border-bottom: 1px solid #e9ecef;
  position: fixed;
  top: 60px;
  left: 0;
  z-index: 100;
}

.back-button {
  background: none;
  border: none;
  padding: 8px 16px;
  font-size: 1rem;
  color: #495057;
  cursor: pointer;
  display: flex;
  align-items: center;
  gap: 8px;
  transition: color 0.2s ease;
}

.back-button:hover {
  color: #228be6;
}

.chat-layout {
  display: flex;
  height: calc(100vh - 120px);
  margin-top: 60px;
}

.groups-sidebar {
  width: 280px;
  background-color: #f8f9fa;
  border-right: 1px solid #e9ecef;
  overflow-y: auto;
}

.sidebar-title {
  padding: 20px;
  margin: 0;
  font-size: 1.2rem;
  color: #212529;
  border-bottom: 1px solid #e9ecef;
  background-color: #fff;
}

.group-item {
  padding: 15px 20px;
  border-bottom: 1px solid #e9ecef;
  cursor: pointer;
  transition: background-color 0.2s ease;
}

.group-item:hover {
  background-color: #e9ecef;
}

.group-item.active {
  background-color: #e7f5ff;
  border-left: 4px solid #228be6;
}

.group-name {
  font-weight: 600;
  color: #212529;
  margin-bottom: 6px;
}

.chat-window {
  flex: 1;
  display: flex;
  flex-direction: column;
  background-color: #fff;
}

.chat-header {
  padding: 20px;
  background-color: #fff;
  border-bottom: 1px solid #e9ecef;
  box-shadow: 0 1px 2px rgba(0,0,0,0.05);
}

.chat-header h3 {
  margin: 0;
  color: #212529;
  font-size: 1.2rem;
}

.messages {
  flex: 1;
  padding: 20px;
  overflow-y: auto;
  background-color: #f8f9fa;
}

.message-item {
  margin-bottom: 15px;
  max-width: 70%;
  clear: both;
}

.message-item.my-message {
  float: right;
}

.message-content {
  padding: 12px 16px;
  border-radius: 15px;
  position: relative;
  box-shadow: 0 1px 2px rgba(0,0,0,0.1);
  word-wrap: break-word;
  overflow-wrap: break-word;
  white-space: pre-wrap;
  overflow: hidden;
  box-sizing: border-box;
}

.my-message .message-content {
  background-color: #228be6;
  color: #fff;
}

.message-item:not(.my-message) .message-content {
  background-color: #fff;
  color: #212529;
}

.message-sender {
  font-size: 0.9rem;
  font-weight: 500;
  margin-bottom: 4px;
  color: #495057;
}

.message-time {
  font-size: 0.75rem;
  color: #868e96;
  margin-top: 4px;
  display: block;
}

.input-area {
  padding: 15px 20px;
  background-color: #fff;
  border-top: 1px solid #e9ecef;
  display: flex;
  align-items: center;
  gap: 10px;
}

.message-input {
  flex: 1;
  padding: 12px 16px;
  border: 1px solid #dee2e6;
  border-radius: 25px;
  font-size: 0.95rem;
  transition: border-color 0.2s ease;
}

.message-input:focus {
  outline: none;
  border-color: #228be6;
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

.send-button {
  padding: 8px;
  background: none;
  border: none;
  cursor: pointer;
  transition: transform 0.2s ease;
}

.send-button:hover {
  transform: scale(1.1);
}

.send-icon {
  width: 24px;
  height: 24px;
}

.message-date {
  text-align: center;
  padding: 8px 12px;
  margin: 20px 0;
  color: #868e96;
  font-size: 0.85rem;
  background-color: #fff;
  border-radius: 20px;
  display: inline-block;
  position: relative;
  left: 50%;
  transform: translateX(-50%);
  box-shadow: 0 1px 2px rgba(0,0,0,0.1);
}

.empty-chat {
  display: flex;
  height: 100%;
  justify-content: center;
  align-items: center;
  color: #868e96;
  font-size: 1.1rem;
}

.member-item {
  display: flex;
  align-items: center;
  padding: 10px 15px;
  border-bottom: 1px solid #eee;
}

.member-avatar, .avatar-placeholder {
  width: 36px;
  height: 36px;
  border-radius: 50%;
  margin-right: 10px;
  background-color: #ddd;
  overflow: hidden;
}

.member-avatar img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.member-info {
  flex: 1;
}

.member-name {
  font-weight: bold;
}

.member-status {
  font-size: 0.8em;
  color: #999;
}

.member-item.online .member-status {
  color: #2ecc71;
}

.creator-badge {
  background-color: #ffdd57;
  color: rgba(0, 0, 0, 0.7);
  font-size: 0.7em;
  padding: 1px 4px;
  border-radius: 3px;
  margin-left: 5px;
  vertical-align: middle;
}

.no-group-selected {
  flex: 1;
  display: flex;
  justify-content: center;
  align-items: center;
  color: #999;
}

.empty-state {
  padding: 20px;
  text-align: center;
  color: #999;
}

@media (max-width: 768px) {
  .groups-sidebar {
    width: 240px;
  }
  
  .message-item {
    max-width: 85%;
  }
  
  .input-area {
    padding: 10px;
  }
}
</style>