<script setup>
import { ref, onMounted, watch } from 'vue';
import axios from 'axios';
import { useRoute, useRouter } from 'vue-router';
import { useUserStore } from '../stores/userStore';
import Tabs from 'primevue/tabs';
import SelectButton from 'primevue/selectbutton';
import TabList from 'primevue/tablist';
import Tab from 'primevue/tab';
import TabPanels from 'primevue/tabpanels';

import TabPanel from 'primevue/tabpanel';
import MiniPostComponent from './miniPostComponent.vue';
import DefaultBanner from '@/assets/default-banner.jpg';

const router = useRouter();
const route = useRoute();
const userId = route.query.userId;
const userStore = useUserStore();

const loading = ref(true);
const error = ref(null);
const isPrivate = ref(null);
const followStats = ref({ followers: 0, following: 0, posts: 0 });
const userPosts = ref([]);
const postsLoading = ref(false);
const postsError = ref(null);
const likedPosts = ref([]);
const likedPostsLoading = ref(false);
const likedPostsError = ref(null);
const userComments = ref([]);
const commentsLoading = ref(false);
const commentsError = ref(null);
const activeTab = ref('0');

watch(activeTab, (newTab) => {
  if (newTab === '1' && userStore.userComments.length === 0) loadUserComments();
  else if (newTab === '2' && userStore.likedPosts.length === 0) loadLikedPosts();
});

watch(() => isPrivate.value, async (newVal, oldVal) => {
  if (!['Public', 'Private'].includes(newVal)) {
    console.warn('🛑 Invalid isPrivate value:', newVal);
    return;
  }

  console.log('new priv', newVal);

  try {
    const token = localStorage.getItem('session_token');
    const formData = new FormData();

    // ✅ Always convert explicitly to string
    formData.append('isPrivate', newVal.toString());

    await axios.post('http://localhost:8080/api/profile/update-privacy', formData, {
      headers: {
        'Authorization': `Bearer ${token}`,
        // ✅ DO NOT manually set Content-Type for FormData
      }
    });

    console.log('✅ Privacy updated to:', newVal);
    userStore.userProfile.is_private = (newVal === 'Private');
  } catch (err) {
    console.error('❌ Failed to update privacy:', err);
  }
});


const loadProfileData = async () => {
  try {
    loading.value = true;
    error.value = null;
    userStore.setLikedPosts([]);
    userStore.setUserComments([]);
    userPosts.value = [];

    const token = localStorage.getItem('session_token');
    if (!token) return await router.push('/login');

    const config = { headers: { Authorization: `Bearer ${token}` } };

    const [profileRes, countsRes, postCountRes] = await Promise.all([
      axios.get('http://localhost:8080/api/profile/me', config),
      axios.get('http://localhost:8080/api/myfollowcount', config),
      axios.get('http://localhost:8080/api/postcount', config)
    ]);

    userStore.setUserProfile(profileRes.data);
    isPrivate.value = profileRes.data.is_private ? 'Private' : 'Public';

    followStats.value = {
      ...countsRes.data,
      posts: postCountRes.data.count
    };

    await Promise.all([
      loadUserPosts(),
      loadUserComments(),
      loadLikedPosts()
    ]);
  } catch (err) {
    console.error('Profile load error:', err);
    error.value = err.response?.data?.error || 'Failed to load profile';
  } finally {
    loading.value = false;
  }
};

const loadUserPosts = async () => {
  postsLoading.value = true;
  postsError.value = null;
  try {
    const token = localStorage.getItem('session_token');
    if (!token || !userStore.userProfile?.id) throw new Error('Missing session or profile');

    const response = await axios.get('http://localhost:8080/api/userposts', {
      headers: { Authorization: `Bearer ${token}` },
      params: { user_id: userStore.userProfile.id },
      timeout: 5000
    });

    if (!Array.isArray(response.data)) throw new Error('Invalid posts format');
    userPosts.value = response.data;
  } catch (err) {
    postsError.value = `Failed to load posts: ${err.message}`;
  } finally {
    postsLoading.value = false;
  }
};

