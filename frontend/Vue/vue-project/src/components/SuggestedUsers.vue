<script setup>
import { ref, onMounted } from 'vue';
import axios from 'axios';
import { useRouter } from 'vue-router';

const users = ref([]);
const loading = ref(true);
const error = ref(null);
const router = useRouter();

onMounted(async () => {
  try {
    const token = localStorage.getItem('session_token');
    if (!token) {
      await router.push('/login');
      return;
    }

    const response = await axios.get('http://localhost:8080/api/newest-users', {
      headers: {
        'Authorization': `Bearer ${token}`
      }
    });

    users.value = response.data;
    loading.value = false;
  } catch (err) {
    console.error('Error loading newest users:', err);
    error.value = err.message;
    loading.value = false;
  }
});

const goToProfile = (nickname) => {
  router.push({ path: `/profile/${nickname}` });
};
</script>

<template>
  <div class="SuggestedUsers widget-box">
    <h5>Suggested for you</h5>
    <div v-if="loading">Loading users...</div>
    <div v-else-if="error">Error: {{ error }}</div>
    <ul v-else>
      <li v-for="user in users" :key="user.id" @click="goToProfile(user.nickname)">
        <div class="user-card">
          <div class="flex">
            <img :src="user.avatar || '/default-avatar.jpg'" alt="Avatar" class="avatar" />
            <div class="user-info">
              <h6><strong>{{ user.nickname }}</strong></h6>
              <p>{{ user.email }}</p>
            </div>
          </div>
          <a href="#" class="follow-button">View</a>
          <!-- <button class="follow-button" disabled>Follow</button> -->
        </div>
      </li>
    </ul>
  </div>
</template>

<style scoped>

.widget-box{
  background-color: white;
  border-radius: 20px;
  padding: 30px 30px;
  min-width: 300px;
  margin-top: 20px;
  display: flex;
  flex-direction: column;
}

.widget-box h5{
  font-size: 15px;
  font-weight: bold;
  text-transform: capitalize;
  margin-bottom: 20px;
}

.user-card{
  display: flex;
  align-items: center;
  width: 200px;
}

.user-card .flex{
  display: flex;
  align-items: center;
}

.user-card .flex .avatar{
  width: 40px;
  height: 40px;
  border-radius: 50%;
  margin-right: 10px;
  object-fit: cover;
}

.user-card .flex .user-info{
  display: flex;
}

.user-card .flex .user-info h6{
  font-weight: bolder !important;
  font-size: 14px;
}

.user-card .flex .user-info p{
  font-size: 12px !important;
  color: #B0B0B0;
}

ul {
  list-style-type: none;
  padding: 0;
}

li {
  cursor: pointer;
  padding: 10px 0;
}

.user-card {
  display: flex;
  align-items: center;
  justify-content: space-between;
  width: 220px;
}

.avatar {
  width: 50px;
  height: 50px;
  border-radius: 50%;
  margin-right: 10px;
}

.user-info {
  display: flex;
  flex-direction: column;
}

.follow-button{
  text-transform: uppercase;
  cursor: pointer;
  text-decoration: none;
  color: #2793ff;
  font-size: 12px;
  font-weight: bold;
  font-family: 'inter';
}

@media screen and (max-width: 1400px) {
    /* .SuggestedUsers{
        display: none;
    } */
}

/* @media screen and (max-width: 968px) {
    .SuggestedUsers{
        display: none;
    }
} */

/* .follow-button {
  margin-top: 10px;
  padding: 5px;
  cursor: not-allowed;
  background-color: #ccc;
  border: none;
  border-radius: 5px;
} */

</style>
