<script setup>
import { ref, onMounted } from 'vue';
import { useRoute } from 'vue-router';
import { useRouter } from 'vue-router';
import axios from 'axios';
import ThreeDot from '@/assets/three-dots-vertical.svg'
import Image from 'primevue/image';
import { FileUpload } from 'primevue';
import uploadImageIcon from '@/assets/upload-image-icon.png';

const route = useRoute();
const router = useRouter();
const goToProfile = (nickname) => {
  router.push({ path: `/profile/${nickname}` });
};
const groupId = parseInt(route.params.id);
const group = ref(null);
const members = ref([]);
const accessDenied = ref(false);
import SendIcon from '@/assets/send.png';

const newPost = ref('');
const posts = ref([]);
const newComment = ref({});
const events = ref([]);
import UserPlaceholderImg from '@/assets/user18_avatar.jpg';

const selectedImage = ref({});
const selectedGif = ref({});
const uploadIcon = ref(uploadImageIcon);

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
    
    // Ensure we have posts data
    const postsData = res.data?.posts || [];
    
    posts.value = postsData.map(post => ({
      ...post,
      // Format avatar URL if exists (empty string will fall back to placeholder)
      avatar: post.avatar 
        ? `http://localhost:8080${post.avatar}`
        : UserPlaceholderImg,
      // Process comments avatars
      comments: (post.comments || []).map(comment => ({
        ...comment,
        avatar: comment.avatar 
          ? `http://localhost:8080${comment.avatar}`
          : UserPlaceholderImg
      }))
    }));
    
    // Initialize comments
    posts.value.forEach(post => {
      newComment.value[post.id] = '';
    });
  } catch (err) {
    console.error('Failed to fetch posts:', err);
    posts.value = []; // Set to empty array on error
  }
};

const onImageSelect = (event, postId) => {
  selectedImage.value[postId] = event.files[0];
};

const onGifSelect = (event, postId) => {
  selectedGif.value[postId] = event.files[0];
};

