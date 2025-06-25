<script setup>
import { ref, onMounted } from 'vue';
import { useRoute } from 'vue-router';
import { useRouter } from 'vue-router';
import axios from 'axios';
import MenuComponent from '@/components/MenuComponent.vue';
import ProfileWidget from './ProfileWidget.vue';
import PostComponent from './PostComponent.vue';
import { FileUpload } from 'primevue';
import uploadImageIcon from '@/assets/upload-image-icon.png';

const route = useRoute();
const router = useRouter();
const goToProfile = (nickname) => {
  router.push({ path: `/profile/${nickname}` });
};
const post = ref(null);
const comments = ref([]);
const newComment = ref('');
const isLoading = ref(false);
const error = ref(null);
const isSubmitting = ref(false);
const userProfile = ref(null);
const selectedImage = ref(null);
const selectedGif = ref(null);
const uploadIcon = ref(uploadImageIcon);

const fetchPost = async () => {
  isLoading.value = true;
  error.value = null;
  
  try {
    const token = localStorage.getItem('session_token');
    const postId = route.params.id;
    
    if (!token) {
      throw new Error('No session token found');
    }

    const response = await axios.get(`http://localhost:8080/api/posts/${postId}`, {
      headers: { 
        Authorization: `Bearer ${token}`,
        'Content-Type': 'application/json'
      }
    });
    
    post.value = response.data;
    await fetchComments();
  } catch (err) {
    console.error('Error fetching post:', err);
    error.value = err.response?.data || 
                 err.message || 
                 'Failed to load post. Please try again later.';
  } finally {
    isLoading.value = false;
  }
};

const fetchComments = async () => {
  try {
    const token = localStorage.getItem('session_token');
    const postId = route.params.id;
    
    if (!token) {
      throw new Error('No session token found');
    }

    const response = await axios.get(`http://localhost:8080/api/comments?post_id=${postId}`, {
      headers: { 
        Authorization: `Bearer ${token}`,
        'Content-Type': 'application/json'
      }
    });
    
    comments.value = response.data;
  } catch (err) {
    console.error('Error fetching comments:', err);
    error.value = err.response?.data || 
                 err.message || 
                 'Failed to load comments. Please try again later.';
  }
};

const onImageSelect = (event) => {
  selectedImage.value = event.files[0];
};

const onGifSelect = (event) => {
  selectedGif.value = event.files[0];
};

const addComment = async () => {
  if (!newComment.value.trim() && !selectedImage.value && !selectedGif.value) return;
  isSubmitting.value = true;
  try {
    const token = localStorage.getItem('session_token');
    const postId = route.params.id;
    if (!token) throw new Error('No session token found');
    const numericPostId = parseInt(postId, 10);
    if (isNaN(numericPostId)) throw new Error('Invalid post ID');
    let response;
    if (selectedImage.value || selectedGif.value) {
      const formData = new FormData();
      formData.append('post_id', numericPostId);
      formData.append('content', newComment.value.trim());
      if (selectedImage.value) formData.append('img', selectedImage.value);
      if (selectedGif.value) formData.append('gif', selectedGif.value);
      response = await axios.post('http://localhost:8080/api/comments', formData, {
        headers: {
          Authorization: `Bearer ${token}`,
          'Content-Type': 'multipart/form-data',
        },
      });
    } else {
      response = await axios.post('http://localhost:8080/api/comments', {
        post_id: numericPostId,
        content: newComment.value.trim(),
      }, {
        headers: {
          Authorization: `Bearer ${token}`,
          'Content-Type': 'application/json',
        },
      });
    }
    if (response.data) {
      if (!Array.isArray(comments.value)) comments.value = [];
      comments.value.push(response.data);
      newComment.value = '';
      selectedImage.value = null;
      selectedGif.value = null;
      await fetchComments();
    }
  } catch (err) {
    console.error('Error adding comment:', err);
    error.value = err.response?.data || err.message || 'Failed to add comment. Please try again later.';
  } finally {
    isSubmitting.value = false;
  }
};

