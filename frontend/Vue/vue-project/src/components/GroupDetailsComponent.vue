<template>
      <div class="group-details-container">
        <!-- Access Denied -->
        <div v-if="accessDenied" class="access-denied">
          <h2>Access Denied</h2>
          <p>You are not a member of this group or the creator.</p>
        </div>
  
        <!-- Group Content -->
        <div v-else-if="group" class="group-content">
          <!-- Group Header -->
          <div class="group-header">
            <img :src="group.image || defaultImage" alt="Group Image" class="group-image" />
            <div>
              <h2>{{ group.name }}</h2>
              <p>{{ group.description }}</p>
            </div>
          </div>
  
          <!-- Group Members -->
          <div class="group-members">
            <h3>Members</h3>
            <ul>
              <li v-for="member in members" :key="member.id">
                {{ member.nickname }}
                <span v-if="member.status === 'invited'">(Invited)</span>
                <span v-if="member.status === 'accepted'">(Accepted)</span>
                <span v-if="member.status === 'declined'">(Declined)</span>
              </li>
            </ul>
          </div>
  
          <!-- Group Actions (Posts, Comments, Events) -->
          <div class="group-actions">
  
            <!-- Create Post -->
            <div class="create-post">
              <h3>Create a Post</h3>
              <textarea v-model="newPost" placeholder="What's on your mind?" class="input"></textarea>
              <button @click="createPost" class="btn">Post</button>
            </div>
  
            <!-- Posts List -->
            <div class="posts-list">
              <h3>Posts</h3>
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
  
            <!-- Create Event -->
            <div class="create-event">
              <h3>Create an Event</h3>
              <input v-model="eventTitle" placeholder="Event Title" class="input" />
              <input v-model="eventDescription" placeholder="Event Description" class="input" />
              <input v-model="eventDateTime" type="datetime-local" class="input" />
              <button @click="createEvent" class="btn">Create Event</button>
            </div>
  
            <!-- Events List -->
            <div class="events-list">
              <h3>Events</h3>
              <div v-for="event in events" :key="event.id" class="event-item">
                <p><strong>{{ event.creator }}</strong>: {{ event.title }}</p>
                <p>{{ event.description }}</p>
                <p>{{ event.datetime }}</p>
  
                <div class="rsvp-section" style="margin-top: 10px;">
                  <h4>RSVP:</h4>
                  <div class="rsvp-buttons">
                    <button @click="rsvp(event.id, 'Going')" class="btn-small">Going</button>
                    <button @click="rsvp(event.id, 'Not Going')" class="btn-small">Not Going</button>
                  </div>
                </div>
  
                <div v-if="event.going && event.going.length" style="margin-top: 10px;">
                  <p><strong>Going:</strong> {{ event.going.join(', ') }}</p>
                </div>
  
                <div v-if="event.notGoing && event.notGoing.length" style="margin-top: 5px;">
                  <p><strong>Not Going:</strong> {{ event.notGoing.join(', ') }}</p>
                </div>
              </div>
            </div>
  
          </div>
        </div>
  
        <!-- Loading -->
        <div v-else class="loading">
          Loading group...
        </div>
      </div>
  </template>
  
  <script setup>
  import { ref, onMounted } from 'vue';
  import { useRoute } from 'vue-router';
  import axios from 'axios';
  
  const route = useRoute();
  const groupId = parseInt(route.params.id);
  
  const group = ref(null);
  const members = ref([]);
  const accessDenied = ref(false);
  const defaultImage = '/default_group.png';
  
  const newPost = ref('');
  const posts = ref([]);
  const newComment = ref({});
  const eventTitle = ref('');
  const eventDescription = ref('');
  const eventDateTime = ref('');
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
  
  const createEvent = async () => {
    if (!eventTitle.value.trim() || !eventDescription.value.trim() || !eventDateTime.value.trim()) return;
    try {
      const token = localStorage.getItem('session_token');
      await axios.post('http://localhost:8080/api/groups/events/create', {
        group_id: groupId,
        title: eventTitle.value,
        description: eventDescription.value,
        datetime: eventDateTime.value
      }, {
        headers: { Authorization: `Bearer ${token}` }
      });
      eventTitle.value = '';
      eventDescription.value = '';
      eventDateTime.value = '';
      fetchEvents();
    } catch (err) {
      console.error('Failed to create event:', err);
    }
  };
  
  const rsvp = async (eventId, choice) => {
    try {
      const token = localStorage.getItem('session_token');
      await axios.post('http://localhost:8080/api/groups/rsvp', {
        event_id: eventId,
        choice
      }, {
        headers: { Authorization: `Bearer ${token}` }
      });
      fetchEvents();
    } catch (err) {
      console.error('Failed to RSVP:', err);
    }
  };
  
  onMounted(() => {
    fetchGroupDetails();
  });
  </script>
  
  <style scoped>
  .group-details-container { 
    width: 100vw !important; 
    margin: 2rem auto !important; 
    padding: 2rem !important; 
    padding-top: 60px !important;
    position: absolute !important;
  }
  .group-header { display: flex; gap: 1.5rem; align-items: center; margin-bottom: 2rem; }
  .group-image { width: 120px; height: 120px; object-fit: cover; border-radius: 10px; border: 1px solid #ccc; }
  .group-members h3 { margin-bottom: 1rem; }
  ul { list-style: none; padding: 0; }
  li { padding: 0.5rem 0; border-bottom: 1px solid #ddd; }
  .access-denied { text-align: center; padding: 2rem; color: red; background: #ffe6e6; border-radius: 10px; border: 1px solid #f5c2c2; }
  .loading { text-align: center; font-size: 18px; color: #555; }
  .group-actions { margin-top: 2rem; }
  .input { width: 100%; margin: 10px 0; padding: 10px; border: 1px solid #ccc; border-radius: 8px; }
  .btn { padding: 10px 20px; background-color: #4CAF50; color: white; border: none; border-radius: 8px; cursor: pointer; }
  .btn-small { padding: 5px 10px; margin: 5px; background-color: #008CBA; color: white; border: none; border-radius: 8px; cursor: pointer; }
  .post-item, .event-item { background: #f9f9f9; padding: 1rem; margin-top: 1rem; border-radius: 10px; }
  .comments { margin-top: 1rem; }
  </style>
  