const loadUserComments = async () => {
  try {
    const token = localStorage.getItem('session_token');
    if (!token) throw new Error('No session token');

    const response = await axios.get('http://localhost:8080/api/user/comments', {
      headers: { Authorization: `Bearer ${token}` },
      params: { target_user_id: userStore.userProfile?.id }
    });

    if (!Array.isArray(response.data)) throw new Error('Invalid comments response');
    userStore.setUserComments(response.data);
  } catch (error) {
    console.error('Error loading comments:', error);
  }
};

const loadLikedPosts = async () => {
  try {
    const token = localStorage.getItem('session_token');
    if (!token) throw new Error('No session token');

    const response = await axios.get('http://localhost:8080/api/user/liked-posts', {
      headers: { Authorization: `Bearer ${token}` },
      params: { target_user_id: userStore.userProfile?.id }
    });

    if (!Array.isArray(response.data)) throw new Error('Invalid liked posts response');
    userStore.setLikedPosts(response.data);
  } catch (error) {
    console.error('Error loading liked posts:', error);
  }
};

watch(() => route.query.userId, async (newUserId) => {
  if (newUserId) await loadProfileData();
});

onMounted(loadProfileData);

const logout = async () => {
  try {
    const token = localStorage.getItem('session_token');
    if (!token) throw new Error('No session token');

    await axios.post('http://localhost:8080/api/logout', {}, {
      headers: { Authorization: `Bearer ${token}` }
    });

    localStorage.removeItem('session_token');
    await router.push('/login');
  } catch (error) {
    console.error('Error logging out:', error);
  }
};

const formatDate = (dateStr) => new Date(dateStr).toISOString().split('T')[0];
</script>

