<script setup>
import { ref, onMounted } from 'vue';
import { useRoute } from 'vue-router';
import axios from 'axios';
// import CreateGroupPostCreatePost from './CreateGroupPostCreatePost.vue';

const route = useRoute();
const groupId = parseInt(route.params.id);

const group = ref(null);
const members = ref([]);
const accessDenied = ref(false);

// const newPost = ref('');
const posts = ref([]);
const newComment = ref({});
const events = ref([]);
const userProfile = ref(null);
const error = ref(null);
const comments = ref([]);

// const fetchComments = async () => {
//   try {
//     const token = localStorage.getItem('session_token');
//     const postId = route.params.id;
    
//     if (!token) {
//       throw new Error('No session token found');
//     }

//     const response = await axios.get(`http://localhost:8080/api/comments?post_id=${postId}`, {
//       headers: { 
//         Authorization: `Bearer ${token}`,
//         'Content-Type': 'application/json'
//       }
//     });
    
//     comments.value = response.data;
//   } catch (err) {
//     console.error('Error fetching comments:', err);
//     error.value = err.response?.data || 
//                  err.message || 
//                  'Failed to load comments. Please try again later.';
//   }
// };

// const addComment = async () => {
//   if (!newComment.value.trim()) return;
  
//   isSubmitting.value = true;
//   try {
//     const token = localStorage.getItem('session_token');
//     const postId = route.params.id;
    
//     if (!token) {
//       throw new Error('No session token found');
//     }

//     // Ensure postId is a number
//     const numericPostId = parseInt(postId, 10);
//     if (isNaN(numericPostId)) {
//       throw new Error('Invalid post ID');
//     }

//     const response = await axios.post('http://localhost:8080/api/comments', 
//       {
//         post_id: numericPostId,
//         content: newComment.value.trim()
//       },
//       {
//         headers: { 
//           Authorization: `Bearer ${token}`,
//           'Content-Type': 'application/json'
//         }
//       }
//     );
    
//     if (response.data) {
//       // Ensure comments.value is an array before pushing
//       if (!Array.isArray(comments.value)) {
//         comments.value = [];
//       }
//       comments.value.push(response.data);
//       newComment.value = '';
//       await fetchComments(); // Refresh comments to ensure consistency
//     }
//   } catch (err) {
//     console.error('Error adding comment:', err);
//     if (err.response) {
//       console.error('Response data:', err.response.data);
//       console.error('Response status:', err.response.status);
//       console.error('Response headers:', err.response.headers);
//     }
//     error.value = err.response?.data || 
//                  err.message || 
//                  'Failed to add comment. Please try again later.';
//   } finally {
//     isSubmitting.value = false;
//   }
// };

// const deleteComment = async (commentId) => {
//   try {
//     const token = localStorage.getItem('session_token');
    
//     if (!token) {
//       throw new Error('No session token found');
//     }

//     await axios.delete(`http://localhost:8080/api/comments/${commentId}`, {
//       headers: { 
//         Authorization: `Bearer ${token}`,
//         'Content-Type': 'application/json'
//       }
//     });
    
//     comments.value = comments.value.filter(comment => comment.id !== commentId);
//   } catch (err) {
//     console.error('Error deleting comment:', err);
//     error.value = err.response?.data || 
//                  err.message || 
//                  'Failed to delete comment. Please try again later.';
//   }
// };

