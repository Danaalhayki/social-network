<script setup>
    import { ref, onMounted } from 'vue';
    import axios from 'axios';

    const groups = ref([]);
    const defaultImage = '/default_group.png';

    const fetchGroups = async () => {
    try {
        const token = localStorage.getItem('session_token');
        const res = await axios.get('http://localhost:8080/api/groups/all', {
        headers: {
            Authorization: `Bearer ${token}`,
        },
        });
        groups.value = res.data;
    } catch (err) {
        console.error('Error fetching groups:', err);
    }
    };

    const requestToJoin = async (groupId) => {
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
        alert('Request sent!');
        fetchGroups(); // Refresh list to reflect updated membership
    } catch (err) {
        alert('Could not send request.');
        console.error(err);
    }
    };

    onMounted(() => {
    fetchGroups();
    });
</script>
<template>
      <div class="groups-container">
        <div class="header">
          <h2>Explore Groups</h2>
          <div class="links">
            <router-link 
              to="/groups/create" 
              class="create-button" 
              @mouseover="hovered = true" 
              @mouseleave="hovered = false"
            >
              <span class="text-transition">{{ hovered ? '+ Create Group' : '+' }}</span>
            </router-link>
            <router-link to="/groups/my" class="create-button">My Groups</router-link>
          </div>
        </div>
    
        <div class="groups-grid">
          <router-link
            v-for="group in groups"
            :key="group.id"
            :to="`/groups/${group.id}`"
            class="group-card-link"
          >
            <div class="group-card">
              <img :src="group.image || defaultImage" alt="Group Image" class="group-image" />
              <div class="group-info">
                <h3>{{ group.name }}</h3>
                <p>{{ group.description }}</p>
    
                <button
                  v-if="group.membership === 'creator'"
                  disabled
                  class="creator-button"
                  @click.stop
                >
                  You Created This
                </button>
                <button
                  v-else-if="group.membership === 'accepted'"
                  disabled
                  class="joined-button"
                  @click.stop
                >
                  Joined
                </button>
                <button
                  v-else-if="group.membership === 'invited'"
                  disabled
                  class="invited-button"
                  @click.stop
                >
                  Request Pending
                </button>
                <button
                  v-else
                  @click.stop.prevent="requestToJoin(group.id)"
                  class="join-button"
                >
                  Request to Join
                </button>
              </div>
            </div>
          </router-link>
        </div>
      </div>
</template>
    
<style scoped>
    .groups-container {
      max-width: 70vw;
      margin: 2rem auto;
      padding: 1rem;
    }
    .header {
      display: flex;
      justify-content: space-between;
      align-items: center;
      margin-bottom: 2rem;
    }
    .create-button {
      background-color: #28a745;
      color: white;
      padding: 0.5rem 1rem;
      border-radius: 6px;
      text-decoration: none;
      font-weight: bold;
    }
    .groups-grid {
      display: grid;
      grid-template-columns: repeat(auto-fill, minmax(250px, 1fr));
      gap: 1.5rem;
    }
    .group-card-link {
      text-decoration: none;
      color: inherit;
    }
    .group-card {
      background: #f9f9f9;
      border-radius: 12px;
      overflow: hidden;
      box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
      display: flex;
      flex-direction: column;
    }
    .group-image {
      width: 100%;
      height: 200px;
      object-fit: cover;
    }
    h3{
    font-weight: bold;
    font-size: 1rem;
    margin-bottom: 10px;
  }
  .group-info p{
    font-size: .75rem;
    opacity: .45;
    line-height: 1rem;
    height: 60px;
    overflow: hidden;
  }
  /* .group-card-link{
    font-size: 0.75rem;
    opacity: 0.45;
    line-height: 1rem;
  } */
    .group-info {
      padding: 1rem;
      flex: 1;
    }
    .join-button,
    .creator-button,
    .joined-button,
    .invited-button {
      margin-top: 1rem;
      border: none;
      padding: 0.5rem 1rem;
      border-radius: 6px;
      font-weight: bold;
      cursor: pointer;
    }
    .join-button {
      background-color: transparent;
      color: #1F96FF;
      text-transform: uppercase;
      padding: 0;
      transition: all 0.4s ease;
    }
    .join-button:hover {
      color: #0056b3;
    }
    .creator-button {
      background-color: transparent;
      color: #ff1f93;
      text-transform: uppercase;
      padding: 0;
      transition: all 0.4s ease;
    }
    /* .creator-button:hover {
      color: #c8106f;
    } */
    /* .creator-button {
      background-color: #6c757d;
      color: white;
    } */
    .joined-button {
      background: transparent;
      color: #ff1f93;
      padding: 0;
      text-transform: uppercase;
      font-weight: bold;
      /* background-color: #17a2b8; */
    }
    .invited-button {
      background-color: transparent;
      color: orangered;
      text-transform: uppercase;
      padding: 0;
      transition: all 0.4s ease;
    }
    .links{
      display: flex;
      gap: 5px;
    }
    .create-button {
      display: inline-block;
      padding: 10px 15px;
      background-color: black;
      color: white; /* Text color */
      text-decoration: none; /* Remove underline */
      border-radius: 5px; /* Rounded corners */
      transition: all 0.7s ease; /* Smooth background transition */
    }

    .create-button:hover {
      background-color: black; /* Darker background on hover */
    }
    .text-transition {
      display: inline-block; /* Allows for smooth transitions */
      transition: opacity 0.7s ease, transform 0.7s ease; /* Smooth transition for opacity and transform */
    }
</style>
    