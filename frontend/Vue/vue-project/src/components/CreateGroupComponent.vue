<template>
  <div class="container-box">
      <div class="create-group-container">
        <h2>Create a New Group</h2>
        <form @submit.prevent="createGroup" class="form">
          <!-- <div class="form-group">
            <label for="name">Group Name</label>
            <input id="name" v-model="group.name" required />
          </div> -->

          <FloatLabel variant="in">
              <InputText id="name" v-model="group.name" autocomplete="off" required />
              <label for="name">Group Name</label>
          </FloatLabel>

          <FloatLabel variant="in">
              <Textarea id="description" v-model="group.description" rows="4" cols="30" style="resize: none" required/>
              <label for="description">Description</label>
          </FloatLabel>
    
          <!-- <div class="form-group">
            <label for="description">Description</label>
            <textarea id="description" v-model="group.description" rows="4" required />
          </div> -->
    
          <!-- <div class="form-group">
            <label for="image">Image URL</label>
            <input id="image" v-model="group.image" placeholder="Optional image link" />
          </div> -->

          <div class="form-group">
            <label>Group Avatar</label>
            <FileUpload 
              name="demo[]" 
              mode="basic" 
              @select="onFileSelect" 
              :auto="true" 
              :multiple="false" 
              accept="image/*" 
              :maxFileSize="1000000"
              chooseLabel="Select Image"
            >
              <template #empty>
                <p>Drag and drop files here or click to browse</p>
              </template>
            </FileUpload>
          </div>

          <!-- <div class="form-group">
            <label for="image-upload">Group Avatar</label>
            <input 
              id="image-upload" 
              type="file" 
              @change="handleFileUpload" 
              accept="image/*"
            />
          </div>

          <FileUpload name="demo[]" url="/api/upload" @upload="onAdvancedUpload($event)" :multiple="false" accept="image/*" :maxFileSize="1000000">
              <template #empty>
                  <span>Drag and drop files to here to upload.</span>
              </template>
          </FileUpload> -->
    
          <button type="submit" class="submit-button">Create Group</button>
        </form>
      </div>
    </div>
</template>

<script setup>
import { ref } from 'vue'
import axios from 'axios'
import { useRouter } from 'vue-router'
import FileUpload from 'primevue/fileupload';
import FloatLabel from 'primevue/floatlabel';
import Textarea from 'primevue/textarea';

const router = useRouter()
const group = ref({
  name: '',
  description: '',
})
const selectedFile = ref(null)

const onFileSelect = (event) => {
  if (event.files && event.files.length > 0) {
    selectedFile.value = event.files[0]
  }
}

const createGroup = async () => {

  if (!selectedFile.value) {
    alert('[-] Please upload an image for the group');
    return;
}

  const token = localStorage.getItem('session_token')
  const formData = new FormData()
  
  // Append group data
  formData.append('name', group.value.name)
  formData.append('description', group.value.description)
  
  // Append file if selected
  if (selectedFile.value) {
    formData.append('demo[]', selectedFile.value)
  }

  try {
    const res = await axios.post(
      'http://localhost:8080/api/groups/create',
      formData,
      {
        headers: {
          'Authorization': `Bearer ${token}`,
          'Content-Type': 'multipart/form-data'
        }
      }
    )

    alert('Group created successfully!')
    router.push('/groups')
  } catch (err) {
    alert('Failed to create group.')
    console.error(err)
  }
}

// const createGroup = async () => {
//   const token = localStorage.getItem('session_token')
//   try {
//     const res = await axios.post(
//       'http://localhost:8080/api/groups/create',
//       group.value,
//       {
//         headers: {
//           Authorization: `Bearer ${token}`
//         }
//       }
//     )

//     alert('Group created successfully!')
//     router.push('/groups')
//   } catch (err) {
//     alert('Failed to create group.')
//     console.error(err)
//   }
// }
</script>

<style scoped>
.container-box{
  padding-top: 60px;
}
.create-group-container {
  max-width: 600px;
  margin: 2rem auto;
  padding: 2rem;
  background-color: #fff;
  border-radius: 10px;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.1);
}

h2 {
  text-align: center;
  margin-bottom: 1.5rem;
}

.form {
  display: flex;
  flex-direction: column;
}

.form-group {
  margin-bottom: 1rem;
}

label {
  font-weight: bold;
  display: block;
  margin-bottom: 0.5rem;
}

input,
textarea {
  width: 100%;
  padding: 0.75rem;
  border: 1px solid #ccc;
  border-radius: 6px;
  font-size: 16px;
}

.submit-button {
  margin-top: 1rem;
  padding: 0.75rem;
  background-color: black;
  color: white;
  border: none;
  border-radius: 6px;
  font-size: 16px;
  font-family: 'Sora';
  cursor: pointer;
  transition: all 0.2s ease-in-out;
}

.submit-button:hover {
  background-color: rgb(35, 35, 35);
}

.p-floatlabel {
    margin-bottom: 10px !important;
}

.p-textarea{
  background-color: white !important;
}
</style>
