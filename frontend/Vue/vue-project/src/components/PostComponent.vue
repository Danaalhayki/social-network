<script setup>
    import { ref, computed, onMounted } from 'vue';
    import Image from 'primevue/image'; //
    // import Pic from '@/assets/pic.jpg';
    import ThreeDot from '@/assets/three-dots-vertical.svg'
    import ChatPic from '@/assets/chat.png';
    import Bookmark from '@/assets/bookmark.png';
    // import InputText from 'primevue/inputtext';
    import Textarea from 'primevue/textarea';
    import SendIcon from '@/assets/send.png';
    import UserPlaceholderImg from '@/assets/user18_avatar.jpg';
    import { useRouter } from 'vue-router';
    import axios from 'axios';

    const router = useRouter(); // Get access to the router

    // import vue from 'eslint-plugin-vue';

    const props = defineProps({
    post: {
        type: Object,
        required: true
    },
    showComments: {
        type: Boolean,
        default: false
    }
    });

    const liked = ref(false);
    const likeCount = ref(0); // You might want to get this from the post data
    const isLoading = ref(false);
    const commentCount = ref(0);

    onMounted(async () => {
        await fetchLikeStatus();
        await fetchCommentCount();
    });

    const fetchLikeStatus = async () => {
    try {
        const token = localStorage.getItem('session_token');
        const response = await axios.get('http://localhost:8080/api/post/likes', {
            headers: { Authorization: `Bearer ${token}` },
            params: { post_id: props.post.id }
        });
        
        likeCount.value = response.data.likeCount;
        liked.value = response.data.isLiked;
    } catch (err) {
        console.error('Error fetching like status:', err);
    }
};

const fetchCommentCount = async () => {
    try {
        const token = localStorage.getItem('session_token');
        const response = await axios.get('http://localhost:8080/api/comments?post_id=' + props.post.id, {
            headers: { Authorization: `Bearer ${token}` }
        });
        commentCount.value = Array.isArray(response.data) ? response.data.length : 0;
    } catch (err) {
        commentCount.value = 0;
    }
};

// Toggle like status
const toggleLike = async () => {
    if (isLoading.value) return;
    
    isLoading.value = true;
    try {
        const token = localStorage.getItem('session_token');
        const response = await axios.post('http://localhost:8080/api/post/like', 
            { post_id: props.post.id },
            { headers: { Authorization: `Bearer ${token}` } }
        );
        
        liked.value = response.data.isLiked;
        likeCount.value = response.data.likeCount;
    } catch (err) {
        console.error('Error toggling like:', err);
    } finally {
        isLoading.value = false;
    }
};

    // function toggleLike() {
    //     liked.value = !liked.value;
    //     likeCount.value = liked.value ? likeCount.value + 1 : likeCount.value - 1;
    // }

    // function toggleLike() {
    //     liked.value = !liked.value;
    // }

    // Format the time since post was created
    const timeAgo = computed(() => {
        const now = new Date();
        const postDate = new Date(props.post.created_at);
        const diffInSeconds = Math.floor((now - postDate) / 1000);
        
        if (diffInSeconds < 60) return `${diffInSeconds} seconds ago`;
        if (diffInSeconds < 3600) return `${Math.floor(diffInSeconds / 60)} minutes ago`;
        if (diffInSeconds < 86400) return `${Math.floor(diffInSeconds / 3600)} hours ago`;
        return `${Math.floor(diffInSeconds / 86400)} days ago`;
    });

    // Get full name if nickname is empty
    const displayName = computed(() => {
        return props.post.nickname || `${props.post.first_name} ${props.post.last_name}`;
    });

    // Get avatar URL
    const avatarUrl = computed(() => {
        if (props.post.avatar && props.post.avatar.startsWith('http')) {
            return props.post.avatar;
        }
        return props.post.avatar 
            ? `http://localhost:8080${props.post.avatar}`
            : UserPlaceholderImg;
    });

    // Get profile URL
    const profileUrl = computed(() => {
        const nickname = props.post.nickname || 
                        `${props.post.first_name}-${props.post.last_name}`.toLowerCase();
        return `/profile/${encodeURIComponent(nickname)}`;
    });
    const privacyIcon = computed(() => {
        switch(props.post.privacy) {
            case 'public': return '🌐';
            case 'followers_only': return '🔒';
            case 'private': return '🚫';
            default: return '';
        }
    });

    const goToPost = () => {
        if (!props.showComments) { // Only navigate if we're not already on the post page
            router.push(`/post/${props.post.id}`);
        }
    };
