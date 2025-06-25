<script setup>
import { ref, onMounted, computed, nextTick, watch } from 'vue';
import axios from 'axios';
import { useRoute, useRouter } from 'vue-router';
import Tabs from 'primevue/tabs';
import TabList from 'primevue/tablist';
import Tab from 'primevue/tab';
import TabPanels from 'primevue/tabpanels';
import TabPanel from 'primevue/tabpanel';
import { onBeforeRouteUpdate } from 'vue-router';
import { useToast } from 'primevue/usetoast';

const router = useRouter();
const route = useRoute();
const toast = useToast();
const nickname = route.params.nickname;  // Get the nickname from the route
const userProfile = ref(null);
const loading = ref(true);
const error = ref(null);
const value = ref('0'); // For tabs
import DefaultBanner from '@/assets/default-banner.jpg';
import OtherMiniPostComponent from './otherMiniPostComponent.vue';
import MiniPostComponent from './miniPostComponent.vue';
import Padlock from '@/assets/padlock.png';

// const followStatus = ref(null);
// const isRequesting = ref(false);
const followerCount = ref(0);
const followingCount = ref(0);
const userPosts = ref([]);
const postsLoading = ref(false);
// const postCount = ref(0);

const followState = ref({
  status: null, // 'none', 'pending', 'accepted'
  count: 0,
  loading: false
})

// Notification state for user feedback
const notification = ref({
  show: false,
  message: '',
  type: 'info' // 'success', 'error', 'info', 'warning'
})

// Watch for followState changes to ensure immediate UI updates
watch(followState, (newState, oldState) => {
  console.log('Follow state changed:', {
    old: oldState,
    new: newState
  });
}, { deep: true, immediate: true })

// Add these new state variables
const likedPosts = ref([]);
const likedPostsLoading = ref(false);
const likedPostsError = ref(null);

const userComments = ref([]);
const commentsLoading = ref(false);
const commentsError = ref(null);

const loadLikedPosts = async () => {
  console.group('[DEBUG] Loading liked posts for user in OtherProfile');
  likedPostsLoading.value = true;
  likedPostsError.value = null;
  
  try {
    const targetUserId = userProfile.value?.id;
    if (!targetUserId) {
      throw new Error('User profile not loaded yet');
    }
    
    console.log(`Fetching liked posts for user ID: ${targetUserId}`);
    
    const token = localStorage.getItem('session_token');
    if (!token) {
      throw new Error('Not authenticated');
    }
    
    const response = await axios.get(`http://localhost:8080/api/user/liked-posts`, {
      headers: { 
        Authorization: `Bearer ${token}` 
      },
      params: {
        target_user_id: targetUserId  // The profile being viewed
      }
    });
    
    console.log('Response data:', response.data);
    
    if (!Array.isArray(response.data)) {
      console.error('Invalid response format - expected array:', response.data);
      throw new Error('Invalid response from server');
    }
    
    likedPosts.value = response.data;
    
  } catch (error) {
    console.error('Error loading liked posts:', error);
    likedPostsError.value = error.message || 'Failed to load liked posts';
  } finally {
    likedPostsLoading.value = false;
    console.groupEnd();
  }
};

console.log("follow state: ", followState);

// Add this inside your <script setup>
watch(userProfile, (newVal) => {
  if (newVal && !newVal.id) {
    console.log('Adding temporary ID to profile');
    userProfile.value = {
      ...newVal,
      id: userProfile.value.id // Hardcoded ID that works
    };
  }
}, { deep: true, immediate: true });

onBeforeRouteUpdate(async (to, from, next) => {
  if (to.params.nickname !== from.params.nickname) {
    await loadProfileData();
  }
  next();
});

const loadUserPosts = async () => {
  postsLoading.value = true;
  try {
    const token = localStorage.getItem('session_token');
    const response = await axios.get('http://localhost:8080/api/otheruserposts', {
      headers: { Authorization: `Bearer ${token}` },
      params: { user_id: userProfile.value.id } // Uses profile's ID (67)
    });
    userPosts.value = response.data;
  } catch (err) {
    console.error('Error loading posts:', err);
  } finally {
    postsLoading.value = false;
  }
};

