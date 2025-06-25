<script setup>
import { computed } from 'vue';
import Image from 'primevue/image';
import ThreeDot from '@/assets/three-dots-vertical.svg';
import { useRouter } from 'vue-router';
import UserPlaceholderImg from '@/assets/user18_avatar.jpg';
import { useUserStore } from '../stores/userStore';
import axios from 'axios';

const router = useRouter();
const userStore = useUserStore();
const props = defineProps({
  post: {
    type: Object,
    required: true,
    default: () => ({
      id: 0,
      user_id: 0,
      content: '',
      created_at: new Date().toISOString(),
      first_name: '',
      last_name: '',
      nickname: '',
      avatar: '',
      image: null,
      gif: null
    })
  }
});

// Debug the incoming post data
console.log('Post received in component:', props.post);

// Debug the post data
console.log('Post data with user info:', {
  ...props.post,
  hasAvatar: !!props.post.avatar,
  hasImage: !!props.post.image
});

const timeAgo = computed(() => {
  const now = new Date();
  const postDate = new Date(props.post.created_at);
  const diffInSeconds = Math.floor((now - postDate) / 1000);
  
  if (diffInSeconds < 60) return `${diffInSeconds}s ago`;
  if (diffInSeconds < 3600) return `${Math.floor(diffInSeconds / 60)}m ago`;
  if (diffInSeconds < 86400) return `${Math.floor(diffInSeconds / 3600)}h ago`;
  return `${Math.floor(diffInSeconds / 86400)}d ago`;
});

const avatarUrl = computed(() => {
  if (!props.post.avatar) return UserPlaceholderImg;
  if (props.post.avatar.startsWith('http')) return props.post.avatar;
  return `http://localhost:8080${props.post.avatar.startsWith('/') ? '' : '/'}${props.post.avatar}`;
});

const displayName = computed(() => {
  return props.post.nickname || `${props.post.first_name} ${props.post.last_name}`.trim();
});

const goToPost = () => {
  router.push(`/post/${props.post.id}`);
};

const handleLike = async () => {
  try {
    const token = localStorage.getItem('session_token');
    if (!token) throw new Error('No session token');

    const response = await axios.post('http://localhost:8080/api/post/like', 
      { post_id: props.post.id },
      { headers: { Authorization: `Bearer ${token}` } }
    );

    if (response.data.isLiked) {
      // Post was liked
      userStore.toggleLikedPost(props.post);
    } else {
      // Post was unliked
      userStore.toggleLikedPost(props.post);
    }
  } catch (error) {
    console.error('Error toggling like:', error);
  }
};

const handleComment = async () => {
  try {
    const token = localStorage.getItem('session_token');
    if (!token) throw new Error('No session token');

    const response = await axios.post('http://localhost:8080/api/comments',
      {
        post_id: props.post.id,
        content: newComment.value
      },
      { headers: { Authorization: `Bearer ${token}` } }
    );

    // Add the new comment to the store
    userStore.addComment(response.data);
    
    // Clear the comment input
    newComment.value = '';
    
  } catch (error) {
    console.error('Error adding comment:', error);
  }
};
</script>

<template>
  <div class="post-container" @click="goToPost">
    <div class="flex item-center user-info">
      <div class="left flex account-left">
        <div class="pf-pic">
          <img 
            :src="avatarUrl" 
            class="avatar-pic" 
            alt="User avatar"
            @error="(e) => e.target.src = UserPlaceholderImg"
          >
        </div>
        <div class="user-info">
          <h3>{{ displayName }}</h3>
          <p class="smol-grey">{{ timeAgo }}</p>
        </div>
      </div>
      <!-- <div class="dots" @click.stop>
        <button>
          <img :src="ThreeDot" class="three-dot">
        </button>
      </div> -->
    </div>
    <div class="post-content">
      <p>{{ post.content }}</p>
      <Image 
        v-if="post.image"
        :src="`http://localhost:8080${post.image.startsWith('/') ? '' : '/'}${post.image}`" 
        alt="Post Image"
        preview
        :imageStyle="{
          width: '100%',
          height: '150px',
          objectFit: 'cover',
          borderRadius: '20px'
        }"
        @error="(e) => console.error('Image failed to load:', e.target.src)"
      />
    </div>
  </div>
</template>

<style scoped>
    .feed .post-container{
        width: 50vw;
        background-color: white;
        border-radius: 20px;
        padding: 25px;
        margin-bottom: 20px;
    }
    .feed .post-container .user-info{
        display: flex;
        justify-content: space-between;
    }
    .post-container .item-center{
        display: flex;
        justify-content: space-between !important;
    }
    .left{
        display: flex !important;
    }
    .feed .post-container .user-info .left .user-info{
        margin-left: 10px;
        margin-top: -10px;
        display: flex;
        flex-direction: column;
        align-items: flex-start;
    }
    .left .user-info{
        margin-left: 10px;
    }
    .user-info h3{
        font-size: 1rem;
    }
    .left .user-info .smol-grey{
        font-size: 0.6rem;
        margin-top: -6px;
        opacity: 0.5;
    }
    .left .user-info p{
        font-size: 0.6rem;
        margin-top: -6px;
        opacity: 0.5;
    }
    .dots{
        transform: scale(0.75);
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
        width: 35px;
        height: 35px;
        border-radius: 40px;
        background-size: cover;
        background-position: center;
        object-fit: cover;
    }
    .post-content p{
        font-size: 0.75rem;
        margin-top: 5px;
        margin-bottom: 20px;
    }
    .post-content .p-image{
        width: 100% !important;
        height: 150px;
        border-radius: 20px !important;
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
    .p-image-preview-mask {
        width: 100%;
        height: 150px;
        border-radius: 20px;
    }
</style>