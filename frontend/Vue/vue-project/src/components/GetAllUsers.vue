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

    const response = await axios.get('http://localhost:8080/api/users', {
      headers: {
        'Authorization': `Bearer ${token}`
      }
    });

    users.value = response.data;
    loading.value = false;
  } catch (err) {
    console.error('Error loading users:', err);
    error.value = err.message;
    loading.value = false;
  }
});

const goToProfile = (nickname) => {
  router.push({ path: `/profile/${nickname}` });
};

</script>

<template>
    <h1>Users</h1>
    <div v-if="loading">Loading users...</div>
    <div v-else-if="error">Error: {{ error }}</div>
    <ul v-else>
      <li v-for="user in users" :key="user.id" @click="goToProfile(user.nickname)">
        {{ user.nickname }}
      </li>
    </ul>

</template>

<style scoped>
ul {
  list-style-type: none;
  padding: 0;
}

li {
  cursor: pointer;
  padding: 10px;
  border-bottom: 1px solid #ddd;
}

li:hover {
  background-color: #f0f0f0;
}
</style>
