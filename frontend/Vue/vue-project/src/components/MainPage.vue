<script setup>
import { ref, onMounted } from 'vue';
import axios from 'axios';
import ProfileWidget from './ProfileWidget.vue';
import SuggestedUsers from './SuggestedUsers.vue';
import CreatePost from './CreatePost.vue';
import PostComponent from './PostComponent.vue';
import SuggestedGroups from './SuggestedGroups.vue';

const posts = ref([]);
const isLoading = ref(false);
const error = ref(null);

const fetchPosts = async () => {
  isLoading.value = true;
  error.value = null;
  
  try {
    const token = localStorage.getItem('session_token');
    console.log('Fetching posts with token:', token);
    
    if (!token) {
      throw new Error('No session token found');
    }

    const response = await axios.get('http://localhost:8080/api/posts', {
      headers: { 
        Authorization: `Bearer ${token}`,
        'Content-Type': 'application/json'
      }
    });
    
    console.log('Posts response:', response.data);
    posts.value = response.data;
  } catch (err) {
    console.error('Error fetching posts:', {
      message: err.message,
      response: err.response?.data,
      status: err.response?.status
    });
    error.value = err.response?.data?.message || 
                 err.message || 
                 'Failed to load posts. Please try again later.';
  } finally {
    isLoading.value = false;
  }
};

// const fetchPosts = async () => {
//   isLoading.value = true;
//   error.value = null;
  
//   try {
//     const token = localStorage.getItem('session_token');
//     const response = await axios.get('http://localhost:8080/api/posts', {
//       headers: { Authorization: `Bearer ${token}` }
//     });
    
//     console.log('Fetched posts:', response.data); // Debug log
//     posts.value = response.data;
//   } catch (err) {
//     console.error('Error fetching posts:', err);
//     error.value = err.response?.data?.message || 
//                  err.message || 
//                  'Failed to load posts. Please try again later.';
//   } finally {
//     isLoading.value = false;
//   }
// };

const handlePostCreated = () => {
  fetchPosts(); // Refresh posts after a new one is created
};

onMounted(() => {
  fetchPosts();
});

</script>

<template>
  <div class="page-content">
    <div class="flex dashboard-grid">
      <div class="left left-side">
        <ProfileWidget />
        <SuggestedGroups />
      </div>
      <div class="center">
        <div class="post-widget-box">
          <!-- <CreatePost /> -->
          <CreatePost @post-created="handlePostCreated" />
        </div>
        <br>
        <div class="breaker">
          <div class="line"></div>
        </div>
        <br>
        <!-- Loading state -->
        <div v-if="isLoading && posts.length === 0" class="loading-state">
          Loading posts...
        </div>
        
        <!-- Error state -->
        <div v-if="error" class="error-state">
          {{ error }}
        </div>
        <div class="feed">
          <!-- <pre v-if="posts.length > 0">{{ posts }}</pre> -->
          <template v-if="posts.length > 0">
            <PostComponent 
              v-for="post in posts" 
              :key="post.id"
              :post="post"
            />
          </template>
          
          <!-- Empty state -->
          <!-- <div v-if="!isLoading && posts.length === 0" class="empty-state">
            No posts to show. Create your first post!
          </div> -->
        </div>
      </div>
      <div class="right">
        <SuggestedUsers />
      </div>
    </div>

  </div>
</template>

<style scoped>
.page-content{
    padding-left: 0;
    display: flex;
    align-items: center;
    justify-content: space-between;
    width: 100vw;
}

.left, .right{
  /* width: 20vw; */
  display: flex;
  flex-direction: column;
  align-items: center;
}

.center{
  width: 50vw;
  display: flex;
  flex-direction: column;
  align-items: center;
}
.post-widget-box{
  background-color: white;
  border-radius: 20px;
  padding: 15px 15px 0px 15px;
  padding-bottom: 0px;
  min-width: 300px;
  width: 50vw;
  margin-top: 20px;
  display: flex;
  flex-direction: column;
}

.dashboard-grid{
  /* gap: 2vw; */
  width: 100vw;
  justify-content: space-evenly;
}

@media screen and (max-width: 1400px) {
  .page-content{
    justify-content: center;
    width: 100vw;
    padding-left: 0;
    margin: 0 auto;
  }
  .dashboard-grid{
    /* width: 80vw;
    justify-content: space-around; */
    width: 90vw;
    justify-content: center;
  }
    .right{
        display: none;
    }
    .center{
      width: 60vw;
      display: flex;
      flex-direction: column;
      align-items: center;
    }
    .post-widget-box {
      background-color: #fff;
      border-radius: 20px;
      padding: 30px;
      min-width: 300px;
      width: 55vw;
      margin-top: 20px;
      display: flex;
      flex-direction: column;
  }
  .dashboard-grid{
    gap: 0vw;
  }
}

@media screen and (max-width: 1000px) {
  .page-content{
    justify-content: space-around;
    width: 100vw;
    padding-left: 0;
    margin: 0 auto;
  }
  .center{
    width: 85vw;
  }
  .post-widget-box{
    width: 100%;
  }
  .breaker .line{
    height: 1.5px;
    width: 50vw;
    background-color: #e0e0e0;
  }
  /* .dashboard-grid{
    width: 100vw;
    justify-content: space-around;
  } */
  /* .post-widget-box {
      background-color: #fff;
      border-radius: 20px;
      padding: 30px;
      min-width: 300px;
      width: 80vw;
      margin-top: 20px;
      display: flex;
      flex-direction: column;
  } */
}

.left{
  width: 270px;
}

.left .profile-container{
  position: fixed;
}

.left .SuggestedUsers{
  position: fixed;
    margin-top: 370px;
}

</style>
