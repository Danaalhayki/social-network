<script setup>
import { ref, onMounted, computed } from 'vue';
import { useRoute } from 'vue-router';
import axios from 'axios';
import FloatLabel from 'primevue/floatlabel';
import Textarea from 'primevue/textarea';
import Button from 'primevue/button';
import DatePicker from 'primevue/datepicker';
import InputText from 'primevue/inputtext';
import Message from 'primevue/message';

const route = useRoute();
const groupId = parseInt(route.params.id);

const group = ref(null);
const members = ref([]);
const accessDenied = ref(false);
// const defaultImage = '/default_group.png';

// const newPost = ref('');
const posts = ref([]);
const newComment = ref({});
const eventTitle = ref('');
const eventDescription = ref('');
const eventDateTime = ref('');
const events = ref([]);
const dateError = ref('');
const formErrors = ref({
  title: '',
  description: '',
  datetime: ''
});
import UserPlaceholderImg from '@/assets/user18_avatar.jpg';

// Computed property for minimum date (today)
const minDate = computed(() => {
  const today = new Date();
  today.setHours(0, 0, 0, 0); // Set to start of day
  return today;
});

// Computed property to check if form is valid
const isFormValid = computed(() => {
  return eventTitle.value.trim() !== '' &&
         eventDescription.value.trim() !== '' &&
         eventDateTime.value !== '' &&
         !dateError.value &&
         !formErrors.value.title &&
         !formErrors.value.description &&
         !formErrors.value.datetime;
});

// import Avatar from 'primevue/avatar';
// import AvatarGroup from 'primevue/avatargroup';  

// import UserPlaceholderImg from '@/assets/default_avatar.jpg';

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

// const addComment = async (postId) => {
//   if (!newComment.value[postId].trim()) return;
//   try {
//     const token = localStorage.getItem('session_token');
//     await axios.post('http://localhost:8080/api/groups/comments', {
//       post_id: postId,
//       content: newComment.value[postId]
//     }, {
//       headers: { Authorization: `Bearer ${token}` }
//     });
//     newComment.value[postId] = '';
//     fetchPosts();
//   } catch (err) {
//     console.error('Failed to add comment:', err);
//   }
// };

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

// Validation functions
const validateTitle = () => {
  if (!eventTitle.value.trim()) {
    formErrors.value.title = 'Event title is required';
  } else if (eventTitle.value.trim().length < 3) {
    formErrors.value.title = 'Event title must be at least 3 characters long';
  } else {
    formErrors.value.title = '';
  }
};

const validateDescription = () => {
  if (!eventDescription.value.trim()) {
    formErrors.value.description = 'Event description is required';
  } else if (eventDescription.value.trim().length < 10) {
    formErrors.value.description = 'Event description must be at least 10 characters long';
  } else {
    formErrors.value.description = '';
  }
};

const validateDateTime = () => {
  if (!eventDateTime.value) {
    formErrors.value.datetime = 'Event date and time is required';
    dateError.value = 'Please select a date and time for the event';
    return;
  }

  const selectedDate = new Date(eventDateTime.value);
  const now = new Date();

  // Check if date is in the past
  if (selectedDate < now) {
    formErrors.value.datetime = 'Event date cannot be in the past';
    dateError.value = 'Please select a future date and time for the event';
    return;
  }

  // Check if date is too far in the future (optional - 2 years max)
  const maxDate = new Date();
  maxDate.setFullYear(maxDate.getFullYear() + 2);

  if (selectedDate > maxDate) {
    formErrors.value.datetime = 'Event date cannot be more than 2 years in the future';
    dateError.value = 'Please select a date within the next 2 years';
    return;
  }

  // Check if it's at least 1 hour from now for practical purposes
  const oneHourFromNow = new Date(now.getTime() + 60 * 60 * 1000);
  if (selectedDate < oneHourFromNow) {
    formErrors.value.datetime = 'Event should be scheduled at least 1 hour from now';
    dateError.value = 'Please select a time at least 1 hour from now';
    return;
  }

  formErrors.value.datetime = '';
  dateError.value = '';
};

