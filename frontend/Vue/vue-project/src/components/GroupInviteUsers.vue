<script setup>
import { ref, onMounted } from 'vue';
import axios from 'axios';
import { useRoute } from 'vue-router';
import FloatLabel from 'primevue/floatlabel';
import Button from 'primevue/button';
import AutoComplete from 'primevue/autocomplete';
import { defineProps } from 'vue';

const route = useRoute();
const groupId = parseInt(route.params.id);
const inviteEmail = ref('');
const pendingInvites = ref([]);
// const isLoading = ref(false);
const error = ref(null);
const filteredEmails = ref([]);
const allEmails = ref([]);
const loadingEmails = ref(false);

const props = defineProps({
  isGroupMember: { type: Boolean, default: false }
});

const sendInvite = async () => {
  error.value = null;
  
  if (!inviteEmail.value) {
    error.value = 'Please enter an email address';
    return;
  }

  try {
    const token = localStorage.getItem('session_token');
    await axios.post('http://localhost:8080/api/groups/invite', {
      group_id: groupId,
      email: inviteEmail.value.trim()
    }, {
      headers: { 
        Authorization: `Bearer ${token}`,
        'Content-Type': 'application/json'
      }
    });
    
    inviteEmail.value = '';
    fetchPendingInvites();
  } catch (err) {
    console.error('Invite error:', err.response?.data || err.message);
    error.value = err.response?.data?.message || 'Failed to send invite';
  }
};

const fetchPendingInvites = async () => {
  try {
    const token = localStorage.getItem('session_token');
    const response = await axios.get(`http://localhost:8080/api/groups/pending-invites`, {
      params: { group_id: groupId },
      headers: { Authorization: `Bearer ${token}` }
    });
    pendingInvites.value = response.data;
  } catch (err) {
    console.error('Failed to fetch invites:', err);
  }
};

const cancelInvite = async (inviteId) => {
  try {
    const token = localStorage.getItem('session_token');
    await axios.delete(`http://localhost:8080/api/groups/invite/${inviteId}`, {
      headers: { Authorization: `Bearer ${token}` },
    });
    fetchPendingInvites(); // Refresh pending invites
  } catch (err) {
    console.error('Failed to cancel invite:', err.response?.data || err.message);
    error.value = err.response?.data?.message || 'Failed to cancel invite';
  }
};

// Fetch all emails when component mounts
const fetchAllEmails = async () => {
  try {
    loadingEmails.value = true;
    const token = localStorage.getItem('session_token');
    if (!token) {
      throw new Error('Not authenticated');
    }

    const response = await axios.get('http://localhost:8080/api/users/emails', {
      headers: { 'Authorization': `Bearer ${token}` }
    });
    
    // Extract just the email strings from the response
    allEmails.value = response.data.map(user => user.email);
  } catch (err) {
    console.error('Error fetching emails:', err);
    error.value = 'Failed to load user emails';
  } finally {
    loadingEmails.value = false;
  }
};

// Search function for autocomplete
const search = (event) => {
  if (!event.query.trim()) {
    filteredEmails.value = [];
    return;
  }
  
  filteredEmails.value = allEmails.value.filter(email => 
    email.toLowerCase().includes(event.query.toLowerCase())
  );
};


onMounted(() => {
  fetchAllEmails();
  fetchPendingInvites();
});
</script>

<template>
  <div class="invite-section">
    <div v-if="!isGroupMember" class="access-denied">
      <h3>Invite Users</h3>
      <p style="color: red;">You cannot invite users because you are not a member of this group.</p>
    </div>
    <template v-else>
      <div class="event-container">
        <div class="create-event">
          <h3>Invite Users</h3>
          <FloatLabel variant="in">
            <AutoComplete id="Event_name" 
              v-model="inviteEmail" 
              type="email" 
              :suggestions="filteredEmails"
              @complete="search"
            />
            <label for="Event_name">Enter email address</label>
          </FloatLabel>
          <Button @click="sendInvite" label="Send Invite" />
          <br>
          <p v-if="error" class="text-red-500 mt-2">{{ error }}</p>
        </div>
      </div>
    </template>
    <!-- Pending Invites List -->
    <div class="pending-invites">
      <h4 class="font-medium mb-3">Pending Invites</h4>
      <div v-if="pendingInvites.length === 0" class="text-gray-500">
        No pending invites
      </div>
      <div v-else class="space-y-2">
        <div 
          v-for="invite in pendingInvites" 
          :key="invite.id"
          class="flex items-center justify-between p-3 rounded pending-invite-box"
        >
          <div>
            <p class="font-medium">{{ invite.email }}</p>
            <p class="text-sm text-gray-500">Sent: {{ new Date(invite.created_at).toLocaleDateString() }}</p>
          </div>
          <button 
            @click="cancelInvite(invite.id)"
            class="black-btn text-red-500 hover:text-red-600"
          >
            Cancel
          </button>
        </div>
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
  margin-bottom: 20px;
  margin-top: 25px;
}

.p-textarea {
    width: 400px !important;
    background-color: white !important;
  }

.p-floatlabel{
  margin-bottom: 20px;
}

.p-floatlabel-in .p-inputtext{
  width: 400px;
  background-color: white !important;
}

.p-button {
    /* margin-top: 20px; */
    width: 400px;
    background-color: black !important;
    color: white !important;
    /* margin-bottom: 20px; */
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
  transition: all 0.5s ease;
  box-shadow: none;
  margin-bottom: 20px;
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

.content h3{
  margin-top: 10px;
}

.desc-p{
  height: 50px;
  overflow-y: hidden;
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
.desc-p{
  opacity: 0.5;
}
.rsvp-section{
  margin-top: 10px;
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  justify-content: center;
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

.black-btn{
  color: white;
  padding: 7px 15px;
  border-radius: 5px;
  background-color: #000000;
  font-family: 'Inter';
  box-shadow: none;
  border: none;
  cursor: pointer;
}

.pending-invites{
  margin-bottom: 20px;
  margin-top: 20px;
}

.pending-invite-box{
  /* background-color: white !important; */
  /* border-radius: 15px;
  margin-bottom: 50px; */
  justify-content: space-between;
  background: transparent;
}
.space-y-2{
    background-color: white !important;
    border-radius: 15px;
}
.p-inputtext{
  min-width: 300px !important;
}
@media screen and (max-width: 2000px) and (min-width: 200px){
  .p-inputtext{
    min-width: 300px !important;
  }
}
</style>