<script setup>
import { ref, onMounted } from 'vue';
import axios from 'axios';
import { useRoute } from 'vue-router';
import { FileUpload } from 'primevue';
import Textarea from 'primevue/textarea';
import uploadImageIcon from '@/assets/upload-image-icon.png';
// import PublicIcon from '@/assets/publiC-icon.png';
import Button from 'primevue/button';
import SendIcon from '@/assets/send.png';

// User profile data
const route = useRoute();
const userProfile = ref(null);
const avatarUrl = ref(''); // To store the avatar image URL
// const selectedImage = ref(null);
// const selectedGif = ref(null);
const postError = ref(''); // To store form error messages
const isLoading = ref(false);
const uploadIcon = ref(uploadImageIcon);
const newPost = ref('');
const newComment = ref({});
const groupId = parseInt(route.params.id);
const posts = ref([]);
const events = ref([]);
const group = ref(null);
const members = ref([]);
const accessDenied = ref(false);

const selectedImage = ref(null);
const selectedGif = ref(null);

// const publicIcon = ref(PublicIcon);

// Initialize component
onMounted(async () => {
  await fetchProfile()
})

const fetchProfile = async () => {
  const token = localStorage.getItem('session_token');
  try {
    const response = await axios.get('http://localhost:8080/api/profile/me', {
      headers: { Authorization: `Bearer ${token}` }
    });
    
    userProfile.value = {
      id: response.data.id,
      email: response.data.email,
      first_name: response.data.first_name || '',
      last_name: response.data.last_name || '',
      nickname: response.data.nickname || '',
      avatar: response.data.avatar || 'default_avatar.jpg'
    };
    
    avatarUrl.value = userProfile.value.avatar.startsWith('http') 
      ? userProfile.value.avatar 
      : `http://localhost:8080${userProfile.value.avatar}`;
    
  } catch (error) {
    console.error('Profile error:', error);
    userProfile.value = {
      id: 0,
      first_name: "Guest",
      last_name: "User",
      nickname: "guest",
      avatar: "default_avatar.jpg"
    };
    avatarUrl.value = 'http://localhost:8080/backend/pkg/db/Img/Avatars/default_avatar.jpg';
  }
};

const createPost = async () => {
  if (!newPost.value.trim()) {
    postError.value = 'Post content cannot be empty';
    return;
  }
  
  isLoading.value = true;
  postError.value = '';
  
  try {
    const token = localStorage.getItem('session_token');
    const formData = new FormData();
    
    formData.append('group_id', groupId);
    formData.append('content', newPost.value);
    
    if (selectedImage.value) {
      formData.append('image', selectedImage.value);
    }
    
    if (selectedGif.value) {
      formData.append('gif', selectedGif.value);
    }
    
    await axios.post(
      'http://localhost:8080/api/groups/posts/create', 
      formData, 
      {
        headers: { 
          Authorization: `Bearer ${token}`,
          'Content-Type': 'multipart/form-data'
        }
      }
    );
    
    // Clear form and files
    newPost.value = '';
    selectedImage.value = null;
    selectedGif.value = null;
    
    // Force page reload
    window.location.reload();
    
  } catch (error) {
    console.error('Failed to create post:', error);
    postError.value = error.response?.data || 'Failed to create post. Please try again.';
  } finally {
    isLoading.value = false;
  }
};

const onImageSelect = (event) => {
  const file = event.files[0];
  if (file) {
    if (file.size > 5 * 1024 * 1024) { // 5MB limit
      postError.value = 'Image size should be less than 5MB';
      return;
    }
    selectedImage.value = file;
  }
};

const onGifSelect = (event) => {
  const file = event.files[0];
  if (file) {
    if (file.size > 5 * 1024 * 1024) { // 5MB limit
      postError.value = 'GIF size should be less than 5MB';
      return;
    }
    selectedGif.value = file;
  }
};

// const fetchGroupDetails = async () => {
//   try {
//     const token = localStorage.getItem('session_token');
//     const res = await axios.get(`http://localhost:8080/api/groups/${groupId}`, {
//       headers: { Authorization: `Bearer ${token}` }
//     });

//     group.value = res.data.group;
//     members.value = res.data.members;
//     fetchPosts();
//     fetchEvents();
//   } catch (err) {
//     if (err.response?.status === 403) {
//       accessDenied.value = true;
//     } else {
//       console.error('Failed to fetch group details:', err);
//     }
//   }
// };

