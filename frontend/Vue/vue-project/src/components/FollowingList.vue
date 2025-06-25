<script setup>
import { ref, onMounted } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import axios from 'axios';

const route = useRoute();
const router = useRouter();
const following = ref([]);
const loading = ref(true);
const error = ref(null);
const profileNickname = ref('');

const fetchFollowing = async () => {
  try {
    loading.value = true;
    const token = localStorage.getItem('session_token');
    
    const response = await axios.get(
      `http://localhost:8080/api/following-list?nickname=${route.params.nickname}`,
      {
        headers: token ? { 'Authorization': `Bearer ${token}` } : {}
      }
    );
    
    following.value = response.data.following;
    profileNickname.value = response.data.profile_nickname || route.params.nickname;
  } catch (err) {
    error.value = err.response?.data?.error || 'Failed to load following list';
    console.error('Error fetching following:', err);
  } finally {
    loading.value = false;
  }
};

onMounted(() => {
  fetchFollowing();
});
</script>

<template>
  <div class="following-page">
    <h2>Users followed by @{{ profileNickname }}</h2>
    
    <div v-if="loading" class="loading">
      Loading following list...
    </div>
    
    <div v-else-if="error" class="error">
      {{ error }}
    </div>
    
    <div v-else-if="following.length === 0" class="no-following">
      Not following anyone yet
    </div>
    
    <div v-else class="following-list">
      <div v-for="user in following" :key="user.id" class="following-item">
        <div class="following-info">
          <img :src="user.avatar" class="avatar" />
          <div>
            <h3>@{{ user.nickname }}</h3>
            <p>{{ user.first_name }} {{ user.last_name }}</p>
          </div>
        </div>
        <button class="view-profile-btn" @click="router.push(`/profile/${user.nickname}`)">
          View Profile
        </button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.following-page {
  max-width: 600px;
  margin: 0 auto;
  padding: 20px;
}

.loading, .error, .no-following {
  text-align: center;
  padding: 20px;
  color: #666;
}

.following-list {
  margin-top: 20px;
}

.following-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 15px;
  border-bottom: 1px solid #eee;
}

.following-info {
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

.view-profile-btn {
  background-color: #4CAF50;
  color: white;
  border: none;
  padding: 8px 15px;
  border-radius: 4px;
  cursor: pointer;
}

.view-profile-btn:hover {
  background-color: #45a049;
}
</style>