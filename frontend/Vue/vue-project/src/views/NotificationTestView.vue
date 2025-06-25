<template>
  <div class="notification-test-container">
    <h1>Notification System Test</h1>
    
    <div class="test-section">
      <h2>Connection Status</h2>
      <div class="status-indicator" :class="{ connected: isConnected, disconnected: !isConnected }">
        {{ isConnected ? '✅ Connected' : '❌ Disconnected' }}
      </div>
    </div>

    <div class="test-section">
      <h2>Notification Counts</h2>
      <div class="count-grid">
        <div class="count-item">
          <span class="count-label">Total Unread:</span>
          <Badge :value="unreadCount" severity="danger" />
        </div>
        <div class="count-item">
          <span class="count-label">Group Requests:</span>
          <Badge :value="groupRequestCount" severity="info" />
        </div>
        <div class="count-item">
          <span class="count-label">Group Invites:</span>
          <Badge :value="groupInviteCount" severity="success" />
        </div>
        <div class="count-item">
          <span class="count-label">Chat Messages:</span>
          <Badge :value="chatNotificationCount" severity="warning" />
        </div>
      </div>
    </div>

    <div class="test-section">
      <h2>Recent Notifications</h2>
      <div v-if="notifications.length === 0" class="no-notifications">
        No notifications yet
      </div>
      <div v-else class="notification-list">
        <div v-for="notif in notifications.slice(0, 5)" :key="notif.id" class="notification-item">
          <div class="notification-content">
            <span class="notification-type">{{ notif.type }}</span>
            <span class="notification-message">{{ notif.message }}</span>
            <span class="notification-time">{{ formatTime(notif.created_at) }}</span>
          </div>
          <Badge v-if="!notif.seen" value="NEW" severity="danger" />
        </div>
      </div>
    </div>

    <div class="test-section">
      <h2>Test Actions</h2>
      <div class="action-buttons">
        <Button @click="showTestToast" label="Test Toast" severity="info" />
        <Button @click="markAllAsRead" label="Mark All Read" severity="secondary" />
        <Button @click="clearChatNotifications" label="Clear Chat" severity="warning" />
        <Button @click="toggleChatView" :label="isInChatView ? 'Leave Chat' : 'Enter Chat'" severity="help" />
        <Button @click="refreshNotifications" label="Refresh" severity="success" />
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed, ref, onMounted } from 'vue'
import { useNotifications } from '@/composables/useNotifications'
import { notificationService } from '@/services/notificationService'
import { useToast } from 'primevue/usetoast'
import Badge from 'primevue/badge'
import Button from 'primevue/button'

const toast = useToast()
const {
  notifications,
  chatNotifications,
  unreadCount,
  getChatNotificationCount,
  getUnreadCountByType,
  markAllAsRead: globalMarkAllAsRead,
  clearAllChatNotifications,
  setInChatView,
  fetchInitialNotifications,
  showToastNotification
} = useNotifications()

const isConnected = ref(false)
const isInChatView = ref(false)

// Computed counts
const groupRequestCount = computed(() => getUnreadCountByType('group_request').value)
const groupInviteCount = computed(() => getUnreadCountByType('group_invite').value)
const chatNotificationCount = computed(() => getChatNotificationCount.value)

// Test functions
const showTestToast = () => {
  showToastNotification({
    type: 'test',
    message: 'This is a test notification',
    user_nickname: 'Test User'
  })
}

const markAllAsRead = () => {
  globalMarkAllAsRead()
  toast.add({
    severity: 'success',
    summary: 'Success',
    detail: 'All notifications marked as read',
    life: 3000
  })
}

const refreshNotifications = async () => {
  await fetchInitialNotifications()
  toast.add({
    severity: 'info',
    summary: 'Refreshed',
    detail: 'Notifications refreshed',
    life: 3000
  })
}

const formatTime = (timestamp) => {
  if (!timestamp) return 'Unknown'
  const date = new Date(timestamp)
  return date.toLocaleTimeString()
}

// Monitor connection status
onMounted(() => {
  // Check initial connection status
  isConnected.value = notificationService.getConnectionStatus()
  
  // Listen for connection status changes
  notificationService.onNotification((notification) => {
    if (notification.type === 'connection') {
      isConnected.value = notification.status === 'connected'
    }
  })
})
</script>

<style scoped>
.notification-test-container {
  max-width: 800px;
  margin: 0 auto;
  padding: 100px 20px 20px;
}

.test-section {
  margin-bottom: 30px;
  padding: 20px;
  border: 1px solid #ddd;
  border-radius: 8px;
  background: #f9f9f9;
}

.test-section h2 {
  margin-top: 0;
  color: #333;
}

.status-indicator {
  padding: 10px 15px;
  border-radius: 5px;
  font-weight: bold;
  text-align: center;
}

.status-indicator.connected {
  background-color: #d4edda;
  color: #155724;
  border: 1px solid #c3e6cb;
}

.status-indicator.disconnected {
  background-color: #f8d7da;
  color: #721c24;
  border: 1px solid #f5c6cb;
}

.count-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 15px;
}

.count-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 10px;
  background: white;
  border-radius: 5px;
  border: 1px solid #ddd;
}

.count-label {
  font-weight: bold;
  color: #555;
}

.no-notifications {
  text-align: center;
  color: #666;
  font-style: italic;
  padding: 20px;
}

.notification-list {
  max-height: 300px;
  overflow-y: auto;
}

.notification-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 10px;
  margin-bottom: 10px;
  background: white;
  border-radius: 5px;
  border: 1px solid #ddd;
}

.notification-content {
  display: flex;
  flex-direction: column;
  gap: 5px;
}

.notification-type {
  font-weight: bold;
  color: #007bff;
  text-transform: uppercase;
  font-size: 0.8em;
}

.notification-message {
  color: #333;
}

.notification-time {
  color: #666;
  font-size: 0.8em;
}

.action-buttons {
  display: flex;
  gap: 10px;
  flex-wrap: wrap;
}

@media (max-width: 600px) {
  .count-grid {
    grid-template-columns: 1fr;
  }
  
  .action-buttons {
    flex-direction: column;
  }
}
</style>
