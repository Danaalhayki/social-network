<script setup>
import { ref, onMounted } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import axios from 'axios';

const route = useRoute();
const router = useRouter();
const followers = ref([]);
const loading = ref(true);
const error = ref(null);
const profileNickname = ref('');

const fetchFollowers = async () => {
  try {
    loading.value = true;
    const token = localStorage.getItem('session_token');
    
    // Get followers for the profile specified in the route
    const response = await axios.get(
      `http://localhost:8080/api/followers-list?nickname=${route.params.nickname}`,
      {
        headers: token ? { 'Authorization': `Bearer ${token}` } : {}
      }
    );
    
    followers.value = response.data.followers;
    profileNickname.value = response.data.profile_nickname || route.params.nickname;
  } catch (err) {
    error.value = err.response?.data?.error || 'Failed to load followers';
    console.error('Error fetching followers:', err);
  } finally {
    loading.value = false;
  }
};

onMounted(() => {
  fetchFollowers();
});
</script>

<template>
  <div class="followers-page">
    <h2>Followers of @{{ profileNickname }}</h2>
    
    <div v-if="loading" class="loading">
      Loading followers...
    </div>
    
    <div v-else-if="error" class="error">
      {{ error }}
    </div>
    
    <div v-else-if="followers.length === 0" class="no-followers">
      No followers yet
    </div>
    
    <div v-else class="followers-list">
      <div v-for="follower in followers" :key="follower.id" class="follower-item">
        <div class="follower-info">
          <img :src="follower.avatar" class="avatar" />
          <div>
            <h3>@{{ follower.nickname }}</h3>
            <p>{{ follower.first_name }} {{ follower.last_name }}</p>
          </div>
        </div>
        <button class="view-profile-btn" @click="router.push(`/profile/${follower.nickname}`)">
          View Profile
        </button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.followers-page {
  max-width: 600px;
  margin: 0 auto;
  padding: 20px;
  padding-top: 100px;
}

.loading, .error, .no-followers {
  text-align: center;
  padding: 20px;
  color: #666;
}

.followers-list {
  margin-top: 20px;
}

.follower-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 15px;
  border-bottom: 1px solid #eee;
}

.follower-info {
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