async function testFetchPosts() {
  if (!userProfile.value) {
    console.log('Waiting for user profile to load...');
    await loadProfileData();
  }

  const token = localStorage.getItem('session_token');
  const userId = userProfile.value?.id;

  if (!userId) {
    console.error('User ID not available in testfetchposts');
    return;
  }
  
  try {
    const response = await fetch(
      `http://localhost:8080/api/otheruserposts?user_id=${userId}`, {
        headers: { 'Authorization': `Bearer ${token}` }
      }
    );
    
    if (!response.ok) throw new Error(`HTTP error! status: ${response.status}`);
    
    const data = await response.json();
    console.log('Direct fetch results:', data);
    userPosts.value = data; // <-- THIS IS THE CRITICAL LINE YOU'RE MISSING
  } catch (error) {
    console.error('Direct fetch failed:', error);
  }
}

// testFetchPosts();

watch(userProfile, (newVal) => {
  if (newVal && newVal.id) {
    testFetchPosts();
  }
});

// Call it when profile loads
watch(userProfile, (newVal) => {
  if (newVal?.id) {
    // getPostCount();
    loadUserPosts(); // Your existing posts loader
  }
});

// Update the watch for tab changes
const activeTab = ref('0');

watch(activeTab, (newTab) => {
  if (newTab === '1') { // Comments tab
    loadUserComments();
  } else if (newTab === '2') { // Liked Posts tab
    loadLikedPosts();
  }
});

// Load all data
const loadProfileData = async () => {
  try {
    loading.value = true;
    
    // Clear existing data
    likedPosts.value = [];
    userComments.value = [];
    userPosts.value = [];
    
    const token = localStorage.getItem('session_token');
    if (!token) {
      await router.push('/login');
      return;
    }

    await Promise.all([
      checkFollowStatus(),
      getFollowerCount(),
      loadUserProfile()
    ]);

    // After profile is loaded, load other data if profile is not private or user is a follower
    if (userProfile.value && (!userProfile.value.is_private || followState.value.status === 'accepted')) {
      await Promise.all([
        loadUserPosts(),
        loadUserComments(),
        loadLikedPosts()
      ]);
    }
  } catch (error) {
    console.error("Profile load error:", error);
  } finally {
    loading.value = false;
  }
};

const handleFollow = async () => {
  followState.value.loading = true
  
  try {
    const token = localStorage.getItem('session_token')
    if (!token) {
      await router.push('/login')
      return
    }

    const endpoint = followState.value.status === 'accepted' ? 'unfollow' : 'follow'
    const { data } = await axios.post(
      `http://localhost:8080/${endpoint}`,
      { nickname: nickname },
      {
        headers: {
          'Authorization': `Bearer ${token}`,
          'Content-Type': 'application/json'
        }
      }
    )

    // Update state from response
    followState.value = {
      status: data.status || (endpoint === 'follow' ? 'accepted' : 'none'),
      count: data.count || followState.value.count + (endpoint === 'follow' ? 1 : -1),
      loading: false
    }

  } catch (error) {
    console.error("Follow error:", error.response?.data || error.message)
    
    // Special case: already following
    if (error.response?.data?.message?.includes("Already following")) {
      followState.value.status = 'accepted'
    }
    
    // Force refresh actual state
    await checkFollowStatus()
  } finally {
    followState.value.loading = false
  }
}

const postCount = computed(() => {
  return userPosts.value?.length || 0;
});

const loadUserProfile = async () => {
  const token = localStorage.getItem('session_token');
  try {
    const response = await axios.get(`http://localhost:8080/api/otherprofile?nickname=${nickname}`, {
      headers: { 'Authorization': `Bearer ${token}` }
    });
    
    console.log('Full profile response:', response.data); // Debug the complete response
    
    // Ensure the response has an ID field
    if (!response.data.id) {
      console.error('Profile response missing ID! Adding temporary ID for testing');
      response.data.id = 68; // Temporary fix - remove after debugging
    }
    
    userProfile.value = response.data;
    console.log('Profile loaded with ID:', userProfile.value.id); // Should now show the ID
  } catch (error) {
    console.error("Failed to load profile:", error);
  }
};

