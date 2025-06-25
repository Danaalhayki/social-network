<script setup>
import { ref, onMounted, computed } from 'vue';
import axios from 'axios';
// import ProfileWidget from './ProfileWidget.vue';
// import CreatePost from './CreatePost.vue';
// import PostComponent from './PostComponent.vue';
// import SuggestedGroups from './SuggestedGroups.vue';
import GroupDetailsSideMenu from './GroupDetailsSideMenu.vue';
import GroupDetailsBanner from './GroupDeatilsBanner.vue';
import { useRoute } from 'vue-router';
import MembersList from './MembersList.vue';
import CreateGroupPost from './CreateGroupPost.vue';
import CreateGroupEvent from './CreateGroupEvent.vue';
import GroupMobileMenu from './GroupMobileMenu.vue';
import GroupInviteUsers from './GroupInviteUsers.vue';

// const groupId = parseInt(route.params.id);
// const group = ref(null);
// const posts = ref([]);
const showComponent = ref('post');
const isLoading = ref(false);
const error = ref(null);


// from groupderailscomponent.vue copy
  const route = useRoute();
  const groupId = parseInt(route.params.id);
  
  const group = ref(null);
  const members = ref([]);
  const accessDenied = ref(false);
  // const defaultImage = '/default_group.png';
  
  // const newPost = ref('');
  const posts = ref([]);
  // const newComment = ref({});
  // const eventTitle = ref('');
  // const eventDescription = ref('');
  // const eventDateTime = ref('');
  const events = ref([]);
  const userProfile = ref(null);
  const isAdmin = computed(() => {
    return userProfile.value && group.value && group.value.creator_id
      ? userProfile.value.id === group.value.creator_id
      : false;
  });
  
  // Add computed for accepted group member or creator
  const isGroupMember = computed(() => {
    if (!userProfile.value || !members.value) return false;
    // Check if user is creator
    if (group.value && userProfile.value.id === group.value.creator_id) return true;
    // Check if user is an accepted member
    return members.value.some(m => m.id === userProfile.value.id && m.status === 'accepted');
  });
  
  const fetchUserProfile = async () => {
    try {
      const token = localStorage.getItem('session_token');
      const res = await axios.get('http://localhost:8080/api/profile/me', {
        headers: { Authorization: `Bearer ${token}` }
      });
      userProfile.value = res.data;
    } catch (err) {
      userProfile.value = null;
    }
  };
  
  const fetchGroupDetails = async () => {
    try {
      const token = localStorage.getItem('session_token');
      const res = await axios.get(`http://localhost:8080/api/groups/${groupId}`, {
        headers: { Authorization: `Bearer ${token}` }
      });
  
      group.value = res.data.group;
      members.value = res.data.members;
      fetchPosts();
      fetchEvents();
    } catch (err) {
      if (err.response?.status === 403) {
        accessDenied.value = true;
      } else {
        console.error('Failed to fetch group details:', err);
      }
    }
  };
  
  // const fetchPosts = async () => {
  //   try {
  //     const token = localStorage.getItem('session_token');
  //     const res = await axios.get(`http://localhost:8080/api/groups/posts/get?group_id=${groupId}`, {
  //       headers: { Authorization: `Bearer ${token}` }
  //     });
  //     posts.value = res.data.posts;
  //     posts.value.forEach(post => newComment.value[post.id] = '');
  //   } catch (err) {
  //     console.error('Failed to fetch posts:', err);
  //   }
  // };
  
  // const createPost = async () => {
  //   if (!newPost.value.trim()) return;
  //   try {
  //     const token = localStorage.getItem('session_token');
  //     await axios.post('http://localhost:8080/api/groups/posts/create', {
  //       group_id: groupId,
  //       content: newPost.value
  //     }, {
  //       headers: { Authorization: `Bearer ${token}` }
  //     });
  //     newPost.value = '';
  //     fetchPosts();
  //   } catch (err) {
  //     console.error('Failed to create post:', err);
  //   }
  // };
  
  // const addComment = async (postId) => {
  //   if (!newComment.value[postId].trim()) return;
  //   try {
  //     const token = localStorage.getItem('session_token');
  //     await axios.post('http://localhost:8080/api/groups/comments', {
  //       post_id: postId,
  //       content: newComment.value[postId]
  //     }, {
  //       headers: { Authorization: `Bearer ${token}` }
  //     });
  //     newComment.value[postId] = '';
  //     fetchPosts();
  //   } catch (err) {
  //     console.error('Failed to add comment:', err);
  //   }
  // };
  
  const fetchEvents = async () => {
    try {
      const token = localStorage.getItem('session_token');
      const res = await axios.get(`http://localhost:8080/api/groups/events/get?group_id=${groupId}`, {
        headers: { Authorization: `Bearer ${token}` }
      });
      events.value = res.data.events;
    } catch (err) {
      console.error('Failed to fetch events:', err);
    }
  };
  
  // const createEvent = async () => {
  //   if (!eventTitle.value.trim() || !eventDescription.value.trim() || !eventDateTime.value.trim()) return;
  //   try {
  //     const token = localStorage.getItem('session_token');
  //     await axios.post('http://localhost:8080/api/groups/events/create', {
  //       group_id: groupId,
  //       title: eventTitle.value,
  //       description: eventDescription.value,
  //       datetime: eventDateTime.value
  //     }, {
  //       headers: { Authorization: `Bearer ${token}` }
  //     });
  //     eventTitle.value = '';
  //     eventDescription.value = '';
  //     eventDateTime.value = '';
  //     fetchEvents();
  //   } catch (err) {
  //     console.error('Failed to create event:', err);
  //   }
  // };
  
  // const rsvp = async (eventId, choice) => {
  //   try {
  //     const token = localStorage.getItem('session_token');
  //     await axios.post('http://localhost:8080/api/groups/rsvp', {
  //       event_id: eventId,
  //       choice
  //     }, {
  //       headers: { Authorization: `Bearer ${token}` }
  //     });
  //     fetchEvents();
  //   } catch (err) {
  //     console.error('Failed to RSVP:', err);
  //   }
  // };
  
  onMounted(async () => {
    await fetchUserProfile();
    await fetchGroupDetails();
    fetchPosts();
  });

  // end copied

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

