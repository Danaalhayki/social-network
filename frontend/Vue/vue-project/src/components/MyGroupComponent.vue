<template>
    <div class="my-groups-container">
      <h2>My Groups</h2>
  
      <div v-if="loading">Loading groups...</div>
      <div v-else-if="groups.length === 0">You haven't joined any groups yet.</div>
  
      <div class="group-list" v-else>
        <div class="group-card" v-for="group in groups" :key="group.id" @click="navigateToGroup(group.id)" style="cursor: pointer;">
          <img :src="group.image || defaultImage" alt="Group Image" class="group-image" />
          <div class="group-info">
            <h3>{{ group.name }}</h3>
            <p>{{ group.description }}</p>
            <p class="status">Status: {{ group.membership }}</p>
  
            <div class="actions" v-if="group.membership === 'invited'">
              <button @click.stop="accept(group.id)">Accept</button>
              <button @click.stop="reject(group.id)">Decline</button>
            </div>
          </div>
        </div>
      </div>
    </div>
  </template>
  
  <script setup>
  import { ref, onMounted } from 'vue';
  import axios from 'axios';
  import { useRouter } from 'vue-router';
  
  const router = useRouter();
  const groups = ref([]);
  const loading = ref(true);
  const defaultImage = '/default_group.png';
  
  const fetchMyGroups = async () => {
    try {
      const token = localStorage.getItem('session_token');
      const res = await axios.get('http://localhost:8080/api/groups/user', {
        headers: { Authorization: `Bearer ${token}` },
      });
      groups.value = res.data;
    } catch (err) {
      console.error('Failed to fetch user groups:', err);
    } finally {
      loading.value = false;
    }
  };
  
  const accept = async (groupId) => {
    const token = localStorage.getItem('session_token');
    await axios.post(
      'http://localhost:8080/api/groups/accept',
      { group_id: groupId, user_id: null },
      { headers: { Authorization: `Bearer ${token}` } }
    );
    fetchMyGroups();
  };
  
  const reject = async (groupId) => {
    const token = localStorage.getItem('session_token');
    await axios.post(
      'http://localhost:8080/api/groups/reject',
      { group_id: groupId, user_id: null },
      { headers: { Authorization: `Bearer ${token}` } }
    );
    fetchMyGroups();
  };
  
  const navigateToGroup = (groupId) => {
    router.push(`/groups/${groupId}`);
  };
  
  onMounted(() => {
    fetchMyGroups();
  });
  </script>
  
  <style scoped>
  .my-groups-container {
    max-width: 1000px;
    margin: 2rem auto;
    padding: 1rem;
    padding-top: 70px;
  }
  .my-groups-container h2{
    margin-bottom: 30px;
  }
  .group-list {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(250px, 1fr));
    gap: 1.5rem;
  }
  .group-card {
    background: #f9f9f9;
    border-radius: 12px;
    overflow: hidden;
    box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
    display: flex;
    flex-direction: column;
    transition: transform 0.2s ease, box-shadow 0.2s ease;
  }
  .group-card:hover {
    transform: translateY(-2px);
    box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
  }
  .group-image {
    width: 100%;
    height: 200px;
    object-fit: cover;
  }
  .group-info {
    padding: 1rem;
  }
  .group-info h3{
    font-weight: 700;
    font-size: 1rem;
    margin-bottom: 10px;
  }
  .group-info p{
    font-size: 0.75rem;
    opacity: 0.45;
    line-height: 1rem;
    height: 60px;
    overflow: hidden;
  }
  .status {
    margin-top: .5rem;
    /* color: rgb(255, 31, 147); */
    text-transform: uppercase;
    background: transparent;
    padding: 0px;
    font-weight: 500;
    font-size: 0.8rem;
    height: 20px !important;
  }
  .actions button {
    margin-right: 0.5rem;
    padding: 0.5rem 1rem;
    border: none;
    border-radius: 4px;
    background-color: #007bff;
    color: white;
    cursor: pointer;
  }
  .actions button:last-child {
    background-color: red;
  }
  </style>
  