const checkFollowStatus = async () => {
  try {
    const token = localStorage.getItem('session_token')
    if (!token) {
      await router.push('/login')
      return
    }

    const { data } = await axios.get(
      `http://localhost:8080/api/followstatus?nickname=${nickname}`,
      {
        headers: {
          'Authorization': `Bearer ${token}`,
          'Content-Type': 'application/json'
        }
      }
    )

    followState.value.status = data.status || 'none'
  } catch (error) {
    console.error("Status check failed:", error)
    
    if (error.response?.status === 401) {
      localStorage.removeItem('session_token')
      await router.push('/login')
    }
  }
}

// Get follower count
const getFollowerCount = async () => {
  try {
    const { data } = await axios.get(
      `http://localhost:8080/api/followcount?nickname=${nickname}`
    )
    followState.value.count = data.followers || 0
  } catch (error) {
    console.error("Failed to get follower count:", error)
  }
}

onMounted(async () => {
  console.log('Starting profile load...');
  await loadProfileData();
  await getUserFollowCounts();
  console.log('Profile load complete. ID exists?', !!userProfile.value?.id);
  // Only call testFetchPosts if we have a profile
  if (userProfile.value?.id) {
    await testFetchPosts();
  }
});

console.log('Follow status:', followState.value);
console.log('Follower count:', followerCount.value);
console.log('User profile:', userProfile.value);

const handleFollowRequest = async () => {
    console.log('handleFollowRequest called with status:', followState.value.status);

    if (followState.value.status === 'accepted' || followState.value.status === 'pending') {
        console.log('Calling handleUnfollow to cancel/unfollow');
        await handleUnfollow();
        return;
    }

    // For 'none', 'declined', or any other status, send a new follow request
    console.log('Sending new follow request');
    followState.value.loading = true;
    try {
        const token = localStorage.getItem('session_token');
        if (!token) {
            await router.push('/login');
            return;
        }

        const { data } = await axios.post(
            `http://localhost:8080/follow`,
            { nickname: nickname },
            {
                headers: {
                    'Authorization': `Bearer ${token}`,
                    'Content-Type': 'application/json'
                }
            }
        );

        console.log('Follow request response:', data);

        // Immediately update state from response for instant UI feedback
        const newStatus = data.status !== undefined ? data.status : followState.value.status;
        const newCount = data.count !== undefined ? data.count : followState.value.count;

        // Update state using reactive assignment to ensure Vue detects changes
        followState.value = {
            ...followState.value,
            status: newStatus,
            count: newCount,
            loading: true // Keep loading true until finally block
        };

        console.log('Follow state immediately after request:', followState.value);

        // Show appropriate success message
        if (newStatus === 'pending') {
            showNotification('Follow request sent! Waiting for approval.', 'success');
        } else if (newStatus === 'accepted') {
            showNotification('Now following this user!', 'success');
        }

        // Force Vue to update the DOM immediately
        await nextTick();

    } catch (error) {
        console.error("Follow request error:", error);
        console.error("Error response:", error.response?.data);

        // Show error message to user
        const errorMessage = error.response?.data?.error || error.message || 'Failed to send follow request';
        showNotification(errorMessage, 'error');

        // Only refresh status on error
        await checkFollowStatus();
        await getFollowerCount();
    } finally {
        followState.value.loading = false;
    }
};

