<script setup>
import { ref, onMounted } from 'vue'
import axios from 'axios'

const events = ref([])
const loading = ref(false)
const error = ref(null)

// const formatDate = (dateString) => {
//   const date = new Date(dateString)
//   return date.toLocaleString('en-US', {
//     month: 'short',
//     day: 'numeric',
//     year: 'numeric',
//     hour: 'numeric',
//     minute: 'numeric',
//     hour12: true
//   })
// }

const fetchEvents = async () => {
    console.log('[DEBUG] Fetching group events...')
    loading.value = true
    error.value = null
    const token = localStorage.getItem('session_token')
    
    try {
        const response = await axios.get('http://localhost:8080/api/groupeventsnotifications', {
            headers: { Authorization: `Bearer ${token}` }
        })
        
        console.log('[DEBUG] Group events:', response.data)
        events.value = response.data.map(event => ({
            ...event,
            user_avatar: event.user_avatar || '/default-avatar.png',
            // formattedDate: formatDate(event.event_datetime)
        }))
    } catch (err) {
        console.error('[ERROR] Failed to fetch group events:', err)
        error.value = 'Failed to load group events'
    } finally {
        loading.value = false
    }
}

onMounted(fetchEvents)
</script>

<template>
  <div class="notification-container">
    <div v-if="loading" class="loading">
      Loading events...
    </div>
    <div v-else-if="error" class="error">
      {{ error }}
    </div>
    <div v-else-if="events.length === 0" class="no-events">
      No upcoming events in your groups
    </div>
    <div v-else v-for="event in events" :key="event.id" class="event-card">
      <div class="event-content">
        <div class="event-header notif-card">
          <div class="user-info">
            <img 
              :src="event.user_avatar" 
              class="user-avatar"
              alt="User avatar"
              @error="event.user_avatar = '/default-avatar.png'"
            >
            <div class="event-details">
              <span class="user-name">{{ event.user_nickname }}</span>
              <span class="event-text"> created an event in </span>
              <a :href="`http://localhost:8080/groups/${event.group_id}`" class="group-name">{{ event.group_name }}</a>
            </div>
          </div>
        </div>
        <div class="event-body">
          <!-- <h3 class="event-title">{{ event.title }}</h3> -->
          <!-- <p class="event-description">{{ event.description }}</p> -->
          <!-- <div class="event-time">
            <i class="icon-calendar"></i>
            <span>{{ event.formattedDate }}</span>
          </div> -->
        </div>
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

.notif-card {
    background-color: #f9f9f9;
    border: 1px solid #ddd;
    border-left: 4px solid #007bff;
    border-radius: 8px;
    padding: 15px;
    margin: 15px 0;
    box-shadow: 0 1px 4px #0000000d;
    display: flex;
    justify-content: space-between;
}

a{
  color: black;
}

</style>