const fetchUserProfile = async () => {
  try {
    const token = localStorage.getItem('session_token');
    if (!token) return;
    const response = await axios.get('http://localhost:8080/api/profile', {
      headers: { Authorization: `Bearer ${token}` }
    });
    userProfile.value = response.data;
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

const addComment = async (postId) => {
  if (!newComment.value[postId].trim()) return;
  try {
    const token = localStorage.getItem('session_token');
    await axios.post('http://localhost:8080/api/groups/comments', {
      post_id: postId,
      content: newComment.value[postId]
    }, {
      headers: { Authorization: `Bearer ${token}` }
    });
    newComment.value[postId] = '';
    fetchPosts();
  } catch (err) {
    console.error('Failed to add comment:', err);
  }
};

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

// const fetchPosts = async () => {
//   isLoading.value = true;
//   error.value = null;
  
//   try {
//     const token = localStorage.getItem('session_token');
//     console.log('Fetching posts with token:', token);
    
//     if (!token) {
//       throw new Error('No session token found');
//     }

//     const response = await axios.get('http://localhost:8080/api/posts', {
//       headers: { 
//         Authorization: `Bearer ${token}`,
//         'Content-Type': 'application/json'
//       }
//     });
    
//     console.log('Posts response:', response.data);
//     posts.value = response.data;
//   } catch (err) {
//     console.error('Error fetching posts:', {
//       message: err.message,
//       response: err.response?.data,
//       status: err.response?.status
//     });
//     error.value = err.response?.data?.message || 
//                  err.message || 
//                  'Failed to load posts. Please try again later.';
//   } finally {
//     isLoading.value = false;
//   }
// };

onMounted(() => {
  fetchGroupDetails();
  fetchUserProfile();
  fetchPosts();
});

// const handlePostCreated = () => {
//   fetchPosts(); // Refresh posts after a new one is created
// };
</script>

<template>
    <p>heree</p>
    <div class="posts-list">
        <div v-for="post in posts" :key="post.id" class="post-item">
            <div class="post-container">
                <div class="flex item-center user-info">
                    <a :href="profileUrl">
                    <div class="left">
                        <div class="pf-pic">
                            <img :src="avatarUrl" class="avatar-pic" alt="pic">
                        </div>
                        <div class="user-info">
                            <h3>{{ post.nickname }}</h3>
                            <p class="smol-grey">6 mins ago</p>
                        </div>
                    </div>
                    </a>
                    <div class="dots">
                        <button>
                            <img :src="ThreeDot" class="three-dot">
                        </button>
                    </div>
                </div>
            <div class="post-content">
                <!-- <p @click="goToPost">{{ post.content }}</p>
                <Image 
                    v-if="post.image"
                    :src="`http://localhost:8080${post.image}`" 
                    alt="Post Image" 
                    imageClass="post-img-thumb" 
                    preview 
                    :imageStyle="{
                        width: '45vw',
                        height: '250px',
                        objectFit: 'cover',
                        borderRadius: '20px'
                    }"
                /> -->
                <!-- <Image 
                    v-if="post.gif"
                    :src="`http://localhost:8080${post.gif}`" 
                    alt="Post GIF" 
                    imageClass="post-img-thumb" 
                    preview 
                    :imageStyle="{
                        width: '45vw',
                        height: '250px',
                        objectFit: 'cover',
                        borderRadius: '20px'
                    }"
                /> -->
            </div>
        </div>
    </div>
</div>
        <!-- Comments section -->
        <div class="comments-section">
            <div class="chat-input-row">
              <img :src="userProfile?.avatar || '/default_avatar.jpg'" alt="User Avatar" class="chat-avatar" />
              <textarea
                ref="textareaRef"
                v-model="newComment[post.id]"
                placeholder="Write your comment..."
                :disabled="isSubmitting"
                @keyup.enter.exact.prevent="addComment"
                class="chat-auto-expanding-textarea"
              ></textarea>
              <button 
                @click="addComment(post.id)"
                :disabled="isSubmitting || !newComment.trim()"
                class="chat-send-btn"
              >
                <svg width="24" height="24" viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg"><path d="M2 21L23 12L2 3V10L17 12L2 14V21Z" fill="#666"/></svg>
              </button>
            </div>
            <div class="comments-list">
              <div v-for="comment in post.comments" :key="comment.id" class="comment-item">
                <img :src="comment.avatar || '/default_avatar.jpg'" alt="User Avatar" class="comment-avatar" />
                <div class="comment-bubble">
                  <div class="comment-header">
                    <span class="comment-author">{{ comment.nickname }}</span>
                    <!-- <span class="comment-time">{{ new Date(comment.created_at).toLocaleString() }}</span> -->
                    <!-- <button 
                      v-if="comment.user_id === post.user_id" 
                      @click="deleteComment(comment.id)"
                      class="delete-comment"
                    >
                      Delete
                    </button> -->
                  </div>
                  <div class="comment-content">{{ comment.content }}</div>
                </div>
              </div>
            </div>
          </div>
<!-- post -->
    <div class="posts-list">
        <div v-for="post in posts" :key="post.id" class="post-item">
            <p><strong>{{ post.nickname }}</strong>: {{ post.content }}</p>
            <!-- Comments -->
            <div class="comments">
            <h4>Comments</h4>
            <ul>
                <li v-for="comment in post.comments" :key="comment.id">
                <strong>{{ comment.nickname }}</strong>: {{ comment.content }}
                </li>
            </ul>
            <input v-model="newComment[post.id]" placeholder="Write a comment..." class="input" />
            <button @click="addComment(post.id)" class="btn-small">Comment</button>
            </div>
        </div>
    </div>
</template>

<style scoped>
.Group-post-container{
    background-color: #fff;
    border-radius: 20px;
    padding: 25px;
    min-width: 300px;
    width: 50vw;
    display: flex;
    box-shadow: #0000001a 0 4px 12px;
    flex-direction: row;
}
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
  width: 80vw;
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

.feed{
  margin-top: 20px;
}

.comments-section {
  width: 50vw;
  /* max-width: 600px; */
  margin-top: -10px;
  background: white;
  border-radius: 8px;
  padding: 20px;
}

.comment-input {
  display: flex;
  flex-direction: column;
  gap: 10px;
  margin-bottom: 20px;
}

.comment-input textarea {
  width: 100%;
  min-height: 80px;
  padding: 10px;
  border: 1px solid #e0e0e0;
  border-radius: 4px;
  resize: vertical;
}

.comment-submit {
  align-self: flex-end;
  padding: 8px 16px;
  background-color: #4CAF50;
  color: white;
  border: none;
  border-radius: 4px;
  cursor: pointer;
}