const fetchGroupDetails = async () => {
  try {
    const token = localStorage.getItem('session_token');
    const response = await axios.get(`http://localhost:8080/api/groups/${groupId}`, {
      headers: { Authorization: `Bearer ${token}` }
    });

    group.value = response.data.group;
    members.value = response.data.members;
    await Promise.all([fetchPosts(), fetchEvents()]);
  } catch (error) {
    if (error.response?.status === 403) {
      accessDenied.value = true;
    }
    console.error('Failed to fetch group details:', error);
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

onMounted(async () => {
  await fetchProfile();
  await fetchGroupDetails();
});

// const onImageSelect = (event) => {
//   selectedImage.value = event.files[0]
// }

// const onGifSelect = (event) => {
//   selectedGif.value = event.files[0]
// }

</script>
<template>
    <!-- <div class="create-post">
        <h3>Create a Post</h3>
        <textarea v-model="newPost" placeholder="What's on your mind?" class="input"></textarea>
        <button @click="createPost" class="btn">Post</button>
    </div> -->
  <div class="Group-post-container">
      <div class="user-avatar">
          <img :src="avatarUrl" alt="User Avatar" class="profile-avatar" />
      </div>
      <div class="create-post">
      <Textarea v-model="newPost" autoResize rows="2" placeholder="What's on your mind?" class="auto-expanding-textarea" />
      <div class="flex items-center form-mid-opt">
        <div class="items-center">
          <FileUpload mode="basic" @select="onImageSelect" customUpload auto accept="image/*" class="custom-file-upload ImageField" chooseLabel="Image" :showIcon="false"
            :style="{
              backgroundImage: `url(${uploadIcon})`,
              backgroundSize: '23px',
              backgroundPosition: 'center left',
              backgroundRepeat: 'no-repeat',
              width: '100%',
              height: '60px',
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
              height: '60px',
              backgroundColor: 'transparent',
              paddingLeft: '35px !important',
              fontSize: '17px',
              color: '#585858',
              border: 'none'
              }"
              
            />
        </div>

        <!-- <Button @click="createPost" :disabled="isLoading">
          <img :src="SendIcon" alt="Send" class="send-icon" />
        </Button>        -->

        <Button 
          @click="createPost"
          :disabled="isLoading || !newPost.trim()"
          class="send-button"
        >
          <img :src="SendIcon" alt="Send" class="send-icon" />
          <span v-if="isLoading">Posting...</span>
        </Button>
        
      </div>
        <div v-if="postError" class="text-red-500 text-sm">
          {{ postError }}
        </div>
    </div>
  </div>
  <br>
  <div class="line"></div>
  <br>
</template>

<style scoped>
/* Target all SVG icons and PrimeVue icons */

.line{
    width: 50vw;
    height: 1.5px;
    background-color: #e0e0e0;
}
.Group-post-container{
    background-color: #fff;
    border-radius: 20px;
    padding: 25px 25px 25px;
    min-width: 300px;
    width: 50vw;
    box-shadow: rgba(0, 0, 0, 0.1) 0px 4px 12px;
    display: flex;
    flex-direction: row;
}
:deep(.ImageField .p-button-icon),
:deep(.ImageField.p-button-icon-left),
:deep(.ImageField.p-icon),
:deep(.ImageField svg),
:deep(.ImageField.p-fileupload-basic .p-button svg),
:deep(.ImageField.p-fileupload-basic .p-button .p-button-icon) {
    display: none !important;
}

:deep(.p-fileupload.ImageField) .p-button-icon {
    display: none !important;
}

:deep(.ImageField.p-button) {
    padding: 0 !important;
}

.flex .user-avatar img {
    width: 50px;
    height: 50px;
    margin-right: 15px;
}
.create-post{
  width: 90%;
}
.create-post .items-center {
    display: flex;
    /* justify-content: space-between; */
    justify-content: space-between;
    margin-left: 10px;
    margin-top: 20px;
    gap: 20px;
}
.error {
    color: red;
    margin-top: 10px;
}

.create-post .p-inputtext-lg {
  border-radius: 30px;
    background-color: #F3F3F3;
    border: none;
    font-size: 0.9rem;
    padding: 15px 25px;
    width: 100%;
}

.create-post .p-textarea {
  border-radius: 30px;
    background-color: #F3F3F3;
    border: none;
    font-size: 0.9rem;
    padding: 15px 25px;
    width: 100%;
}

.auto-expanding-textarea {
  border-radius: 30px;
  background-color: #F3F3F3;
  border: none;
  font-size: 0.9rem;
  padding: 15px 25px;
  width: 100%;
  height: 45px; /* Set the initial height to 45px */
  min-height: 45px; /* Ensure it doesn't shrink below 45px */
  resize: none; /* Prevent manual resizing */
}

.create-post .p-fileupload-basic .p-button{
  background-color: transparent;
    color: black;
    border: none;
}

.create-post .p-button .p-button-label{
  padding-left: 23px;
    font-size: 17px;
    color: #585858;
}

.custom-file-upload .p-button{
  background-color: transparent;
    border: none;
    padding: 0;
    position: relative;
    width: 50px;
    height: 50px;
    display: flex;
    align-items: center;
    justify-content: center;
}

.custom-file-upload .p-button::before {
  content: '';
    background-image: url('@/assets/upload-image-icon.png'); /* Path to your image */
    background-size: contain;
    background-repeat: no-repeat;
    width: 100%;
    height: 100%;
    position: absolute;
    top: 0;
    left: 0;
}

.custom-file-upload .p-button:hover::before {
    filter: brightness(1.1); /* Optional hover effect */
}

.profile-avatar {
    width: 150px;
    height: 150px;
    border-radius: 50%;
    object-fit: cover;
}

.shadow-md {
    margin-top: 10px;
}

.error {
    color: red;
    margin-top: 10px;
}

.SelectField{
  width: 218px;
  margin-left: 20px;
}
.p-select-label {
  padding-left: 2px;
}

/* Add transition styles */
.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.3s ease;
}

.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}

/* Add specific styling for the followers multiselect */
.followers-multiselect {
  margin-top: 0 !important;
  margin-bottom: 0 !important;
}

/* Adjust the flex container to handle the dynamic content better */
.create-post .items-center {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 20px;
  margin-left: 10px;
  margin-top: 10px;
}

/* Make sure the MultiSelect appears properly inline */
:deep(.p-multiselect) {
  min-width: 218px;
  background-color: transparent;
}

:deep(.p-multiselect-panel) {
  margin-top: 5px;
}

/* Ensure proper spacing when MultiSelect appears */
.SelectField + .followers-multiselect {
  margin-left: 20px;
}

.form-mid-opt{
  display: flex;
  justify-content: space-between;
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

</style>
