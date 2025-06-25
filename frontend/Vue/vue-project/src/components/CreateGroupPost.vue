<script setup>
import { ref, onMounted } from 'vue';
import { useRoute } from 'vue-router';
import axios from 'axios';
import CreateGroupPostCreatePost from './CreateGroupPostCreatePost.vue';
import GroupPostsList from './GroupPostsList2.vue';

const route = useRoute();
const groupId = parseInt(route.params.id);

const group = ref(null);
const members = ref([]);
const accessDenied = ref(false);

const newPost = ref('');
const posts = ref([]);
const newComment = ref({});
const events = ref([]);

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

const createPost = async () => {
  if (!newPost.value.trim()) return;
  try {
    const token = localStorage.getItem('session_token');
    await axios.post('http://localhost:8080/api/groups/posts/create', {
      group_id: groupId,
      content: newPost.value
    }, {
      headers: { Authorization: `Bearer ${token}` }
    });
    newPost.value = '';
    fetchPosts();
  } catch (err) {
    console.error('Failed to create post:', err);
  }
};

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

onMounted(() => {
  fetchGroupDetails();
});

</script>

<template>
        <CreateGroupPostCreatePost @post-created="fetchPosts" />
        <GroupPostsList :posts="posts" />
</template>

<style scoped>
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