<template>
    <div class="page-content">
        <div class="page-container">
            <div v-if="loading" class="loading">
                <p>Loading user profile...</p>
            </div>
            <div v-else-if="error" class="error">
                <p>Error: {{ error }}</p>
            </div>
            <div v-else-if="userStore.userProfile" class="profile">
                <div class="profile-container">
                    <div class="Banner">
                        <img :src="DefaultBanner" class="banner-img" width="100vw" height="150px">
                        <img :src="userStore.userProfile.avatar" alt="User Avatar" class="profile-avatar" />
                    </div>
                    <div class="Profile-content">
                        <div class="flex">
                            <div class="left">
                                <h2>{{ userStore.userProfile.nickname }}</h2>
                                <p class="small-grey-subtitle">{{ userStore.userProfile.email }}</p>
                                <br>
                                <p class="bio-text">{{ userStore.userProfile.about }}</p>
                                <div class="flex flex-start-class">
                                    <div class="name">
                                        <p class="small-grey-subtitle">Full Name</p>
                                        <h3>{{ userStore.userProfile.first_name }} {{ userStore.userProfile.last_name }}</h3>
                                    </div>
                                    <div class="date">
                                        <p class="small-grey-subtitle">Birthday</p>
                                        <h3>{{ formatDate(userStore.userProfile.date_of_birth) }}</h3>
                                    </div>
                                </div>
                                <div class="box">
                                    <div class="row">
                                        <!-- <div class="stat">
                                            <h3>{{ followStats.followers }}</h3>
                                            <p>Followers</p>
                                        </div> -->
                                        <div class="stat">
                                            <a @click.prevent="router.push(`/profile/${userStore.userProfile.nickname}/followers`)" class="followers-link">
                                                <h3>{{ followStats.followers }}</h3>
                                                <p>Followers</p>
                                            </a>
                                        </div>
                                        <div class="stat">
                                            <h3>{{ followStats.posts }}</h3>
                                            <p>Posts</p>
                                        </div>
                                    </div>
                                    <div class="line"></div>
                                    <div class="row row2">
                                        <!-- <div class="stat">
                                            <h3>{{ followStats.following }}</h3>
                                            <p>Following</p>
                                        </div> -->
                                        <div class="stat">
                                            <a @click.prevent="router.push(`/profile/${userStore.userProfile.nickname}/following`)" class="followers-link">
                                                <h3>{{ followStats.following }}</h3>
                                                <p>Following</p>
                                            </a>
                                        </div>
                                        <!-- <div class="stat">
                                            <h5 class="sstat">Public</h5>
                                            <p>user</p>
                                        </div> -->
                                    </div>
                                </div>
                                <div class="flex flex-column gap-1 Visibility">
                                    <SelectButton v-model="isPrivate" :options="['Public', 'Private']" name="visibility" />
                                  </div>

                                <!-- <Button label="Edit Profile" severity="Primary" />-->
                                <Button @click="logout" label="Log out" severity="danger" /> 
                            </div>
                            <div class="right">
                                <div class="tabs-container">
                                    <!-- <div class="flex mb-2 gap-2 justify-end">
                                        <Button @click="value = '0'" rounded label="1" class="w-8 h-8 p-0" :outlined="value !== '0'" />
                                        <Button @click="value = '1'" rounded label="2" class="w-8 h-8 p-0" :outlined="value !== '1'" />
                                        <Button @click="value = '2'" rounded label="3" class="w-8 h-8 p-0" :outlined="value !== '2'" />
                                    </div> -->

                                    <Tabs v-model:value="value">
                                        <TabList style="background-color: transparent;">
                                            <Tab value="0">Posts</Tab>
                                            <Tab value="1">Comments</Tab>
                                            <Tab value="2">Liked Posts</Tab>
                                        </TabList>
                                        <TabPanels>
                                            <TabPanel value="0">
                                                <div class="scrollable-box">
                                                    <div v-if="postsError" class="error-debug">
                                                    </div>
                                                    <div v-if="postsLoading" class="loading-posts">
                                                        Loading posts...
                                                    </div>
                                                    <div v-else-if="userPosts.length === 0" class="no-posts">
                                                        You haven't created any posts yet
                                                    </div>
                                                    <div v-else class="mini-post-container">
                                                        <div v-for="post in userPosts" :key="post.id" class="mini-post">
                                                            <MiniPostComponent 
                                                                v-if="post" 
                                                                :post="post" 
                                                            />
                                                        </div>
                                                    </div>
                                                </div>
                                            </TabPanel>
                                            <TabPanel value="1">
                                                <div class="scrollable-box">
                                                    <div v-if="!userStore.userComments.length" class="no-posts">
                                                        No comments found
                                                    </div>
                                                    <div v-else class="comments-container">
                                                        <div v-for="comment in userStore.userComments" :key="comment.id" class="comment-item">
                                                            <div class="comment-header">
                                                                <div class="comment-user">
                                                                    <img :src="comment.commenter.avatar" 
                                                                         alt="Commenter Avatar" 
                                                                         class="comment-avatar"
                                                                         @error="e => e.target.src = '/backend/pkg/db/Img/Avatars/default_avatar.jpg'" />
                                                                    <div class="comment-user-info">
                                                                        <span class="comment-username">
                                                                            {{ comment.commenter.nickname || `${comment.commenter.first_name} ${comment.commenter.last_name}` }}
                                                                        </span>
                                                                        <span class="comment-meta">
                                                                            <span class="comment-date">{{ formatDate(comment.created_at) }}</span>
                                                                            <span class="comment-on">on {{ comment.post_owner.nickname || 
                                                                              `${comment.post_owner.first_name} ${comment.post_owner.last_name}`}}'s post</span>
                                                                        </span>
                                                                    </div>
                                                                </div>
                                                                <div class="comment-actions">
                                                                    <a @click.prevent="router.push(`/post/${comment.post_id}`)" class="view-post-link">
                                                                        View Post
                                                                    </a>
                                                                </div>
                                                            </div>
                                                            <div class="comment-content">{{ comment.content }}</div>
                                                        </div>
                                                    </div>
                                                </div>
                                            </TabPanel>
                                            <TabPanel value="2">
                                                <div class="scrollable-box">
                                                    <div v-if="!userStore.likedPosts.length" class="no-posts">
                                                        No liked posts found
                                                    </div>
                                                    <div v-else class="mini-post-container">
                                                        <div v-for="post in userStore.likedPosts" :key="post.id" class="mini-post">
                                                            <MiniPostComponent :post="post" />
                                                        </div>
                                                    </div>
                                                </div>
                                            </TabPanel>
                                        </TabPanels>
                                    </Tabs>
                                </div>
                            </div>
                        </div>
                    </div>
                </div>
                <!-- <div class="profile-info">
                    <img :src="userStore.userProfile.avatar" alt="User Avatar" class="profile-avatar" />
                    <div class="profile-details">
                        <p><strong>Email:</strong> {{ userStore.userProfile.email }}</p>
                        <p><strong>First Name:</strong> {{ userStore.userProfile.first_name }}</p>
                        <p><strong>Last Name:</strong> {{ userStore.userProfile.last_name }}</p>
                        <p><strong>Date of Birth:</strong> {{ userStore.userProfile.date_of_birth }}</p>
                        <p><strong>Nickname:</strong> {{ userStore.userProfile.nickname }}</p>
                        <p><strong>About:</strong> {{ userStore.userProfile.about }}</p>
                        <p><strong>Privacy:</strong> {{ userStore.userProfile.is_private }}</p>
                    </div>
                </div>
                <Button @click="logout" class="logout-button" label="Log out" severity="danger" /> -->
            </div>
            <div v-else class="no-profile">
                <p>No profile data available</p>
            </div>
        </div>
    </div>
    