const handleUnfollow = async () => {
    followState.value.loading = true;
    try {
        const token = localStorage.getItem('session_token');
        if (!token) {
            await router.push('/login');
            return;
        }

        console.log('Attempting to unfollow/cancel request for:', nickname);
        console.log('Current follow state before unfollow:', followState.value);

        const { data } = await axios.post(
            `http://localhost:8080/unfollow`,
            { nickname: nickname },
            {
                headers: {
                    'Authorization': `Bearer ${token}`,
                    'Content-Type': 'application/json'
                }
            }
        );

        console.log('Unfollow response:', data);

        // Immediately update state from response for instant UI feedback
        const newStatus = data.status !== undefined ? data.status : 'none';
        const newCount = data.count !== undefined ? data.count : followState.value.count;

        // Update state using reactive assignment to ensure Vue detects changes
        followState.value = {
            ...followState.value,
            status: newStatus,
            count: newCount,
            loading: true // Keep loading true until finally block
        };

        console.log('Follow state immediately after unfollow:', followState.value);

        // Force Vue to update the DOM immediately
        await nextTick();

    } catch (error) {
        console.error("Unfollow error:", error);
        console.error("Error response:", error.response?.data);

        // Only refresh status on error to get current state
        await checkFollowStatus();
        await getFollowerCount();
    } finally {
        followState.value.loading = false;
    }
};

const formatDate = (dateStr) => {
    const date = new Date(dateStr);
    return date.toISOString().split('T')[0];
};

// Get follower and following counts for the profile being viewed
const getUserFollowCounts = async () => {
  try {
    const res = await axios.get(`http://localhost:8080/api/userfollowcount?nickname=${encodeURIComponent(nickname)}`);
    // followerCount.value = res.data.followers;
    followingCount.value = res.data.following;
    // console.log("followers count: ", followerCount.value);
    console.log("following count: ", followingCount.value);
  } catch (err) {
    console.error('Failed to get follow counts:', err);
  }
};

const loadUserComments = async () => {
  console.group('[DEBUG] Loading comments for user in OtherProfile');
  commentsLoading.value = true;
  commentsError.value = null;
  
  try {
    const targetUserId = userProfile.value?.id;
    if (!targetUserId) {
      throw new Error('User profile not loaded yet');
    }
    
    console.log(`Fetching comments for user ID: ${targetUserId}`);
    
    const token = localStorage.getItem('session_token');
    if (!token) {
      throw new Error('Not authenticated');
    }
    
    const response = await axios.get(`http://localhost:8080/api/user/comments`, {
      headers: { 
        Authorization: `Bearer ${token}` 
      },
      params: {
        target_user_id: targetUserId
      }
    });
    
    if (!Array.isArray(response.data)) {
      console.error('Invalid response format - expected array:', response.data);
      throw new Error('Invalid response from server');
    }
    
    userComments.value = response.data;
    
  } catch (error) {
    console.error('Error loading comments:', error);
    commentsError.value = error.message || 'Failed to load comments';
  } finally {
    commentsLoading.value = false;
    console.groupEnd();
  }
};

const navigateToFollowing = () => {
  router.push(`/profile/${nickname}/following`);
};

// Show notification to user using toast
const showNotification = (message, type = 'info') => {
  const severityMap = {
    'success': 'success',
    'error': 'error',
    'warning': 'warn',
    'info': 'info'
  };

  toast.add({
    severity: severityMap[type] || 'info',
    summary: type === 'success' ? 'Success' : type === 'error' ? 'Error' : 'Info',
    detail: message,
    life: 3000
  });
};

</script>