.comment-submit:disabled {
  background-color: #cccccc;
  cursor: not-allowed;
}

.comments-list {
  display: flex;
  flex-direction: column;
  gap: 15px;
}

.comment-item {
  display: flex;
  align-items: flex-start;
  margin-bottom: 5px;
  width: 100%;
  /* max-width: 600px; */
}

.comment-avatar {
  width: 38px;
  height: 38px;
  border-radius: 50%;
  object-fit: cover;
  margin-right: 12px;
  margin-top: 2px;
}

.comment-bubble {
  /* background: #f3f3f3; */
  border-radius: 18px;
  /* padding: 12px 18px; */
  word-break: break-word;
  white-space: pre-wrap;
  font-size: 1rem;
  line-height: 1.5;
  max-width: 90%;
  min-width: 0;
  flex: 1;
  box-sizing: border-box;
  display: flex;
  flex-direction: column;
}

.comment-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 5px;
  font-size: 0.8rem;
}

.comment-author {
  font-weight: bold;
  color: #333;
}

.comment-time {
  color: #666;
  font-size: 0.9em;
}

.delete-comment {
  color: #ff4444;
  background: none;
  border: none;
  cursor: pointer;
  font-size: 0.9em;
}

.comment-content {
  color: #333;
  line-height: 1.4;
  width: 100%;
  margin-top: -8px;
}

.chat-input-row {
  display: flex;
  align-items: center;
  gap: 12px;
  background: #fff;
  border-radius: 20px;
  /* padding: 12px 20px; */
  margin-bottom: 30px;
  box-shadow: 0 1px 4px rgba(0,0,0,0.03);
}
.chat-avatar {
  width: 40px;
  height: 40px;
  border-radius: 50%;
  object-fit: cover;
}
.chat-auto-expanding-textarea {
  flex: 1;
  min-height: 40px;
  max-height: 120px;
  border: none;
  background: #f3f3f3;
  border-radius: 10px;
  padding: 10px 16px;
  font-size: 1rem;
  resize: none;
  outline: none;
  transition: border-color 0.2s;
  font-family: sora;
  font-size: 0.9rem;
  padding-top: 30px;
  border: none;
  outline: none;
}
.chat-auto-expanding-textarea:focus {
  border: none;
  background: #fff;
}
.chat-send-btn {
  background: #f3f3f3;
  border: none;
  border-radius: 50%;
  width: 40px;
  height: 40px;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: background 0.2s;
}
.chat-send-btn:disabled {
  background: #e0e0e0;
  cursor: not-allowed;
}
.group-details-container { 
  width: 100vw !important; 
  margin: 2rem auto !important; 
  padding: 2rem !important; 
  padding-top: 60px !important;
  position: absolute !important;
}

.group-header { 
    display: flex; 
    /* gap: 1.5rem;  */
    /* align-items: center;  */
    margin-bottom: 2rem; 
    flex-direction: column;
    align-items: flex-start;
    gap: 10px;
    background-color: white;
    padding: 20px;
    border-radius: 20px;
    width: 52vw;
}
.group-image { 
    width: 90px; 
    height: 90px; 
    object-fit: cover; 
    border-radius: 25px; 
    /* border: 1px solid #ccc;  */
    box-shadow: rgba(50, 50, 93, 0.25) 0px 6px 12px -2px, rgba(0, 0, 0, 0.3) 0px 3px 7px -3px;
}
.group-members h3 {
     margin-bottom: 1rem; 
}

.second-row{
    display: flex;
    align-items: center;
    justify-content: space-between;
    width: 95%;
}

.second-row h2{
    font-size: 1.5rem;
}

.third-row p{
    font-size: 0.8rem;
    line-height: 1rem;
    opacity: 0.4;
    width: 100%;
}

ul { 
    list-style: none; 
    padding: 0; 
}

li { 
    padding: 0.5rem 0; 
    border-bottom: 1px solid #ddd; 
}

.access-denied { 
    text-align: center; 
    padding: 2rem; color: red; 
    background: #ffe6e6; 
    border-radius: 10px; 
    border: 1px solid #f5c2c2; 
}

.loading { 
    text-align: center; 
    font-size: 18px; 
    color: #555; 
}
.group-actions { 
    margin-top: 2rem; 
}
.input { 
    width: 100%; 
    margin: 10px 0; 
    padding: 10px;
    border: 1px solid #ccc; 
    border-radius: 8px; 
}
.btn { 
    padding: 10px 20px; 
    background-color: #4CAF50; 
    color: white; 
    border: none; 
    border-radius: 8px; 
    cursor: pointer; 
}
.btn-small { 
    padding: 5px 10px; 
    margin: 5px; 
    background-color: #008CBA; 
    color: white; 
    border: none; 
    border-radius: 8px; 
    cursor: pointer; 
}
.post-item, .event-item { 
    background: #f9f9f9; 
    padding: 1rem; 
    margin-top: 1rem; 
    border-radius: 10px; 
}
.comments {
     margin-top: 1rem; 
}
</style>