</script>

<template>
    <div class="post-container">
        <div class="flex item-center user-info">
            <a :href="profileUrl">
            <div class="left account-left">
                <div class="pf-pic">
                    <img :src="avatarUrl" class="avatar-pic" alt="pic">
                </div>
                <div class="user-info">
                    <h3>{{ displayName }}</h3>
                    <p class="smol-grey">{{ timeAgo }}<span class="privacy-icon">{{ privacyIcon }}</span></p>
                </div>
            </div>
            </a>
            <!-- <div class="dots">
                <button>
                    <img :src="ThreeDot" class="three-dot">
                </button>
            </div> -->
        </div>
        <div class="post-content">
            <p @click="goToPost">{{ post.content }}</p>
            <!-- <img :src="Pic" class="post-img" preview> -->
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
            <!-- <Image 
                :src="Pic" 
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
        </div>
        <div class="post-interactions">
            <div class="left account-left">
                <div class="stat" @click="toggleLike" :class="{ 'liked': liked }">
                    <svg v-if="!liked" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="red" stroke-width="2" width="24" height="24">
                        <path d="M12 21.35l-1.45-1.32C5.4 15.36 2 12.28 2 8.5 2 5.42 4.42 3 7.5 3c1.74 0 3.41.81 4.5 2.09C13.09 3.81 14.76 3 16.5 3 19.58 3 22 5.42 22 8.5c0 3.78-3.4 6.86-8.55 11.54L12 21.35z"/>
                    </svg>
                    <svg v-else xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="red" width="24" height="24">
                        <path d="M12 21.35l-1.45-1.32C5.4 15.36 2 12.28 2 8.5 2 5.42 4.42 3 7.5 3c1.74 0 3.41.81 4.5 2.09C13.09 3.81 14.76 3 16.5 3 19.58 3 22 5.42 22 8.5c0 3.78-3.4 6.86-8.55 11.54L12 21.35z"/>
                    </svg>
                    <h5>{{ likeCount }}</h5>
                </div>
                <a href="#">
                    <div class="stat" @click="goToPost">
                        <img :src="ChatPic" width="24px" height="24px">
                        <h5>{{ commentCount }}</h5>
                    </div>
                </a>
                <!-- <div class="stat">
                    <img :src="Bookmark" width="23px" height="23px">
                    <h5>320</h5>
                </div> -->
            </div>
            <!-- <div class="right">
                <svg viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg"><g id="SVGRepo_bgCarrier" stroke-width="0"></g><g id="SVGRepo_tracerCarrier" stroke-linecap="round" stroke-linejoin="round"></g><g id="SVGRepo_iconCarrier"> <path d="M20.33 3.66996C20.1408 3.48213 19.9035 3.35008 19.6442 3.28833C19.3849 3.22659 19.1135 3.23753 18.86 3.31996L4.23 8.19996C3.95867 8.28593 3.71891 8.45039 3.54099 8.67255C3.36307 8.89471 3.25498 9.16462 3.23037 9.44818C3.20576 9.73174 3.26573 10.0162 3.40271 10.2657C3.5397 10.5152 3.74754 10.7185 4 10.85L10.07 13.85L13.07 19.94C13.1906 20.1783 13.3751 20.3785 13.6029 20.518C13.8307 20.6575 14.0929 20.7309 14.36 20.73H14.46C14.7461 20.7089 15.0192 20.6023 15.2439 20.4239C15.4686 20.2456 15.6345 20.0038 15.72 19.73L20.67 5.13996C20.7584 4.88789 20.7734 4.6159 20.7132 4.35565C20.653 4.09541 20.5201 3.85762 20.33 3.66996ZM4.85 9.57996L17.62 5.31996L10.53 12.41L4.85 9.57996ZM14.43 19.15L11.59 13.47L18.68 6.37996L14.43 19.15Z" fill="#000000"></path> </g></svg>
            </div> -->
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
        align-items: center;
    }
    .feed .post-container .user-info .left{
        display: flex;
        align-items: center;
    }
    .feed .post-container .user-info .left .user-info{
        margin-left: 10px;
        margin-top: -10px;
        display: flex;
        flex-direction: column;
        align-items: flex-start;
    }
    .feed .post-container .user-info .left .user-info h3{
        font-size: 1.2rem;
        font-weight: bold;
    }
    .feed .post-container .user-info .left .user-info .smol-grey{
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
        margin-top: 20px;
        margin-bottom: 20px;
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
</style>