</template>
<style scoped>
.flex-start-class{
    display: flex !important;
    flex-direction: column !important;
    align-items: flex-start !important;
}
.sstat{
        font-size: 1rem;
    margin-top: 6px;
}
    body{
        background-color: white !important;
    }
    .page-content{
        padding-left: 0px;
        background-color: white !important;
    }
    .page-content .banner{
        width: 100vw;
        height: 150px;
        object-fit: cover;
    }
    .Banner .banner-img{
        width: 100vw;
        height: 170px;
        object-fit: cover;
        position: inherit;
        z-index: 1;
        margin-top: 0px;
    }
    .Banner .profile-avatar{
        border-radius: 50%;
        object-fit: cover;
        position: absolute;
        z-index: 1;
        border: 5px solid white;
        margin-top: 180px;
        margin-left: 10vw;
        width: 120px;
        height: 120px;
        top: 0;
        left: 0;
    }
    .Profile-content .flex .left{
        width: 29vw;
        margin-left: 11vw;
        margin-top: 55px;
        margin-bottom: 40px;
    }
    .Profile-content .flex .left h2{
        font-size: 1.7rem;
    }
    .small-grey-subtitle{
        color: #909090;
        margin-top: -8px;
        font-size: 0.9rem;
    }
    .bio-text{
        margin-bottom: 40px;
        width: 80%;
        text-align: justify;
        font-size: 0.8rem;
        line-height: 1rem;
        color: #696969;
    }
    .left .flex{
        width: 80%;
        /* gap: 15%; */
    }
    .flex .name{
        margin-right: 20px;
    }
    .flex .name p{
        color: #909090;
        font-size: 0.85rem;
    }
    .flex .name h3{
        margin-top: -7px;
    }
    .flex .date{

    }
    .flex .date .small-grey-subtitle{

    }
    .flex .date h3{
        margin-top: -7px;
    }
    .box{
        border: 1px solid #d8d3d3;
        border-radius: 15px;
        padding: 20px;
        width: 80%;
        margin-top: 30px;
        margin-bottom: 30px;
    }
    .box .row{
        display: flex;
        margin-bottom: 15px;
        gap: 35%;
        margin-left: 10%;
    }
    .box .row2{
        display: flex;
        margin-top: 16px;
        gap: 35%;
        margin-bottom: 0px;
    }
    .box .line{
        width: 100%;
    }
    .box .row .stat h3{
        font-size: 1.3rem;
        font-weight: bold;
    }
    .box .row .stat p{
        color: #848484;
        margin-top: -7px;
    }
    .p-button{
        background-color: #F1F1F1 !important;
        border: none;
        color: #4D4C51 !important;
        margin-right: 10px;
    }
    .p-button:hover{
        border: none;
        background-color: #D4D4D4 !important;
    }
    .p-button-danger{
        background-color: #F9E4E5 !important;
        border: none;
        color: #732D34 !important;
    }
    .p-button-danger:hover{
        background-color: #F0A9A7 !important;
        border: none;
    }
    .right{
        width: 52vw;
        margin-top: 40px;
    }
    .p-tablist-tab-list{
        background: transparent !important;
        color: black !important;
    }
    .p-tablist-tab-list{
        background: transparent !important;
        color: black !important;
    }
    .p-tablist-content .p-tablist-tab-list {
        background: #ffffff !important;
        color: black !important;
    }
    .p-tab {
        color: black !important;
        border-color: white !important;
    }
    .p-tab-active {
        border-color: #000000;
        color: #000000;
    }
    .p-tabpanels{
        background: transparent !important;
        color: black !important;
    }
    .p-tablist-active-bar {
        background: #000000 !important;
    } 
    .transparent-background {
        background-color: transparent !important;
    }
    .custom-tablist .p-tablist-header {
        background-color: transparent !important;
    }
    .scrollable-box {
        width: auto;
        height: 400px;
        overflow: auto; 
        overflow-x: hidden;
        padding: 10px;
    }
    .mini-post-container {
        display: grid;
        grid-template-columns: auto auto; /* Two columns */
        grid-auto-rows: minmax(100px, auto); /* Define row height */
        grid-gap: 10px; /* Gap between grid items */
    }

    .mini-post {
        /* border: 1px solid #ccc; */
        border-radius: 20px;
        padding: 15px;
        width: 350px;
        height: fit-content;
        box-shadow: rgba(50, 50, 93, 0.25) 0px 2px 5px -1px, rgba(0, 0, 0, 0.3) 0px 1px 3px -1px;
        transition: all 0.6s ease;
    }

    .mini-post:hover{
        box-shadow: rgba(100, 100, 111, 0.2) 0px 7px 29px 0px;
    }

    .followers-link {
        cursor: pointer;
        text-decoration: none;
        color: inherit;
        }

    .followers-link:hover {
        text-decoration: underline;
    }
    
    .comments-container {
        display: flex;
        flex-direction: column;
        gap: 15px;
        padding: 10px;
    }

    .comment-item {
        background-color: #f8f9fa;
        border-radius: 10px;
        padding: 15px;
        box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
        transition: all 0.3s ease;
    }

    .comment-item:hover {
        box-shadow: 0 4px 8px rgba(0, 0, 0, 0.15);
        transform: translateY(-2px);
    }

    .comment-header {
        display: flex;
        align-items: center;
        justify-content: space-between;
        margin-bottom: 10px;
    }

    .comment-user {
        display: flex;
        align-items: center;
        gap: 12px;
    }

    .comment-avatar {
        width: 40px;
        height: 40px;
        border-radius: 50%;
        object-fit: cover;
        border: 2px solid #fff;
        box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
    }

    .comment-user-info {
        display: flex;
        flex-direction: column;
    }

    .comment-username {
        font-weight: 600;
        color: #333;
        font-size: 0.95rem;
    }

    .comment-date {
        font-size: 0.8rem;
        color: #666;
    }

    .comment-content {
        margin: 10px 0;
        line-height: 1.4;
        color: #444;
        font-size: 0.9rem;
        padding-left: 52px; /* Aligns with the avatar */
    }

    .comment-actions {
        display: flex;
        align-items: center;
    }

    .view-post-link {
        color: #007bff;
        text-decoration: none;
        font-size: 0.85rem;
        padding: 4px 8px;
        border-radius: 4px;
        transition: all 0.2s ease;
    }

    .view-post-link:hover {
        background-color: rgba(0, 123, 255, 0.1);
        text-decoration: none;
    }

    .error-state {
        color: #dc3545;
        padding: 10px;
        background-color: #f8d7da;
        border-radius: 5px;
        margin: 10px 0;
    }

    .no-posts {
        text-align: center;
        padding: 20px;
        color: #666;
    }

    .no-posts button {
        margin-top: 10px;
        padding: 8px 16px;
        background-color: #007bff;
        color: white;
        border: none;
        border-radius: 5px;
        cursor: pointer;
    }

    .no-posts button:hover {
        background-color: #0056b3;
    }

    .comment-meta {
        display: flex;
        flex-direction: column;
        font-size: 0.8rem;
        color: #666;
        gap: 2px;
    }

    .comment-on {
        color: #666;
        font-style: italic;
    }
</style>