<template>
        <!-- Notification Toast -->
        <div v-if="notification.show"
             :class="['notification-toast', `notification-${notification.type}`]">
            {{ notification.message }}
            <button @click="notification.show = false" class="notification-close">×</button>
        </div>

        <div class="profile-container" :key="nickname">
            <div v-if="loading" class="loading">
                <p>Loading user profile...</p>
            </div>
            <div v-else-if="error" class="error">
                <p>Error: {{ error }}</p>
            </div>
            <div v-else-if="userProfile" class="profile">
                <div class="profile-container">
                    <div class="Banner">
                        <img :src="DefaultBanner" class="banner-img" width="100vw" height="150px">
                        <img :src="userProfile.avatar" alt="User Avatar" class="profile-avatar" />
                    </div>
                </div>
                <div class="Profile-content">
                    <div class="flex">
                        <div class="left">
                                <h2>{{ userProfile.nickname }}</h2>
                                    <p class="small-grey-subtitle">{{ userProfile.email }}</p>
                                    <br>
                                    <p class="bio-text">{{ userProfile.about }}</p>
                                    <div class="flex flex-start-class">
                                        <div class="name">
                                            <p class="small-grey-subtitle">Full Name</p>
                                            <h3>{{ userProfile.first_name }} {{ userProfile.last_name }}</h3>
                                        </div>
                                        <div class="date">
                                            <p class="small-grey-subtitle">Birthday</p>
                                            <h3>{{ formatDate(userProfile.date_of_birth) }}</h3>
                                        </div>
                                    </div>
                                    <div class="box">
                                        <div class="row">
                                            <div class="stat">
                                                <a @click.prevent="router.push(`/profile/${nickname}/followers`)" class="followers-link">
                                                    <h3>{{ followState.count }}</h3>
                                                    <p>Followers</p>
                                                </a>
                                            </div>
                                            <div class="stat">
                                                <h3>{{ postCount }}</h3>
                                                <p>Posts</p>
                                            </div>
                                        </div>
                                        <div class="line"></div>
                                        <div class="row row2">
                                            <div class="stat">
                                              <a @click.prevent="navigateToFollowing" class="followers-link">
                                                <h3>{{ followingCount }}</h3>
                                                <p>Following</p>
                                              </a>
                                            </div>
                                            <!-- <div class="stat">
                                                <h3>{{ followingCount }}</h3>
                                                <p>Following</p>
                                            </div> -->
                                            <!-- <div class="stat">
                                                <h5 class="sstat">Public</h5>
                                                <p>user</p>
                                            </div> -->
                                        </div>
                                    </div>
                            </div>
                            <div class="right">
    <!-- Show private content message only if:
         1. Profile is private AND
         2. Current user is not an accepted follower -->
    <div v-if="userProfile.is_private && followState.status !== 'accepted'">
        <div class="private-content">
            <div class="flex-ended">
                <button
                    @click="handleFollowRequest"
                    :disabled="followState.loading"
                    :class="{
                        'request-btn': followState.status === 'none',
                        'pending-btn': followState.status === 'pending',
                        'unfollow-btn': followState.status === 'accepted',
                        'denied-btn': followState.status === 'declined'
                    }"
                >
                    <span v-if="followState.loading">Processing...</span>
                    <span v-else>
                        {{
                            followState.status === 'none' ? 'Request' :
                            followState.status === 'pending' ? 'Cancel Request' :
                            followState.status === 'declined' ? 'Request' :
                            followState.status === 'accepted' ? 'Unfollow' :
                            'Request'
                        }}
                    </span>
                </button>
            </div>
            <div class="H-line"></div>
            <div class="content-msg">
                <div class="msg">
                    <img :src="Padlock" alt="padlock">
                    <p>This account is private. Request to see content</p>
                </div>
            </div>
        </div>
    </div>
    
    <!-- Show content (tabs) if:
         1. Profile is not private OR
         2. Current user is an accepted follower -->
    <div v-else>
        <div class="flex-ended">
            <button
                @click="handleFollow"
                :disabled="followState.loading"
                :class="{
                    'follow-btn': followState.status !== 'accepted',
                    'unfollow-btn': followState.status === 'accepted'
                }"
            >
                <span v-if="followState.loading">Processing...</span>
                <span v-else>
                    {{ followState.status === 'accepted' ? 'Unfollow' : 'Follow' }}
                </span>
            </button>
        </div>
        <div class="tabs-container">
            <Tabs v-model:value="value">
                <TabList style="background-color: transparent;">
                    <Tab value="0">Posts</Tab>
                    <Tab value="1">Comments</Tab>
                    <Tab value="2">Liked Posts</Tab>
                </TabList>
                <TabPanels>
                    <TabPanel value="0">
                        <div class="scrollable-box">
                            <div v-if="postsLoading" class="loading-posts">
                                Loading posts...
                            </div>
                            <div v-else-if="userProfile.is_private && followState.status !== 'accepted'" class="private-posts-message">
                                <div class="content-msg">
                                    <div class="msg">
                                        <img :src="Padlock" alt="padlock">
                                        <p>This account is private. Follow to see their posts.</p>
                                    </div>
                                </div>
                            </div>
                            <div v-else-if="userPosts.length === 0" class="empty-state">
                                <div class="content-msg">
                                    <div class="msg">
                                        <p>{{ userProfile.nickname }} hasn't posted anything yet</p>
                                    </div>
                                </div>
                            </div>
                            <div v-else class="mini-post-container">
                                <div v-for="post in userPosts" :key="post.id" class="mini-post">
                                    <OtherMiniPostComponent 
                                        v-if="post" 
                                        :post="post" 
                                    />
                                </div>
                            </div>
                        </div>
                    </TabPanel>
                    <TabPanel value="1">
                        <div class="scrollable-box">
                          <div v-if="commentsLoading" class="loading-comments">
                            Loading comments...
                          </div>
                          <div v-else-if="userProfile.is_private && followState.status !== 'accepted'" class="private-content-message">
                            <div class="content-msg">
                                <div class="msg">
                                    <img :src="Padlock" alt="padlock">
                                    <p>This account is private. Follow to see their comments.</p>
                                </div>
                            </div>
                          </div>
                          <div v-else-if="userComments.length === 0" class="empty-state">
                            <div class="content-msg">
                                <div class="msg">
                                    <p>{{ userProfile.nickname }} hasn't commented on any posts yet</p>
                                </div>
                            </div>
                          </div>
                          <div v-else class="comments-container">
                            <div v-for="comment in userComments" :key="comment.id" class="comment-item">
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
                        <div v-if="likedPostsLoading" class="loading-posts">
                            Loading liked posts...
                        </div>
                        <div v-else-if="userProfile.is_private && followState.status !== 'accepted'" class="private-content-message">
                            <div class="content-msg">
                                <div class="msg">
                                    <img :src="Padlock" alt="padlock">
                                    <p>This account is private. Follow to see their liked posts.</p>
                                </div>
                            </div>
                        </div>
                        <div v-else-if="likedPosts.length === 0" class="empty-state">
                            <div class="content-msg">
                                <div class="msg">
                                    <p>{{ userProfile.nickname }} hasn't liked any posts yet</p>
                                </div>
                            </div>
                        </div>
                        <div v-else class="mini-post-container">
                          <div v-for="post in likedPosts" :key="post.id" class="mini-post">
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
                <!-- <h1>{{ userProfile.nickname }}'s Profile</h1>
                <div class="profile-info">
                    <img :src="userProfile.avatar" alt="User Avatar" class="profile-avatar" />
                    <div class="profile-details">
                        <p v-if="userProfile.email"><strong>Email:</strong> {{ userProfile.email }}</p>
                        <p v-if="userProfile.first_name"><strong>First Name:</strong> {{ userProfile.first_name }}</p>
                        <p v-if="userProfile.last_name"><strong>Last Name:</strong> {{ userProfile.last_name }}</p>
                        <p v-if="userProfile.date_of_birth"><strong>Date of Birth:</strong> {{ userProfile.date_of_birth }}</p>
                        <p><strong>Nickname:</strong> {{ userProfile.nickname }}</p>
                        <p v-if="userProfile.about"><strong>About:</strong> {{ userProfile.about }}</p>
                        <p><strong>Privacy:</strong> {{ userProfile.is_private ? 'Private' : 'Public' }}</p>
                    </div>
                </div> -->
            </div>
            <div v-else class="no-profile">
                <p>No profile data available</p>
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
    .profile-container{
        margin-top: 40px;

    }
    .page-content-container .banner{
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
        width: 52vw;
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
    .flex-ended{
        display: flex;
        justify-content: flex-end;
    }
    .flex-ended .p-button{
        background-color: black !important;
        color: white !important;
        transition: all 0.3s ease;
    }
    .flex-ended .p-button:hover{
        border: none;
        background-color: rgb(44, 44, 44) !important;
    }
    .H-line{
        width: 100%;
        height: 1.2px;
        background-color: #e3e3e3;
        margin-top: 10px;
    }
    .content-msg{
        display: flex;
        justify-content: center;
        align-items: center;
        min-height: 300px;
    }
    .content-msg .msg{
        display: flex;
        flex-direction: column;
        text-align: center;
        justify-content: center;
        align-items: center;
        width: 250px;
        line-height: 1rem;
        color: #A0A0A0;
    }
    .content-msg .msg img{
        width: 40px;
        margin-bottom: 15px;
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

.comment-meta {
  display: flex;
  flex-direction: column;
  font-size: 0.8rem;
  color: #666;
  gap: 2px;
}

.comment-content {
  margin: 10px 0;
  line-height: 1.4;
  color: #444;
  font-size: 0.9rem;
  padding-left: 52px;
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

.no-comments {
  text-align: center;
  padding: 20px;
  color: #666;
}

.empty-state {
    display: flex;
    justify-content: center;
    align-items: center;
    min-height: 200px;
    width: 100%;
}

.empty-state .content-msg {
    text-align: center;
}

.empty-state .msg {
    color: #666;
    font-size: 1rem;
}

.loading-posts,
.loading-comments {
    display: flex;
    justify-content: center;
    align-items: center;
    min-height: 200px;
    color: #666;
}

.private-content-message {
    display: flex;
    justify-content: center;
    align-items: center;
    min-height: 200px;
}

.private-content-message .msg {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 10px;
}

.private-content-message img {
    width: 40px;
    height: 40px;
    opacity: 0.6;
}

.error-message {
    background-color: #fee;
    color: #c33;
    padding: 1rem;
    border-radius: 8px;
    margin: 1rem 0;
    text-align: center;
}

.error-message button {
    margin-left: 10px;
    padding: 4px 12px;
    border: 1px solid #c33;
    background: none;
    color: #c33;
    border-radius: 4px;
    cursor: pointer;
}

.error-message button:hover {
    background-color: #c33;
    color: white;
}

/* Button styles for different follow states */
.request-btn, .follow-btn {
  background-color: #007bff !important;
  color: white !important;
  border: none;
  padding: 8px 16px;
  border-radius: 6px;
  cursor: pointer;
  transition: all 0.3s ease;
}

.request-btn:hover, .follow-btn:hover {
  background-color: #0056b3 !important;
}

.pending-btn {
  background-color: #ffc107 !important;
  color: #212529 !important;
  border: none;
  padding: 8px 16px;
  border-radius: 6px;
  cursor: pointer;
  transition: all 0.3s ease;
}

.pending-btn:hover {
  background-color: #e0a800 !important;
}

.unfollow-btn {
  background-color: #dc3545 !important;
  color: white !important;
  border: none;
  padding: 8px 16px;
  border-radius: 6px;
  cursor: pointer;
  transition: all 0.3s ease;
}

.unfollow-btn:hover {
  background-color: #c82333 !important;
}

.denied-btn {
  background-color: #6c757d !important;
  color: white !important;
  border: none;
  padding: 8px 16px;
  border-radius: 6px;
  cursor: pointer;
  transition: all 0.3s ease;
}

.denied-btn:hover {
  background-color: #5a6268 !important;
}

button:disabled {
  opacity: 0.6;
  cursor: not-allowed !important;
}

button:disabled:hover {
  background-color: inherit !important;
}

/* Notification Toast Styles */
.notification-toast {
  position: fixed;
  top: 20px;
  right: 20px;
  padding: 12px 20px;
  border-radius: 8px;
  color: white;
  font-weight: 500;
  z-index: 1000;
  display: flex;
  align-items: center;
  gap: 10px;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
  animation: slideIn 0.3s ease-out;
}

.notification-success {
  background-color: #28a745;
}

.notification-error {
  background-color: #dc3545;
}

.notification-info {
  background-color: #17a2b8;
}

.notification-warning {
  background-color: #ffc107;
  color: #212529;
}

.notification-close {
  background: none;
  border: none;
  color: inherit;
  font-size: 18px;
  cursor: pointer;
  padding: 0;
  margin-left: 10px;
}

.notification-close:hover {
  opacity: 0.7;
}

@keyframes slideIn {
  from {
    transform: translateX(100%);
    opacity: 0;
  }
  to {
    transform: translateX(0);
    opacity: 1;
  }
}

</style>