const addComment = async (postId) => {
  if (!newComment.value[postId].trim() && !selectedImage.value[postId] && !selectedGif.value[postId]) return;
  try {
    const token = localStorage.getItem('session_token');
    let response;
    if (selectedImage.value[postId] || selectedGif.value[postId]) {
      const formData = new FormData();
      formData.append('post_id', postId);
      formData.append('content', newComment.value[postId].trim());
      if (selectedImage.value[postId]) formData.append('img', selectedImage.value[postId]);
      if (selectedGif.value[postId]) formData.append('gif', selectedGif.value[postId]);
      response = await axios.post('http://localhost:8080/api/groups/comments', formData, {
        headers: {
          Authorization: `Bearer ${token}`,
          'Content-Type': 'multipart/form-data',
        },
      });
    } else {
      response = await axios.post('http://localhost:8080/api/groups/comments', {
        post_id: postId,
        content: newComment.value[postId].trim(),
      }, {
        headers: { Authorization: `Bearer ${token}` },
      });
    }
    newComment.value[postId] = '';
    selectedImage.value[postId] = null;
    selectedGif.value[postId] = null;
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

onMounted(() => {
  fetchGroupDetails();
});

const formatDate = (dateString) => {
  const date = new Date(dateString);
  return date.toLocaleString(); // or use a library like date-fns for better formatting
};

const formatTime = (timestamp) => {
  if (!timestamp) return '';
  const date = new Date(timestamp);
  const now = new Date();
  const yesterday = new Date(now);
  yesterday.setDate(yesterday.getDate() - 1);
  
  // Format the time
  const timeStr = date.toLocaleTimeString([], {hour: '2-digit', minute:'2-digit'});
  
  // Check if it's today, yesterday, or another date
  if (date.toDateString() === now.toDateString()) {
    return `Today at ${timeStr}`;
  } else if (date.toDateString() === yesterday.toDateString()) {
    return `Yesterday at ${timeStr}`;
  } else {
    return `${date.toLocaleDateString()} at ${timeStr}`;
  }
};

const formatRelativeTime = (timestamp) => {
  if (!timestamp) return '';
  const date = new Date(timestamp);
  const now = new Date();
  const diffInSeconds = Math.floor((now - date) / 1000);
  
  if (diffInSeconds < 60) {
    return 'just now';
  } else if (diffInSeconds < 3600) {
    const minutes = Math.floor(diffInSeconds / 60);
    return `${minutes} ${minutes === 1 ? 'min' : 'mins'} ago`;
  } else if (diffInSeconds < 86400) {
    const hours = Math.floor(diffInSeconds / 3600);
    return `${hours} ${hours === 1 ? 'hour' : 'hours'} ago`;
  } else if (diffInSeconds < 604800) {
    const days = Math.floor(diffInSeconds / 86400);
    return `${days} ${days === 1 ? 'day' : 'days'} ago`;
  } else {
    return date.toLocaleDateString();
  }
};

const goBack = () => {
  router.go(-1);
};

// const handlePostCreated = () => {
//   fetchPosts(); 
// };

</script>

<template>
    <div class="posts-list">
        <div class="back-button" @click="goBack">
            ← Back
        </div>
        <div v-for="post in posts" :key="post.id" class="post-container">
                <div class="flex item-center user-info">
                    <div class="left"  @click="goToProfile(post.nickname)">
                        <div class="pf-pic">
                            <img :src="post.avatar" class="avatar-pic" alt="pic">
                        </div>
                        <div class="user-info">
                            <h3>{{ post.nickname }}</h3>
                            <p class="smol-grey">{{ formatRelativeTime(post.created_at) }}</p>
                        </div>
                    </div>
                    <div class="dots">
                        <button>
                            <img :src="ThreeDot" class="three-dot">
                        </button>
                    </div>
                </div>
                <div class="post-content">
                    <p>{{ post.content }}</p>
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
                    />
                    <br>
                    <Image 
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
                    />
                    <div class="add-comment">
                        <input v-model="newComment[post.id]" placeholder="Write a comment..." class="input" />
                        <FileUpload mode="basic" @select="e => onImageSelect(e, post.id)" customUpload auto accept="image/*" class="custom-file-upload ImageField" chooseLabel="Image" :showIcon="false"
                          :style="{
                            backgroundImage: `url(${uploadIcon})`,
                            backgroundSize: '23px',
                            backgroundPosition: 'center left',
                            backgroundRepeat: 'no-repeat',
                            width: '100%',
                            height: '40px',
                            backgroundColor: 'transparent',
                            paddingLeft: '35px !important',
                            fontSize: '17px',
                            color: '#585858',
                            border: 'none'
                          }"
                        />
                        <FileUpload mode="basic" @select="e => onGifSelect(e, post.id)" customUpload auto accept="image/gif" class="custom-file-upload ImageField" chooseLabel="GIF" :showIcon="false"
                          :style="{
                            backgroundImage: `url(${uploadIcon})`,
                            backgroundSize: '23px',
                            backgroundPosition: 'center left',
                            backgroundRepeat: 'no-repeat',
                            width: '100%',
                            height: '40px',
                            backgroundColor: 'transparent',
                            paddingLeft: '35px !important',
                            fontSize: '17px',
                            color: '#585858',
                            border: 'none'
                          }"
                        />
                        <button @click="addComment(post.id)" class="btn-small">
                            <img :src="SendIcon" alt="Send" class="send-icon" />
                        </button>
                    </div>
                    <div class="comment-list">
                        <ul>
                            <li v-for="comment in post.comments" :key="comment.id" @click="goToProfile(comment.nickname)">
                                <div class="comment-header">
                                    <h4><strong>{{ comment.nickname }}</strong></h4>
                                    <span class="comment-time">{{ formatTime(comment.created_at) }}</span>
                                </div>
                                <h5>{{ comment.content }}</h5>
                                <div v-if="comment.img">
                                  <img :src="`http://localhost:8080${comment.img}`" alt="Comment Image" style="max-width: 200px; max-height: 200px; border-radius: 10px; margin-top: 8px;" />
                                </div>
                                <div v-if="comment.gif">
                                  <img :src="`http://localhost:8080${comment.gif}`" alt="Comment GIF" style="max-width: 200px; max-height: 200px; border-radius: 10px; margin-top: 8px;" />
                                </div>
                            </li>
                        </ul>
                    </div>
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
  align-items: center;
  justify-content: space-between;
  margin-bottom: 5px;
}

.comment-author {
  font-weight: bold;
  color: #333;
}

.comment-time {
  font-size: 0.8em;
  color: #666;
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
  align-items: center;
  justify-content: space-between;
  margin-bottom: 5px;
}

.comment-author {
  font-weight: bold;
  color: #333;
}

