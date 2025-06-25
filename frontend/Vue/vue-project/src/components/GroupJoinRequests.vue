<script setup>
import { ref, onMounted, onUnmounted, computed } from 'vue'
import axios from 'axios'
import { notificationService } from '@/services/notificationService'
import { useNotifications } from '@/composables/useNotifications'

const { getNotificationsByType, markAsRead, removeNotification } = useNotifications()
const notifications = computed(() => getNotificationsByType('group_request').value)
const processingStatus = ref({})

// This function is no longer needed as notifications are managed by the composable
// const fetchNotifications = async () => { ... }

const handleRequest = async (notif, action) => {
    console.log(`[DEBUG] Handling ${action} request for notification:`, notif)
    processingStatus.value[notif.id] = true
    
    try {
        const response = await axios.post('http://localhost:8080/api/group/handle-request', {
            group_id: notif.group_id,
            user_id: notif.sender_id,
            action: action
        }, {
            headers: {
                Authorization: `Bearer ${localStorage.getItem('session_token')}`
            }
        })
        
        console.log(`[DEBUG] ${action} response:`, response.data)
        
        if (response.data.success) {
            // Remove the notification from the global store
            removeNotification(notif.id)
            alert(`Successfully ${action}ed request from ${response.data.user_nickname} for ${response.data.group_name}`)
        }
    } catch (err) {
        console.error(`[ERROR] ${action} request failed:`, err)
        alert(`Failed to ${action} request: ${err.response?.data?.message || err.message}`)
    } finally {
        processingStatus.value[notif.id] = false
    }
}

const acceptRequest = (notif) => handleRequest(notif, 'accept')
const denyRequest = (notif) => handleRequest(notif, 'deny')

// Real-time notifications are now handled by the global composable
// No need for component-specific handlers
</script>

<template>
    <div class="notification-container">
        <h2>Group Join Requests</h2>
        
        <div v-if="notifications.length === 0" class="no-requests">
            No pending group requests
        </div>
        
        <div v-else v-for="notif in notifications" 
             :key="notif.id" 
             class="notif-card">
            
            <div class="notif-content">
                <div class="notif-header">
                    <div class="user-info">
                      <img v-if="notif.user_avatar" 
                         :src="notif.user_avatar" 
                         class="user-avatar"
                         alt="User avatar"
                         >
                      <div v-else class="avatar-placeholder">
                          {{ notif.user_nickname?.charAt(0) || '👤' }}
                      </div>
                        <span class="user-name">{{ notif.user_nickname }}</span>
                        <span class="request-text"> wants to join </span>
                        <span class="group-name">{{ notif.group_name }}</span>
                    </div>
                </div>
                <!-- <p class="notif-message">{{ notif.message }}</p> -->
            </div>
            
            <div class="notif-actions" :class="{ 'processing': processingStatus[notif.id] }">
                <button 
                    @click="acceptRequest(notif)"
                    :disabled="processingStatus[notif.id]"
                    class="btn-accept">
                    Accept
                </button>
                <button 
                    @click="denyRequest(notif)"
                    :disabled="processingStatus[notif.id]"
                    class="btn-deny">
                    Deny
                </button>
            </div>
        </div>
    </div>
</template>
<style scoped>
.user-name, .group-name{
  font-weight: bold;
}
.user-info{
  display: flex;
    align-items: center;
    gap: 5px;
}
.user-avatar{
  width: 40px;
  height: 40px;
  border-radius: 50px;
  margin-right: 10px;
  object-fit: cover !important;
}
.notification-container {
  max-width: 600px;
  margin: 0 auto;
  padding: 100px 20px 20px;
}
.notif-card {
  background-color: #f9f9f9;
  border: 1px solid #ddd;
  border-left: 4px solid #007bff;
  border-radius: 8px;
  padding: 15px;
  margin: 15px 0;
  box-shadow: 0 1px 4px rgba(0, 0, 0, 0.05);
  display: flex;
  justify-content: space-between;
}

.notif-text {
  margin-bottom: 10px;
  font-size: 15px;
  line-height: 1.4;
}

.notif-label {
  font-weight: bold;
  color: #555;
}

.notif-message {
  display: block;
  margin-top: 5px;
  color: #333;
}

.notif-actions {
  display: flex;
  gap: 10px;
  justify-content: flex-end;
}

.btn-accept,
.btn-deny {
  padding: 5px 12px;
  border: none;
  border-radius: 5px;
  font-size: 14px;
  cursor: pointer;
}

.btn-accept {
  cursor: pointer;
    background: transparent;
    border: none;
    color: green;
    text-transform: uppercase;
    font-family: sora;
    font-weight: 700;
    opacity: 0.5;
    transition: all 0.4s ease;
}

.btn-accept:hover{
  opacity: 1;
}

.btn-deny {
  cursor: pointer;
    background: transparent;
    border: none;
    color: #dc3545;
    text-transform: uppercase;
    font-family: sora;
    font-weight: 700;
    opacity: 0.5;
    transition: all 0.4s ease;
}

.btn-deny:hover{
  opacity: 1;
}
</style>
