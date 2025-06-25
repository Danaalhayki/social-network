<script setup>
import { ref, onMounted } from 'vue';
import axios from 'axios';
import { useRouter, useRoute } from 'vue-router';

// const users = ref([]);
const loading = ref(true);
const error = ref(null);
const router = useRouter();
const route = useRoute();
const groupId = parseInt(route.params.id);

const group = ref(null);
const members = ref([]);
const accessDenied = ref(false);

// const newPost = ref('');
const posts = ref([]);
const newComment = ref({});
// const eventTitle = ref('');
// const eventDescription = ref('');
// const eventDateTime = ref('');
const events = ref([]);

// import Avatar from 'primevue/avatar';
// import AvatarGroup from 'primevue/avatargroup';  

// import UserPlaceholderImg from '@/assets/default_avatar.jpg';

// const fetchGroupDetails = async () => {
//   try {
//     const token = localStorage.getItem('session_token');
//     const res = await axios.get(`http://localhost:8080/api/groups/${groupId}`, {
//       headers: { Authorization: `Bearer ${token}` }
//     });

//     group.value = res.data.group;
//     members.value = res.data.members;
//     fetchPosts();
//     fetchEvents();
//   } catch (err) {
//     if (err.response?.status === 403) {
//       accessDenied.value = true;
//     } else {
//       console.error('Failed to fetch group details:', err);
//     }
//   }
// };

const fetchPosts = async () => {
  try {
    const token = localStorage.getItem('session_token');
    const res = await axios.get(`http://localhost:8080/api/groups/posts/get?group_id=${groupId}`, {
      headers: { Authorization: `Bearer ${token}` }
    });
    posts.value = res.data.posts;
    posts.value.forEach(post => newComment.value[post.id] = '');
  } catch (err) {
    console.error('Failed to fetch posts:', err);
  }
};

const fetchGroupDetails = async () => {
  try {
    loading.value = true;
    error.value = null;
    
    const token = localStorage.getItem('session_token');
    const res = await axios.get(`http://localhost:8080/api/groups/${groupId}`, {
      headers: { Authorization: `Bearer ${token}` }
    });

    if (res.data && res.data.members) {
      members.value = res.data.members.map(member => ({
        ...member,
        // Ensure avatar has a fallback value
        avatar: member.avatar || '/default-avatar.jpg'
      }));
    }
  } catch (err) {
    console.error('Failed to fetch group members:', err);
    error.value = err.response?.data?.message || err.message || 'Failed to load members';
  } finally {
    loading.value = false;
  }
};

onMounted(() => {
  fetchGroupDetails();
});

const goToProfile = (nickname) => {
  router.push({ path: `/profile/${nickname}` });
};
</script>

<template>
  <div class="SuggestedUsers widget-box">
    <h5>Members</h5>
    <div v-if="loading">Loading members...</div>
    <div v-else-if="error" class="error-message">Error: {{ error }}</div>
    <ul v-else>
      <li v-for="member in members" :key="member.id" @click="goToProfile(member.nickname)">
        <div class="user-card">
          <div class="flex">
            <img :src="member.avatar" alt="Avatar" class="avatar" />
            <div class="user-info">
              <h6><strong>{{ member.nickname }}</strong></h6>
              <p>
                <span :class="{
                  'status-accepted': member.status === 'accepted',
                  'status-invited': member.status === 'invited',
                  'status-declined': member.status === 'declined'
                }">
                  {{ member.status }}
                </span>
              </p>
            </div>
          </div>
          <a href="#" class="follow-button">View</a>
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
