<script setup>
import { ref, onMounted } from 'vue';
import axios from 'axios';
import { useRouter } from 'vue-router';

const groups = ref([]);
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

    const response = await axios.get('http://localhost:8080/api/newest-groups', {
      headers: {
        'Authorization': `Bearer ${token}`
      }
    });

    groups.value = response.data;
    loading.value = false;
  } catch (err) {
    console.error('Error loading newest groups:', err);
    error.value = err.message;
    loading.value = false;
  }
});

const goToGroupPage = (groupId) => {
  router.push(`/groups/${groupId}`);
};

const requestToJoin = async (event, groupId) => {
  event.stopPropagation(); // Prevent navigation when clicking the button
  try {
    const token = localStorage.getItem('session_token');
    await axios.post(
      'http://localhost:8080/api/groups/request',
      { group_id: groupId },
      {
        headers: {
          Authorization: `Bearer ${token}`,
        },
      }
    );
    alert('Request sent successfully!');
  } catch (err) {
    console.error('Failed to send request:', err);
    alert('Failed to send request. Please try again.');
  }
};

</script>

<template>
  <div class="SuggestedUsers widget-box">
    <div class="flex">
      <h5>Trending Groups</h5>
      <a href="/groups">See All</a>
    </div>
    <div v-if="loading">Loading groups...</div>
    <div v-else-if="error">Error: {{ error }}</div>
    <ul v-else>
      <li v-for="group in groups" :key="group.id">
        <div class="user-card" @click="goToGroupPage(group.id)" style="cursor: pointer;">
          <div class="flex">
            <img :src="group.image || '/default-Grp_image.jpg'" alt="Avatar" class="avatar" />
            <div class="user-info">
              <h6><strong>{{ group.name }}</strong></h6>
              <!-- <p>{{ group.description }}</p> -->
            </div>
          </div>
        </div>
      </li>
    </ul>
  </div>
</template>

<style scoped>

.widget-box{
  background-color: white;
  border-radius: 20px;
  padding: 20px;
  min-width: 270px;
  margin-top: 20px;
  display: flex;
  flex-direction: column;
}

.widget-box .flex{
  display: flex;
  justify-content: space-between;
}

.widget-box h5{
  font-size: 15px;
  font-weight: bold;
  text-transform: capitalize;
  margin-bottom: 10px;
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

a{
  text-transform: uppercase;
  text-decoration: none;
  font-weight: bold;
  color: #2793ff;
  font-size: 0.8rem;
  letter-spacing: 2px;
  opacity: 0.6;
  transition: all 0.3s ease;
}

a:hover{
  opacity: 1;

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

.request-button {
  display: none;
}

.user-card {
  display: flex;
  align-items: center;
  justify-content: space-between;
  width: 100%;
  padding: 5px;
}

</style>
