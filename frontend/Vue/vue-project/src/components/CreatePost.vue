<script setup>
import { ref, onMounted } from 'vue';
import axios from 'axios';
import { FileUpload } from 'primevue';
import Select from 'primevue/select';
import Textarea from 'primevue/textarea';
import MultiSelect from 'primevue/multiselect';
import uploadImageIcon from '@/assets/upload-image-icon.png';
// import PublicIcon from '@/assets/publiC-icon.png';
import SendIcon from '@/assets/send.png';

// User profile data
const userProfile = ref(null);
const avatarUrl = ref(''); // To store the avatar image URL
const postContent = ref('');
const selectedImage = ref(null);
const selectedGif = ref(null);
const privacyOptions = ref([
  { name: 'Public', value: 'public' },
  { name: 'Followers Only', value: 'followers_only' },
  { name: 'Private', value: 'private' }
]);
const selectedPrivacy = ref(privacyOptions.value[0]); // Initialize with the first option object
const selectedFollowers = ref([]);
const followersList = ref([]);
const postError = ref(''); // To store form error messages
const isLoading = ref(false);
const uploadIcon = ref(uploadImageIcon);
// const publicIcon = ref(PublicIcon);

const emit = defineEmits(['post-created']);

// Initialize component
onMounted(async () => {
  await fetchProfile()
  await fetchFollowers()
})

const followersLoaded = ref(false);

const fetchFollowers = async () => {
  followersLoaded.value = false;
  const token = localStorage.getItem('session_token');
  if (!token) {
    console.error('No session token found');
    followersList.value = [];
    return;
  }

  try {
    const response = await axios.get('http://localhost:8080/api/followers', {
      headers: { Authorization: `Bearer ${token}` },
      params: { status: 'accepted' }
    });

    if (!response.data || !Array.isArray(response.data)) {
      console.error('Invalid followers data:', response.data);
      followersList.value = [];
      return;
    }

    followersList.value = response.data.map(f => ({
      id: f.id,
      name: f.name || `${f.first_name || ''} ${f.last_name || ''}`.trim() || f.nickname || `User ${f.id}`,
      nickname: f.nickname
    }));

    console.log('Loaded followers:', followersList.value);
  } catch (error) {
    console.error('Followers error:', error);
    followersList.value = [];
  }
  followersLoaded.value = true;
};

// const submitPost = async () => {
//   const token = localStorage.getItem('session_token');
//   if (!token) {
//     postError.value = 'Please login first';
//     return;
//   }

//   isLoading.value = true;
//   postError.value = '';

//   try {
//     const formData = new FormData();
//     formData.append('content', postContent.value);
//     formData.append('privacy', selectedPrivacy.value.value);
    
//     if (selectedImage.value) {
//       formData.append('image', selectedImage.value);
//     }
//     if (selectedGif.value) {
//       formData.append('gif', selectedGif.value);
//     }
    
//     if (selectedPrivacy.value.value === 'private') {
//       // Only include selected followers for private posts
//       formData.append('followers', JSON.stringify(
//         selectedFollowers.value.map(f => f.id)
//       ));
//     }

//     const response = await axios.post('http://localhost:8080/api/posts', formData, {
//       headers: {
//         'Authorization': `Bearer ${token}`,
//         'Content-Type': 'multipart/form-data'
//       }
//     });

//     emit('post-created');
//     resetForm();

//   } catch (error) {
//     console.error('Post error:', error);
//     postError.value = error.response?.data?.message || 'Failed to create post';
//   } finally {
//     isLoading.value = false;
//   }
// };