// const handlePostCreated = () => {
//   fetchPosts();
// };

// onMounted(() => {
//   fetchPosts();
// });

const requestToJoin = async () => {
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
    <!-- Access Denied -->
     <div v-if="accessDenied" class="group-details-container">
        <div class="access-denied">
          <h2>Access Denied</h2>
          <p>You are not a member of this group or the creator.</p>
          <button class="request-button" @click="requestToJoin">
            Request to Join
          </button>
        </div>
    </div>
  <div v-else-if="group" class="page-content">
    <div class="flex dashboard-grid">
      <div class="left">
        <!-- <GroupDetailsSideMenu /> -->
        <GroupDetailsSideMenu 
          @show-post-form="showComponent = 'post'"
          @show-event-form="showComponent = 'event'"
          @show-inviteusers-form="showComponent = 'invite'"
          :isGroupMember="isGroupMember"
        />
      </div>
      <div class="center">
        <GroupDetailsBanner />
        <!-- <GroupInviteUsers /> -->
        <GroupMobileMenu 
          @show-post-form="showComponent = 'post'"
          @show-event-form="showComponent = 'event'"
          @show-inviteusers-form="showComponent = 'invite'"
          :isGroupMember="isGroupMember"
        />
        <CreateGroupPost v-if="showComponent === 'post'" />
        <CreateGroupEvent v-else-if="showComponent === 'event'" />
        <GroupInviteUsers v-else-if="showComponent === 'invite'" :isGroupMember="isGroupMember" />
      </div>
      <div class="right">
        <MembersList />
      </div>
    </div>

  </div>
  <div v-else>
    <p>error</p>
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
  margin-top: 20px;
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

.group-details-container { 
  width: 100vw !important; 
  margin: 2rem auto !important; 
  padding: 2rem !important; 
  padding-top: 60px !important;
  position: absolute !important;
}
  .group-header { display: flex; gap: 1.5rem; align-items: center; margin-bottom: 2rem; }
  .group-image { width: 120px; height: 120px; object-fit: cover; border-radius: 10px; border: 1px solid #ccc; }
  .group-members h3 { margin-bottom: 1rem; }
  ul { list-style: none; padding: 0; }
  li { padding: 0.5rem 0; border-bottom: 1px solid #ddd; }
  .access-denied { 
    text-align: center; 
    padding: 2rem; 
    color: red; 
    background: #ffe6e6; 
    border-radius: 10px; 
    border: 1px solid #f5c2c2; 
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 1rem;
  }
  .loading { text-align: center; font-size: 18px; color: #555; }
  .group-actions { margin-top: 2rem; }
  .input { width: 100%; margin: 10px 0; padding: 10px; border: 1px solid #ccc; border-radius: 8px; }
  .btn { padding: 10px 20px; background-color: #4CAF50; color: white; border: none; border-radius: 8px; cursor: pointer; }
  .btn-small { padding: 5px 10px; margin: 5px; background-color: #008CBA; color: white; border: none; border-radius: 8px; cursor: pointer; }
  .post-item, .event-item { background: #f9f9f9; padding: 1rem; margin-top: 1rem; border-radius: 10px; }
  .comments { margin-top: 1rem; }

.request-button {
  background: transparent;
  border: 2px solid #2793ff;
  color: #2793ff;
  font-size: 14px;
  font-weight: bold;
  text-transform: uppercase;
  cursor: pointer;
  padding: 10px 20px;
  border-radius: 5px;
  transition: all 0.3s ease;
  margin-top: 10px;
}

.request-button:hover {
  background: #2793ff;
  color: white;
}

</style>