const createEvent = async () => {
  // Validate all fields
  validateTitle();
  validateDescription();
  validateDateTime();

  // Check if form is valid
  if (!isFormValid.value) {
    return;
  }

  try {
    const token = localStorage.getItem('session_token');

    // Format the datetime properly
    const formattedDateTime = new Date(eventDateTime.value).toISOString();

    await axios.post('http://localhost:8080/api/groups/events/create', {
      group_id: groupId,
      title: eventTitle.value,
      description: eventDescription.value,
      datetime: formattedDateTime
    }, {
      headers: { Authorization: `Bearer ${token}` }
    });

    // Clear form and errors on success
    eventTitle.value = '';
    eventDescription.value = '';
    eventDateTime.value = '';
    dateError.value = '';
    formErrors.value = { title: '', description: '', datetime: '' };

    fetchEvents();
  } catch (err) {
    console.error('Failed to create event:', err);
    if (err.response?.data?.includes('past date') || err.response?.data?.includes('Invalid datetime')) {
      dateError.value = 'Invalid date selected. Please choose a future date and time.';
      formErrors.value.datetime = 'Invalid date selected';
    }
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
<template>
  <div class="event-container">
    <div class="create-event">
      <h3>Create an Event</h3>

      <div class="form-field">
        <FloatLabel variant="in">
          <InputText
            id="Event_name"
            v-model="eventTitle"
            autocomplete="off"
            @blur="validateTitle"
            :class="{ 'p-invalid': formErrors.title }"
          />
          <label for="Event_name">Event Name</label>
        </FloatLabel>
        <Message v-if="formErrors.title" severity="error" size="small" variant="simple">
          {{ formErrors.title }}
        </Message>
      </div>

      <div class="form-field">
        <FloatLabel variant="in">
          <Textarea
            id="event_description"
            v-model="eventDescription"
            rows="5"
            cols="30"
            style="resize: none"
            @blur="validateDescription"
            :class="{ 'p-invalid': formErrors.description }"
          />
          <label for="event_description">Event Description</label>
        </FloatLabel>
        <Message v-if="formErrors.description" severity="error" size="small" variant="simple">
          {{ formErrors.description }}
        </Message>
      </div>

      <div class="form-field">
        <DatePicker
          v-model="eventDateTime"
          placeholder="Event Date & Time"
          class="date-style"
          showTime
          hourFormat="24"
          :showIcon="true"
          :minDate="minDate"
          @date-select="validateDateTime"
          @blur="validateDateTime"
          :class="{ 'p-invalid': formErrors.datetime || dateError }"
        />
        <Message v-if="formErrors.datetime || dateError" severity="error" size="small" variant="simple">
          {{ formErrors.datetime || dateError }}
        </Message>
        <small class="date-help-text">
          Please select a date and time in the future
        </small>
      </div>

      <Button
        @click="createEvent"
        label="Create Event"
        :disabled="!isFormValid"
        :class="{ 'p-button-disabled': !isFormValid }"
      />
    </div>
  </div>
    <div class="events-list">
      <div v-for="event in events" :key="event.id" class="event-item">
        <div class="flexed">
          <div class="account">
            <img 
            :src="event.avatar 
              ? `http://localhost:8080${event.avatar}` 
              : UserPlaceholderImg" 
            class="avatar-pic" 
            alt="Creator avatar"
          >
            <h5><strong>{{ event.creator }}</strong></h5>
          </div>
          <div class="date">
            {{ new Date(event.datetime).toLocaleString() }}
          </div>
        </div>
        
        <div class="Content">
          <h3>{{ event.title }}</h3>
          <p class="desc-p">{{ event.description }}</p>
        </div>
        
        <div class="rsvp-section">
          <div class="rsvp-buttons">
            <button @click="rsvp(event.id, 'Going')" class="btn-small">Going</button>
            <button @click="rsvp(event.id, 'Not Going')" class="outline-btn-small btn-small">
              Not Going
            </button>
          </div>
        </div>

        <div v-if="event.going?.length" class="result">
          <p><strong>Going:</strong> {{ event.going.join(', ') }}</p>
        </div>

        <div v-if="event.notGoing?.length" class="result">
          <p><strong>Not Going:</strong> {{ event.notGoing.join(', ') }}</p>
        </div>
      </div>
    </div>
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
  padding: 10px 10px;
    margin: 5px;
    background-color: #000000;
    color: #fff;
    border: none;
    border-radius: 8px;
    cursor: pointer;
    font-family: 'Inter';
}
.post-item, .event-item {
    background: #f9f9f9;
    padding: 1rem;
    margin-top: 1rem;
    border-radius: 10px;
    height: fit-content;
    min-height: 300px;
    width: 100%;
    max-width: 100%;
    box-sizing: border-box;
    overflow: hidden;
    display: flex;
    flex-direction: column;
    justify-content: space-between;
}
.comments {
     margin-top: 1rem; 
}

.event-container{
  width: 52vw;
  background-color: white;
  padding: 30px;
  border-radius: 20px;
  box-shadow: rgba(0, 0, 0, 0.16) 0px 1px 4px;
}

.create-event{
  display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
}

.create-event h3{
  font-size: 1.4rem;
  margin-bottom: 40px;
  margin-top: 25px;
}

.form-field {
  margin-bottom: 20px;
  width: 100%;
}

.date-help-text {
  color: #6c757d;
  font-size: 0.875rem;
  margin-top: 5px;
  display: block;
}

.p-invalid {
  border-color: #e24c4c !important;
}

.p-button-disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.p-textarea {
    width: 400px !important;
    max-width: 100% !important;
    background-color: white !important;
    box-sizing: border-box !important;
    word-wrap: break-word !important;
    overflow-wrap: break-word !important;
  }

.p-floatlabel{
  margin-bottom: 20px;
}

.p-floatlabel-in .p-inputtext{
  width: 400px;
  max-width: 100% !important;
  background-color: white !important;
  box-sizing: border-box !important;
  word-wrap: break-word !important;
  overflow-wrap: break-word !important;
}

.p-button {
    margin-top: 20px;
    width: 400px;
    background-color: black !important;
    color: white !important;
    margin-bottom: 20px;
}

.p-datepicker-input {
    width: 400px !important;
    height: 50px !important;
  }

.p-datepicker:has(.p-datepicker-input-icon-container) .p-datepicker-input {
    padding-inline-end: calc((var(--p-form-field-padding-x) * 2) + var(--p-icon-size));
    width: 400px !important;
    height: 50px !important;
}

.p-datepicker-fluid .p-datepicker-input {
    width: 400px !important;
    height: 50px !important;
}

.date-style{
  width: 400px !important;
  height: 50px !important;
}

.avatar-pic{
  width: 60px;
  height: 60px;
  border-radius: 40px;
  background-size: cover;
  background-position: center;
  object-fit: cover;
  margin-right: 20px;
}
.events-list{
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  grid-auto-rows: 340px;
  gap: 10px;
  width: 51vw;
  max-width: 100%;
  transition: all 0.5s ease;
  box-shadow: none;
  margin-bottom: 20px;
  box-sizing: border-box;
  overflow: hidden;
}

/* .event-item:hover{
  box-shadow: rgba(17, 12, 46, 0.15) 0px 48px 100px 0px;
} */

.flexed{
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.date{
  opacity: 0.3;
  font-size: 0.7rem;
}

/* Add proper CSS for Content class (capital C) to match HTML */
.Content {
  width: 100%;
  max-width: 100%;
  box-sizing: border-box;
  overflow: hidden;
  margin-bottom: 15px;
  padding-bottom: 10px;
}

.Content h3{
  margin-top: 10px;
  width: 100%;
  max-width: 100%;
  word-wrap: break-word;
  overflow-wrap: break-word;
  box-sizing: border-box;
  white-space: normal;
}

.desc-p{
  height: 50px;
  overflow: hidden;
  word-wrap: break-word;
  overflow-wrap: break-word;
  text-overflow: ellipsis;
  box-sizing: border-box;
  width: 100%;
  max-width: 100%;
  white-space: normal;
  opacity: 0.5;
  display: -webkit-box;
  -webkit-line-clamp: 3;
  line-clamp: 3;
  -webkit-box-orient: vertical;
  line-height: 1.2em;
  margin-bottom: 15px;
}

.account{
  display: flex;
    align-items: center;
    justify-content: flex-start;
}
.account h5{
  font-size: 1.1rem;
}
.event-item h3{
  font-size: 1.3rem;
  font-weight: bold;
}
/* Opacity for desc-p is now handled in the main .desc-p rule above */
.rsvp-section{
  margin-top: 20px;
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  justify-content: center;
  clear: both;
}
.outline-btn-small{
  color: #898989;
  font-weight: bold;
  background-color: transparent;
  border: 1.8px #a9a9a991 solid;
}

.result {
  font-weight: bold;
    font-size: 0.8rem;
    margin-top: 10px;
    text-transform: uppercase;
    opacity: 0.4;
    background-color: #c6d2d6;
    padding: 10px;
    border-radius: 10px;
    padding-left: 20px;
    margin-top: 10px;
}



</style>