const fetchProfile = async () => {
  const token = localStorage.getItem('session_token');
  try {
    const response = await axios.get('http://localhost:8080/api/profile/me', {
      headers: { Authorization: `Bearer ${token}` }
    });
    
    // Ensure all required fields exist
    userProfile.value = {
      id: response.data.id,
      email: response.data.email,
      first_name: response.data.first_name || '',
      last_name: response.data.last_name || '',
      nickname: response.data.nickname || '',
      avatar: response.data.avatar || 'default_avatar.jpg'
    };
    
    // Update avatarUrl with the correct path
    avatarUrl.value = userProfile.value.avatar.startsWith('http') 
      ? userProfile.value.avatar 
      : `http://localhost:8080${userProfile.value.avatar}`;
    
  } catch (error) {
    console.error('Profile error:', error);
    // Fallback for development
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



const onImageSelect = (event) => {
  selectedImage.value = event.files[0]
}

const onGifSelect = (event) => {
  selectedGif.value = event.files[0]
}

// Submit post to server
const submitPost = async () => {
  const token = localStorage.getItem('session_token')
  if (!token) {
    postError.value = 'Please login first'
    return
  }

  isLoading.value = true
  postError.value = ''

  try {
    const formData = new FormData()
    formData.append('content', postContent.value)
    formData.append('privacy', selectedPrivacy.value.value)
    
    if (selectedImage.value) {
      formData.append('image', selectedImage.value)
    }
    if (selectedGif.value) {
      formData.append('gif', selectedGif.value)
    }
    
    if (selectedPrivacy.value.value === 'private') {
      formData.append('followers', JSON.stringify(
        selectedFollowers.value.map(f => f.id)
      ))
    }

    const response = await axios.post('http://localhost:8080/api/posts', formData, {
      headers: {
        'Authorization': `Bearer ${token}`,
        'Content-Type': 'multipart/form-data'
      }
    })
    console.log(response)

    emit('post-created');

    // Reset form on success
    const resetForm = () => {
      postContent.value = '';
      selectedImage.value = null;
      selectedGif.value = null;
      selectedFollowers.value = [];
    };

    resetForm();
      
  } catch (error) {
    console.error('Post error:', error)
    postError.value = error.response?.data?.message || 'Failed to create post'
  } finally {
    isLoading.value = false
  }
}

</script>
<template>
  <div class="flex">
      <div class="user-avatar">
          <img :src="avatarUrl" alt="User Avatar" class="profile-avatar" />
      </div>
      <div class="create-post">
      <Textarea v-model="postContent" autoResize rows="2" placeholder="Share Something..." class="auto-expanding-textarea" />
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
            <FileUpload mode="basic" @select="onGifSelect" customUpload auto accept="image/*" class="custom-file-upload ImageField" chooseLabel="GIF" :showIcon="false"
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
            <!-- <FileUpload mode="basic" @select="onGifSelect" 
            accept="image/gif" chooseLabel="Add GIF" class="flex-1" /> -->
          <Select 
            v-model="selectedPrivacy" 
            :options="privacyOptions" 
            optionLabel="name" 
            placeholder="Privacy" 
            class="md:w-56 SelectField"
            :style="{
              backgroundImage: `url(${publicIcon})`,
              backgroundSize: '23px',
              backgroundPosition: 'center left',
              backgroundRepeat: 'no-repeat',
              width: '218px !important', 
              height: '45px',
              backgroundColor: 'transparent',
              paddingLeft: '25px !important',
              fontSize: '17px',
              color: '#585858',
              border: 'none',
              boxShadow: 'none !important'
            }"
          /> 
        </div>

        <Button @click="submitPost" :disabled="isLoading">
          <img :src="SendIcon" alt="Send" class="send-icon" />
          <!-- {{ isLoading ? 'Posting...' : 'Post' }} -->
        </Button>       
      </div>
        <Transition name="fade">
          <div>
            <MultiSelect 
              v-if="selectedPrivacy?.value === 'private'"
              v-model="selectedFollowers"
              :options="followersList" 
              optionLabel="name" 
              placeholder="Choose Followers" 
              class="followers-multiselect"
              :style="{
                width: '100%',
                height: '45px',
                paddingLeft: '10px !important',
                fontSize: '17px',
                color: '#585858',
                marginBottom: '10px !important',
                backgroundColor: '#F3F3F3',
                border: 'none',
                boxShadow: 'none !important',
                marginTop: '10px !important'
              }"
              :loading="followersList.length === 0 && !followersLoaded"
              multiple 
              filter 
            >
              <template #empty>
                <div class="p-2 text-center">
                  {{ followersList.length === 0 ? 'No followers available' : 'No results found' }}
                </div>
              </template>
            </MultiSelect>

            <div v-if="selectedPrivacy?.value === 'private' && followersList.length === 0" class="text-sm text-gray-500 p-2">
              <span v-if="followersLoaded">You don't have any followers yet</span>
              <span v-else>Loading followers...</span>
            </div>
          </div>
        </Transition>
        <div v-if="postError" class="text-red-500 text-sm">
          {{ postError }}
        </div>
    </div>
  </div>
  <br>
</template>

<style scoped>
/* Target all SVG icons and PrimeVue icons */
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
  box-sizing: border-box !important;
  word-wrap: break-word !important;
  overflow-wrap: break-word !important;
  white-space: pre-wrap !important;
  overflow: hidden !important;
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
