<script setup>
import { ref, onMounted, defineProps } from 'vue';
import axios from 'axios';
import { useRoute, useRouter } from 'vue-router';

const router = useRouter();
const route = useRoute();
const userId = route.query.userId;
const userProfile = ref(null);
const loading = ref(true);
const error = ref(null);
const followStats = ref({
  followers: 0,
  following: 0,
  posts: 0,
});
const emit = defineEmits(['show-post-form', 'show-event-form', 'show-inviteusers-form']);

const props = defineProps({
  isGroupMember: { type: Boolean, default: false }
});

const showPostForm = () => {
  emit('show-post-form');
};

const showEventForm = () => {
  emit('show-event-form');
};

const showInviteUsersForm = () => {
  emit('show-inviteusers-form');
};

const navigateToGroupChat = () => {
  // Get group ID from the current route if available
  const groupId = route.params.id;
  if (groupId) {
    router.push({ name: 'GroupChat', params: { id: groupId } });
  } else {
    // Fallback to showing all groups if no specific group ID
    router.push({ name: 'GroupChat' });
  }
};

const loadProfileData = async () => {
  try {
    loading.value = true;
    error.value = null;
    
    const token = localStorage.getItem('session_token');
    if (!token) {
      await router.push('/login');
      return;
    }

    const config = {
      headers: { 'Authorization': `Bearer ${token}` }
    };

    const [profileRes, countsRes, postCountRes] = await Promise.all([
      axios.get('http://localhost:8080/api/profile/me', config),
      axios.get('http://localhost:8080/api/myfollowcount', config),
      axios.get('http://localhost:8080/api/postcount', config)
    ]);

    userProfile.value = profileRes.data;
    followStats.value = {
      ...countsRes.data,
      posts: postCountRes.data.count
    };
    
  } catch (err) {
    console.error('Profile load error:', err);
    error.value = err.response?.data?.error || 'Failed to load profile';
  } finally {
    loading.value = false;
  }
};

onMounted(async () => {
    await loadProfileData();
    try {
        const token = localStorage.getItem('session_token');
        if (!token) {
            await router.push('/login');
            return;
        }

        const response = await axios.get(`http://localhost:8080/api/profile?userId=${userId}`, {
            headers: {
                'Authorization': `Bearer ${token}`
            }
        });

        userProfile.value = response.data;
        loading.value = false;
    } catch (error) {
        console.error('Error loading user profile:', error);
        error.value = error.message;
        loading.value = false;
        if (error.response?.status === 401) {
            localStorage.removeItem('session_token');
            await router.push('/login');
        }
    }
});
</script>

