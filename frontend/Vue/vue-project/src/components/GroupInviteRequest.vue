<script setup>
import { ref, computed, toRaw } from 'vue'
import axios from 'axios'
import { useNotifications } from '@/composables/useNotifications'

const { getNotificationsByType, removeNotification } = useNotifications()
const notifications = computed(() => getNotificationsByType('group_invite').value)
const processingStatus = ref({})

// const markAsRead = async (notifID) => {
//     try {
//         await axios.post('http://localhost:8080/api/groupinvitenotifications/mark-read', {
//             notification_id: notifID
//         }, {
//             headers: { Authorization: `Bearer ${localStorage.getItem('session_token')}` }
//         })
//     } catch (err) {
//         console.error('[ERROR] Failed to mark notification as read:', err)
//     }
// }

// const cancelGroupInvite = async (groupId, userId) => {
//     try {
//         await axios.post('http://localhost:8080/api/group/cancel-invite', {
//             group_id: groupId,
//             user_id: userId
//         }, {
//             headers: { Authorization: `Bearer ${localStorage.getItem('session_token')}` }
//         })
//         console.log('[DEBUG] Successfully canceled group invite')
//     } catch (err) {
//         console.error('[ERROR] Failed to cancel group invite:', err)
//     }
// }

// const handleRequest = async (notif, action) => {
//     console.log(`[DEBUG] Handling ${action} request for notification:`, notif)
//     processingStatus.value[notif.id] = true
    
//     try {
//         const response = await axios.post('http://localhost:8080/api/group/handle-group-request', {
//             group_id: notif.group_id,
//             user_id: notif.receiver_id,
//             action: action
//         }, {
//             headers: { 
//                 Authorization: `Bearer ${localStorage.getItem('session_token')}`,
//                 'Content-Type': 'application/json'
//             }
//         });
        
//         console.log(`[DEBUG] ${action} response:`, response.data);
        
//         if (response.data.success) {
//             alert(response.data.message);
//             await fetchNotifications();
//         }
//     } catch (err) {
//         console.error(`[ERROR] ${action} request failed:`, err);
//         alert(`Failed to ${action} request: ${err.response?.data?.message || err.message}`);
//     } finally {
//         processingStatus.value[notif.id] = false;
//     }
// };

// const denyRequest = async (notif) => {
//     console.log(`[DEBUG] Starting deny request for notification:`, notif);
//     const rawNotif = toRaw(notif);
    
//     processingStatus.value[rawNotif.id] = true;

//     try {
//         const response = await axios.post(
//             'http://localhost:8080/api/group/decline-invite',
//             {
//                 group_id: rawNotif.group_id,
//                 notification_id: rawNotif.id
//             },
//             {
//                 headers: { 
//                     Authorization: `Bearer ${localStorage.getItem('session_token')}`
//                 }
//             }
//         );

//         console.log(`[DEBUG] Decline response:`, response.data);
        
//         // Remove the notification from the local list
//         notifications.value = notifications.value.filter(n => n.id !== rawNotif.id);
        
//         alert('Invitation declined successfully');
//     } catch (err) {
//         console.error(`[ERROR] Decline request failed:`, err);
//         alert(`Failed to decline invite: ${err.response?.data?.message || err.message}`);
//     } finally {
//         processingStatus.value[rawNotif.id] = false;
//     }
// };

const denyRequest = async (notif) => {
    console.log(`[DEBUG] Starting deny request for notification:`, notif);
    const rawNotif = toRaw(notif);
    
    processingStatus.value[rawNotif.id] = true;

    try {
        const response = await axios.post(
            'http://localhost:8080/api/groups/decline-invite',
            {
                group_id: rawNotif.group_id,
                notification_id: rawNotif.id
            },
            {
                headers: { 
                    Authorization: `Bearer ${localStorage.getItem('session_token')}`
                }
            }
        );

        console.log(`[DEBUG] Decline response:`, response.data);
        
        // Remove the notification from the global store
        removeNotification(rawNotif.id);
        
        alert('Invitation declined successfully');
    } catch (err) {
        console.error(`[ERROR] Decline request failed:`, err);
        alert(`Failed to decline invite: ${err.response?.data?.message || err.message}`);
    } finally {
        processingStatus.value[rawNotif.id] = false;
    }
};

const acceptRequest = async (notif) => {
    console.log(`[DEBUG] Starting accept request for notification:`, notif);
    const rawNotif = toRaw(notif);
    
    processingStatus.value[rawNotif.id] = true;

    try {
        const response = await axios.post(
            'http://localhost:8080/api/groups/accept-invite',
            {
                group_id: rawNotif.group_id,
                notification_id: rawNotif.id
            },
            {
                headers: { 
                    Authorization: `Bearer ${localStorage.getItem('session_token')}`
                }
            }
        );

        console.log(`[DEBUG] Accept response:`, response.data);
        
        // Remove the notification from the global store
        removeNotification(rawNotif.id);
        
        alert('Invitation accepted successfully');
    } catch (err) {
        console.error(`[ERROR] Accept request failed:`, err);
        alert(`Failed to accept invite: ${err.response?.data?.message || err.message}`);
    } finally {
        processingStatus.value[rawNotif.id] = false;
    }
};

// fetchNotifications is no longer needed - handled by global composable

// Real-time notification handler is no longer needed - handled by global composable

// Real-time notifications are now handled by the global composable
// No component-specific mounting needed
</script>

<template>
    <div class="notification-container">
        <h2>Group Invites</h2>
        <div v-if="notifications.length === 0" class="no-requests">
            No pending group requests
        </div>
        
        <div v-else v-for="notif in notifications" :key="notif.id" class="notif-card">
            <div class="notif-content">
                <div class="notif-header">
                    <div class="user-info">
                        <img 
                            v-if="notif.user_avatar" 
                            :src="notif.user_avatar" 
                            class="user-avatar"
                            alt="User avatar"
                            @error="notif.user_avatar = '/default-avatar.png'"
                        >
                        <div v-else class="avatar-placeholder">
                            {{ notif.user_nickname?.charAt(0) || '👤' }}
                        </div>
                        <span class="user-name">{{ notif.user_nickname }}</span>
                        <span class="request-text"> wants you to join </span>
                        <span class="group-name">{{ notif.group_name }}</span>
                    </div>
                </div>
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
                    Decline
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
