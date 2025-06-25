<script setup>
import { ref, onMounted } from 'vue';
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

console.log("User ID in profile:", userId);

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

    // Load profile, follow counts, and post count in parallel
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
            <div v-else-if="userProfile" class="profile">
                <div class="profile-info-widget">
                    <img :src="userProfile.avatar" alt="User Avatar" class="profile-avatar" />
                    <div class="profile-details">
                        <h5 class="username"><strong>{{ userProfile.nickname }}</strong></h5>
                        <p>{{ userProfile.email }}</p>
                    </div>
                    <div class="profile-stats items-center">
                        <div class="stat">
                            <h6>{{ followStats.posts }}</h6>
                            <p>Posts</p>
                        </div>
                        <div class="stat">
                            <h6>{{ followStats.followers }}</h6>
                            <p>Followers</p>
                        </div>
                        <div class="stat">
                            <h6>{{ followStats.following }}</h6>
                            <p>Following</p>
                        </div>
                    </div>
                    <Button @click="router.push('/profile')" label="My Profile" severity="contrast" raised />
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
    width: 80%;
    margin-top: 10px;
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