<template>
        <div class="profile-container">
            <div v-if="loading" class="loading">
                <p>Loading user profile...</p>
            </div>
            <div v-else-if="error" class="error">
                <p>Error: {{ error }}</p>
            </div>
            <div v-else-if="userProfile" class="profile your-side-profile">
                <div class="profile-info-widget">
                    <img :src="userProfile.avatar" alt="User Avatar" class="profile-avatar" />
                    <div class="profile-details">
                        <h5 class="username"><strong>{{ userProfile.nickname }}</strong></h5>
                        <p>{{ userProfile.email }}</p>
                        <Button @click="router.push('/profile')" label="My Profile" severity="contrast" raised />
                    </div>
                    <div class="menu-items items-center">
                        <a href="#"  @click.prevent="showPostForm">
                            <div class="menu-item">
                                <svg viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg"><g id="SVGRepo_bgCarrier" stroke-width="0"></g><g id="SVGRepo_tracerCarrier" stroke-linecap="round" stroke-linejoin="round"></g><g id="SVGRepo_iconCarrier"> <rect width="24" height="24" fill="none"></rect> <path d="M12 6V18" stroke="#000000" stroke-linecap="round" stroke-linejoin="round"></path> <path d="M6 12H18" stroke="#000000" stroke-linecap="round" stroke-linejoin="round"></path> </g></svg>
                                Create Post
                            </div>
                        </a>
                        <a href="#" @click.prevent="showEventForm">
                            <div class="menu-item">
                                <svg viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg"><g id="SVGRepo_bgCarrier" stroke-width="0"></g><g id="SVGRepo_tracerCarrier" stroke-linecap="round" stroke-linejoin="round"></g><g id="SVGRepo_iconCarrier"> <rect width="24" height="24" fill="none"></rect> <path d="M12 6V18" stroke="#000000" stroke-linecap="round" stroke-linejoin="round"></path> <path d="M6 12H18" stroke="#000000" stroke-linecap="round" stroke-linejoin="round"></path> </g></svg>
                                Create Event
                            </div>
                        </a>
                        <a v-if="isGroupMember" href="#" @click.prevent="showInviteUsersForm">
                            <div class="menu-item">
                                <svg viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg"><g id="SVGRepo_bgCarrier" stroke-width="0"></g><g id="SVGRepo_tracerCarrier" stroke-linecap="round" stroke-linejoin="round"></g><g id="SVGRepo_iconCarrier"> <rect width="24" height="24" fill="none"></rect> <path d="M12 6V18" stroke="#000000" stroke-linecap="round" stroke-linejoin="round"></path> <path d="M6 12H18" stroke="#000000" stroke-linecap="round" stroke-linejoin="round"></path> </g></svg>
                                Invite Users
                            </div>
                        </a>
                        <a href="#" @click.prevent="navigateToGroupChat">
                            <div class="menu-item">
                                <svg viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg"><g id="SVGRepo_bgCarrier" stroke-width="0"></g><g id="SVGRepo_tracerCarrier" stroke-linecap="round" stroke-linejoin="round"></g><g id="SVGRepo_iconCarrier"> <rect width="24" height="24" fill="none"></rect> <path d="M12 6V18" stroke="#000000" stroke-linecap="round" stroke-linejoin="round"></path> <path d="M6 12H18" stroke="#000000" stroke-linecap="round" stroke-linejoin="round"></path> </g></svg>
                                Group Chat
                            </div>
                        </a>
                    </div>
                </div>
            </div>
            <div v-else class="no-profile">
                <p>No profile data available</p>
            </div>
        </div>
</template>

<style scoped>
.profile-info-widget{
    background-color: white;
    border-radius: 20px;
    padding: 30px 10px;
    width: 270px;
    margin-top: 20px;
    display: flex;
    flex-direction: column;
    align-items: center;
}
.profile-avatar {
    width: 80px;
    height: 80px;
    border-radius: 50%;
    object-fit: cover;
    margin-bottom: 10px;
}
.profile-details{
    display: flex;
    flex-direction: column;
    align-items: center;
}
.profile-details h5{
    font-weight: bolder !important;
    font-size: 17px;
}
.profile-details p{
    color: #B0B0B0;
    font-size: 14px;
    font-weight: normal;
}

.profile-details .username h5{
    font-weight: bolder !important;
}

.profile-stats{
    margin-top: 20px;
    margin-bottom: 20px;
    gap: 15px;
}

.profile-stats .stat{
    display: flex;
    flex-direction: column;
    align-items: center;
    min-width: 50px;
}

.profile-stats .stat h6{
    font-weight: bolder !important;
    font-size: 16px;
}

.profile-stats .stat p{
    color: #B0B0B0;
    font-size: 14px;
}
.p-button-contrast {
    width: 130%;
    margin-top: 10px;
}

.menu-items{
    flex-direction: column;
    margin-top: 10vh;
}

.menu-items a{
    text-decoration: none;
    color: black;
    padding: 5px 45px;
    /* width: 100px; */
    /* background-color: lightgrey; */
    border-radius: 10px;
    margin-top: 10px;
    transition: all 0.4s ease;
    height: 60px;
    display: flex;
    align-items: center;
    justify-content: center;
}

.menu-items a:hover{
    background-color: #EEEEEE;
}

.menu-items a .menu-item{
    text-decoration: none;
    width: 200px;
    width: 130px;
    display: flex;
    align-items: center;
    justify-content: space-between;
}

.menu-item svg{
    width: 30px;
    height: 30px;
    transition: all 0.4s ease;
}

.menu-item a:hover svg{
    background: #EEEEEE;
}



@media screen and (max-width: 1400px) {
    .profile-info-widget{
        background-color: #fff;
        border-radius: 20px;
        padding: 30px 10px;
        width: 300px;
        margin-top: 20px;
        display: flex;
        flex-direction: column;
        align-items: center;
    }
}

@media screen and (max-width: 968px) {
    .profile-info-widget{
        display: none;
    }
}

</style>