.comment-time {
  font-size: 0.8em;
  color: #666;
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

.post-container{
        width: 50vw;
        background-color: white;
        border-radius: 20px;
        padding: 25px;
        margin-bottom: 20px;
    }
    .post-container .user-info{
        display: flex;
        justify-content: space-between;
        align-items: center;
    }
    /* .post-container .user-info .left{
        display: flex;
        align-items: center;
    } */
    .post-container .user-info .left{
        display: flex;
        align-items: center;
        flex-direction: row;
        transform: scale(0.8);
        margin-left: -20px;
    }
    .post-container .user-info .left .user-info{
        margin-left: 10px;
        margin-top: -10px;
        display: flex;
        flex-direction: column;
        align-items: flex-start;
    }
    .post-container .user-info .left .user-info h3{
        font-size: 1.2rem;
        font-weight: bold;
    }
    .post-container .user-info .left .user-info .smol-grey{
        margin-top: -7px;
    }
    .dots button{
        width: 35px;
        height: 35px;
        background: transparent;
        cursor: pointer;
        box-shadow: none;
        border: none;
        display: flex;
        align-items: center;
        justify-content: center;
        transition: all 0.3s ease;
        border-radius: 6px;
    }
    .dots button:hover{
        background-color: #eef1f4;
    }
    .dots button img{
        width: 25px;
        height: auto;
    }
    .pf-pic .avatar-pic{
        width: 60px;
        height: 60px;
        border-radius: 40px;
        background-size: cover;
        background-position: center;
        object-fit: cover;
    }
    .post-content p{
        /* margin-top: 20px;
        margin-bottom: 20px; */
        font-size: 1.4rem;
        margin-left: 70px;
    }
    .post-content .p-image{
        width: 45vw !important;
        border-radius: 20px !important;
        height: 250px;
        object-fit: cover;
    }

    .p-image-preview img{
        width: 45vw !important;
        height: 250px !important;
        object-fit: cover !important;
        border-radius: 20px !important;
    }
    .post-img-thumb {
        width: 45vw !important;
        height: 250px !important;
        object-fit: cover !important;
        border-radius: 20px !important;
    }
    .post-content .p-image button{
        width: 45vw;
        border-radius: 20px;
        height: 250px;
        object-fit: cover;
    }

    .post-interactions{
        display: flex;
        align-items: center;
        justify-content: space-between;
        width: 45vw;
    }
    .post-interactions .left{
        display: flex;
        align-items: center;
        justify-content: space-between;
        width: 13vw;
    }
    .post-interactions .left .stat{
        display: flex;
        align-items: center;
        cursor: pointer;
    }
    .post-interactions .left .stat h5{
        font-size: 1rem;
        font-weight: bold;
        margin-left: 8px;
        margin-right: 30px;
    }
    /* .post-interactions .left .stat img{
        width: 20px;
        height: 20px;
    } */
    
    .right svg{
        width: 30px;
        cursor: pointer;
    }
    a{
        text-decoration: none;
        color: black;
    }
    .comment-box{
        display: flex;
        align-items: center;
        justify-content: space-between;
        width: 95%;
        margin-top: 40px;
    }
    .comment-box .profile-avatar{
        width: 50px;
        height: 50px;
    }
    .comment-box .auto-expanding-textarea{
        background-color: #eef1f4 !important;
        color: grey !important;
        border-radius: 40px;
        border: none;
        width: 84%;
        height: 45px;
        padding-left: 25px;
    }
    .comment-box .p-inputtext{
        background-color: #eef1f4 !important;
        color: grey !important;
        border-radius: 40px;
        border: none;
        width: 84%;
        height: 45px;
        padding-left: 25px;
    }
    .comment-box button{
        width: 40px;
        height: 40px;
        border-radius: 30px;
    }
    .comment-box button img{
        width: 20px;
        height: auto;
    }
    .p-button{
  border-radius: 40px;
  width: 40px;
  height: 40px;
}

.p-button img{
  width: 15px;
  height: auto;
  margin-left: 3px;
}
.send-icon {
  width: 15px; /* Adjust the size as needed */
  height: auto;
}

.input {
    width: 100%;
    margin: 10px 0;
    padding: 10px;
    border: 1px solid #ccc;
    border-radius: 8px;
    outline: none;
    border: none;
    background-color: white;
    padding-left: 9%;
    font-family: 'Inter';
    color: #555 !important;
    font-size: 1rem;
    margin-top: 20px;
}

.btn-small {
    padding: 5px 10px;
    margin: 5px;
    background-color: grey;
    color: #fff;
    border: none;
    border-radius: 30px;
    cursor: pointer;
    width: 40px;
    height: 40px;
    display: flex;
    align-items: center;
    justify-content: center;
    padding-left: 13px;
}

.add-comment{
    display: flex;
    align-items: center;
    justify-content: center;
}

.comment-list ul li{
    margin-left: 70px;
    background-color: #f8f8f8;
    border-radius: 20px;
    padding-left: 20px;
    margin-bottom: 10px;
    border-bottom: none;
}

.comment-list ul li h4{
    font-weight: bold;
}

.comment-list ul li p{
    font-size: 1rem;
    margin-top: -30px;
    margin-left: 0;
}

.back-button {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 10px;
    margin-bottom: 20px;
    cursor: pointer;
    width: fit-content;
    color: #666;
    transition: color 0.3s ease;
}

.back-button:hover {
    color: #333;
}

.back-button i {
    font-size: 1.2rem;
}

.back-button span {
    font-size: 1rem;
}

</style>
