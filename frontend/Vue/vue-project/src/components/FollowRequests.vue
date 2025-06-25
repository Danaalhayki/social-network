<script setup>
import { ref, onMounted } from 'vue';
import axios from 'axios';
import { useRouter } from 'vue-router';
import { useToast } from 'primevue/usetoast';
import { useNotifications } from '@/composables/useNotifications';

const router = useRouter();
const toast = useToast();
const { notifications, markAsRead, fetchInitialNotifications } = useNotifications();
const requests = ref([]);
const loading = ref(true);
const processing = ref({});

const fetchRequests = async () => {
    try {
        const token = localStorage.getItem('session_token');
        if (!token) {
            await router.push('/login');
            return;
        }

        const { data } = await axios.get('http://localhost:8080/api/follow-requests', {
            headers: {
                'Authorization': `Bearer ${token}`
            }
        });

        requests.value = data.requests;
    } catch (error) {
        console.error("Error fetching requests:", error);
    } finally {
        loading.value = false;
    }
};

// Function to find and mark the corresponding notification as read
const markFollowRequestNotificationAsRead = (senderUserId) => {
    // Find the follow_request notification from this sender
    const notification = notifications.value.find(n =>
        n.type === 'follow_request' &&
        n.sender_id === senderUserId &&
        !n.seen
    );

    if (notification) {
        console.log(`📝 Marking follow_request notification ${notification.id} as read for sender ${senderUserId}`);
        markAsRead(notification.id);
        return true;
    } else {
        console.log(`⚠️ No unread follow_request notification found for sender ${senderUserId}`);
        return false;
    }
};

const processRequest = async (requestId, action) => {
    // Prevent multiple simultaneous requests
    if (processing.value[requestId]) return;

    processing.value[requestId] = true;

    try {
        const token = localStorage.getItem('session_token');
        if (!token) {
            await router.push('/login');
            return;
        }

        // Find the request to get user info for toast and notification marking
        const request = requests.value.find(r => r.request_id === requestId);
        const userName = request?.nickname || 'User';
        const senderUserId = request?.user_id;

        await axios.post(
            'http://localhost:8080/api/process-request',
            { request_id: requestId, action: action },
            {
                headers: {
                    'Authorization': `Bearer ${token}`,
                    'Content-Type': 'application/json'
                }
            }
        );

        // Mark the corresponding notification as read in the frontend
        if (senderUserId) {
            markFollowRequestNotificationAsRead(senderUserId);
        }

        // Refresh notifications to update the count
        await fetchInitialNotifications();

        // Show success toast
        toast.add({
            severity: 'success',
            summary: `Follow Request ${action === 'accept' ? 'Accepted' : 'Declined'}`,
            detail: `You ${action === 'accept' ? 'accepted' : 'declined'} ${userName}'s follow request`,
            life: 3000
        });

        // Refresh the list
        await fetchRequests();
    } catch (error) {
        console.error("Error processing request:", error);

        // Show error toast
        toast.add({
            severity: 'error',
            summary: 'Error',
            detail: `Failed to ${action} follow request. Please try again.`,
            life: 3000
        });
    } finally {
        processing.value[requestId] = false;
    }
};

onMounted(() => {
    fetchRequests();
});
</script>

<template>
    <div class="follow-requests-container">
        <h2>Follow Requests</h2>
        
        <div v-if="loading" class="loading">
            Loading requests...
        </div>
        
        <div v-else-if="requests.length === 0" class="no-requests">
            No pending follow requests
        </div>

        <div v-for="request in requests" 
            :key="request.request_id"
            class="notif-card">
            
            <div class="notif-content">
                <div class="notif-header">
                    <div class="user-info">
                      <img v-if="request.avatar" 
                         :src="request.avatar" 
                         class="user-avatar"
                         alt="User avatar">
                      <div v-else class="avatar-placeholder">
                          {{ request.nickname?.charAt(0) || '👤' }}
                      </div>
                        <span class="user-name">{{ request.nickname }}</span>
                    </div>
                </div>
                <!-- <p class="notif-message">{{ notif.message }}</p> -->
            </div>
            
            <div class="notif-actions">
                <button
                    @click="processRequest(request.request_id, 'accept')"
                    :disabled="processing[request.request_id]"
                    class="btn-accept">
                    {{ processing[request.request_id] ? 'Processing...' : 'Accept' }}
                </button>
                <button
                    @click="processRequest(request.request_id, 'decline')"
                    :disabled="processing[request.request_id]"
                    class="btn-deny">
                    {{ processing[request.request_id] ? 'Processing...' : 'Decline' }}
                </button>
            </div>
        </div>
        
        <!-- <div v-else class="request-list">
            <div v-for="request in requests" :key="request.request_id" class="request-item">
                <div class="user-info">
                    <img :src="request.avatar" class="avatar" />
                    <div>
                        <h3>@{{ request.nickname }}</h3>
                        <p>Requested {{ new Date(request.created_at).toLocaleDateString() }}</p>
                    </div>
                </div>
                
                <div class="actions">
                    <button @click="processRequest(request.request_id, 'accept')" class="accept-btn">
                        Accept
                    </button>
                     <button @click="processRequest(request.request_id, 'decline')" class="decline-btn">
                        Decline
                    </button>
                </div>
            </div>
        </div>
    </div> -->
    </div>
</template>

<style scoped>
.follow-requests-container {
    max-width: 600px;
    margin: 0 auto;
    padding: 20px;
    padding-top: 100px;
}

.request-item {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 15px;
    border-bottom: 1px solid #eee;
}

.user-info {
    display: flex;
    align-items: center;
    gap: 15px;
}

.avatar {
    width: 50px;
    height: 50px;
    border-radius: 50%;
    object-fit: cover;
}

.actions {
    display: flex;
    gap: 10px;
}

.accept-btn {
    background-color: #4CAF50;
    color: white;
    border: none;
    padding: 8px 15px;
    border-radius: 4px;
    cursor: pointer;
}

.decline-btn {
    background-color: #f44336;
    color: white;
    border: none;
    padding: 8px 15px;
    border-radius: 4px;
    cursor: pointer;
}

.loading, .no-requests {
    text-align: center;
    padding: 20px;
    color: #666;
}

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
.btn-deny{
    cursor: pointer;
    color: rgb(220, 53, 69);
    text-transform: uppercase;
    font-family: sora;
    font-weight: 700;
    opacity: 0.5;
    background: transparent;
    border-width: initial;
    border-style: none;
    border-color: initial;
    border-image: initial;
    transition: 0.4s;
}
</style>