const deleteComment = async (commentId) => {
  try {
    const token = localStorage.getItem('session_token');
    
    if (!token) {
      throw new Error('No session token found');
    }

    await axios.delete(`http://localhost:8080/api/comments/${commentId}`, {
      headers: { 
        Authorization: `Bearer ${token}`,
        'Content-Type': 'application/json'
      }
    });
    
    comments.value = comments.value.filter(comment => comment.id !== commentId);
  } catch (err) {
    console.error('Error deleting comment:', err);
    error.value = err.response?.data || 
                 err.message || 
                 'Failed to delete comment. Please try again later.';
  }
};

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

onMounted(() => {
  fetchUserProfile();
  fetchPost();
});
</script>

<template>
  <MenuComponent />
  <div class="page-content">
    <div class="flex dashboard-grid">
      <div class="left comment-left-side">
        <ProfileWidget />
      </div>
      <div class="center comment-page-feed">
        <!-- Loading state -->
        <div v-if="isLoading && !post" class="loading-state">
          Loading post...
        </div>
        
        <!-- Error state -->
        <div v-if="error" class="error-state">
          {{ error }}
        </div>

        <!-- Post display -->
        <div class="feed">
          <PostComponent 
            v-if="post" 
            :post="post" 
            :show-comments="true" 
          />
          
          <!-- Comments section -->
          <div v-if="post" class="comments-section">
            <div class="chat-input-row">
              <img :src="userProfile?.avatar || '/default_avatar.jpg'" alt="User Avatar" class="chat-avatar" />
              <textarea
                ref="textareaRef"
                v-model="newComment"
                placeholder="Write your comment..."
                :disabled="isSubmitting"
                @keyup.enter.exact.prevent="addComment"
                class="chat-auto-expanding-textarea"
              ></textarea>
              <FileUpload mode="basic" @select="onImageSelect" customUpload auto accept="image/*" class="custom-file-upload ImageField" chooseLabel="Image" :showIcon="false"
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
              <FileUpload mode="basic" @select="onGifSelect" customUpload auto accept="image/gif" class="custom-file-upload ImageField" chooseLabel="GIF" :showIcon="false"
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
              <button 
                @click="addComment" 
                :disabled="isSubmitting || !newComment.trim()"
                class="chat-send-btn"
              >
                <svg width="24" height="24" viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg"><path d="M2 21L23 12L2 3V10L17 12L2 14V21Z" fill="#666"/></svg>
              </button>
            </div>
            <div class="comments-list">
              <div v-for="comment in comments" :key="comment.id" class="comment-item"  @click="goToProfile(comment.nickname)">
                <img :src="comment.avatar || '/default_avatar.jpg'" alt="User Avatar" class="comment-avatar" />
                <div class="comment-bubble">
                  <div class="comment-header">
                    <span class="comment-author">{{ comment.nickname }}</span>
                    <span class="comment-time">{{ new Date(comment.created_at).toLocaleString() }}</span>
                    <!-- <button 
                      v-if="comment.user_id === post.user_id" 
                      @click="deleteComment(comment.id)"
                      class="delete-comment"
                    >
                      Delete
                    </button> -->
                  </div>
                  <div class="comment-content">{{ comment.content }}</div>
                  <div v-if="comment.img">
                    <img :src="`http://localhost:8080${comment.img}`" alt="Comment Image" style="max-width: 200px; max-height: 200px; border-radius: 10px; margin-top: 8px;" />
                  </div>
                  <div v-if="comment.gif">
                    <img :src="`http://localhost:8080${comment.gif}`" alt="Comment GIF" style="max-width: 200px; max-height: 200px; border-radius: 10px; margin-top: 8px;" />
                  </div>
                </div>
              </div>
            </div>
          </div>
          
          <!-- Empty state -->
          <div v-if="!isLoading && !post && !error" class="empty-state">
            Post not found
          </div>
        </div>
      </div>
      <div class="right">
        <!-- Right sidebar content -->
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

</style>
