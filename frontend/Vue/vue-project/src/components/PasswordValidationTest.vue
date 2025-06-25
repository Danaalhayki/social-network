<template>
  <div class="test-container">
    <h2>Password Validation Test</h2>
    <p>This component tests the password validation functionality for user registration.</p>
    
    <div class="test-section">
      <h3>Password Validation Test Cases</h3>
      
      <div class="test-case">
        <h4>1. Minimum Length Test</h4>
        <p>Test passwords with different lengths (should require at least 8 characters)</p>
        <div class="test-inputs">
          <div class="test-input">
            <label>Short Password (7 chars):</label>
            <InputText 
              v-model="shortPassword" 
              type="password" 
              placeholder="1234567"
              @input="validateTestPassword('short')"
              :class="{ 'p-invalid': shortPasswordErrors.length > 0 }"
            />
            <div v-if="shortPasswordErrors.length > 0" class="error-messages">
              <Message v-for="error in shortPasswordErrors" :key="error" severity="error" size="small" variant="simple">
                {{ error }}
              </Message>
            </div>
          </div>
          
          <div class="test-input">
            <label>Valid Length Password (8+ chars):</label>
            <InputText 
              v-model="validLengthPassword" 
              type="password" 
              placeholder="12345678"
              @input="validateTestPassword('validLength')"
              :class="{ 'p-invalid': validLengthPasswordErrors.length > 0, 'p-valid': validLengthPassword && validLengthPasswordErrors.length === 0 }"
            />
            <div v-if="validLengthPasswordErrors.length > 0" class="error-messages">
              <Message v-for="error in validLengthPasswordErrors" :key="error" severity="error" size="small" variant="simple">
                {{ error }}
              </Message>
            </div>
            <div v-if="validLengthPassword && validLengthPasswordErrors.length === 0" class="success-message">
              <Message severity="success" size="small" variant="simple">
                Valid password length!
              </Message>
            </div>
          </div>
        </div>
      </div>

      <div class="test-case">
        <h4>2. Whitespace Test</h4>
        <p>Test passwords with spaces and whitespace characters (should be rejected)</p>
        <div class="test-inputs">
          <div class="test-input">
            <label>Password with Spaces:</label>
            <InputText 
              v-model="spacePassword" 
              type="password" 
              placeholder="pass word"
              @input="validateTestPassword('space')"
              :class="{ 'p-invalid': spacePasswordErrors.length > 0 }"
            />
            <div v-if="spacePasswordErrors.length > 0" class="error-messages">
              <Message v-for="error in spacePasswordErrors" :key="error" severity="error" size="small" variant="simple">
                {{ error }}
              </Message>
            </div>
          </div>
          
          <div class="test-input">
            <label>Password with Tab/Newline:</label>
            <InputText 
              v-model="whitespacePassword" 
              type="password" 
              placeholder="password	tab"
              @input="validateTestPassword('whitespace')"
              :class="{ 'p-invalid': whitespacePasswordErrors.length > 0 }"
            />
            <div v-if="whitespacePasswordErrors.length > 0" class="error-messages">
              <Message v-for="error in whitespacePasswordErrors" :key="error" severity="error" size="small" variant="simple">
                {{ error }}
              </Message>
            </div>
          </div>
        </div>
      </div>

      <div class="test-case">
        <h4>3. Valid Password Test</h4>
        <p>Test completely valid passwords</p>
        <div class="test-input">
          <label>Valid Password:</label>
          <InputText 
            v-model="validPassword" 
            type="password" 
            placeholder="mypassword123"
            @input="validateTestPassword('valid')"
            :class="{ 'p-valid': validPassword && validPasswordErrors.length === 0 }"
          />
          <div v-if="validPassword && validPasswordErrors.length === 0" class="success-message">
            <Message severity="success" size="small" variant="simple">
              Perfect! This password meets all requirements.
            </Message>
          </div>
        </div>
      </div>

      <div class="test-case">
        <h4>4. Password Confirmation Test</h4>
        <p>Test password confirmation matching</p>
        <div class="test-inputs">
          <div class="test-input">
            <label>Password:</label>
            <InputText 
              v-model="confirmTestPassword" 
              type="password" 
              placeholder="testpassword"
              @input="validatePasswordConfirmation"
            />
          </div>
          
          <div class="test-input">
            <label>Confirm Password:</label>
            <InputText 
              v-model="confirmTestPasswordConfirm" 
              type="password" 
              placeholder="testpassword"
              @input="validatePasswordConfirmation"
              :class="{ 'p-invalid': confirmTestPasswordConfirm && confirmationError, 'p-valid': confirmTestPasswordConfirm && !confirmationError && confirmTestPassword === confirmTestPasswordConfirm }"
            />
            <div v-if="confirmationError" class="error-messages">
              <Message severity="error" size="small" variant="simple">
                {{ confirmationError }}
              </Message>
            </div>
            <div v-if="confirmTestPasswordConfirm && !confirmationError && confirmTestPassword === confirmTestPasswordConfirm" class="success-message">
              <Message severity="success" size="small" variant="simple">
                Passwords match!
              </Message>
            </div>
          </div>
        </div>
      </div>
    </div>

    <div class="test-section">
      <h3>Backend Validation Test</h3>
      <p>Test the backend validation by attempting registration with invalid passwords</p>
      
      <div class="backend-test">
        <Button @click="testBackendShortPassword" label="Test Backend with Short Password" severity="danger" />
        <Button @click="testBackendSpacePassword" label="Test Backend with Space Password" severity="danger" />
        <Button @click="testBackendValidPassword" label="Test Backend with Valid Password" severity="success" />
        
        <div v-if="backendTestResult" class="test-result">
          <h4>Backend Test Result:</h4>
          <pre>{{ backendTestResult }}</pre>
        </div>
      </div>
    </div>

    <div class="test-section">
      <h3>Real Registration Form Test</h3>
      <p>Test the actual registration form with password validation</p>
      <Button @click="goToRegistration" label="Go to Registration Page" />
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import InputText from 'primevue/inputtext'
import Message from 'primevue/message'
import Button from 'primevue/button'
import axios from 'axios'
import { useRouter } from 'vue-router'

const router = useRouter()

// Test passwords
const shortPassword = ref('')
const validLengthPassword = ref('')
const spacePassword = ref('')
const whitespacePassword = ref('')
const validPassword = ref('')
const confirmTestPassword = ref('')
const confirmTestPasswordConfirm = ref('')

// Error states
const shortPasswordErrors = ref([])
const validLengthPasswordErrors = ref([])
const spacePasswordErrors = ref([])
const whitespacePasswordErrors = ref([])
const validPasswordErrors = ref([])
const confirmationError = ref('')
const backendTestResult = ref('')

// Password validation function (same as in RegisterUser.vue)
const validatePassword = (password) => {
  const errors = []
  
  // Check minimum length
  if (password.length < 8) {
    errors.push('Password must be at least 8 characters long')
  }
  
  // Check for whitespace
  if (/\s/.test(password)) {
    errors.push('Password cannot contain spaces or whitespace')
  }
  
  return errors
}

// Test validation functions
const validateTestPassword = (type) => {
  switch (type) {
    case 'short':
      shortPasswordErrors.value = validatePassword(shortPassword.value)
      break
    case 'validLength':
      validLengthPasswordErrors.value = validatePassword(validLengthPassword.value)
      break
    case 'space':
      spacePasswordErrors.value = validatePassword(spacePassword.value)
      break
    case 'whitespace':
      whitespacePasswordErrors.value = validatePassword(whitespacePassword.value)
      break
    case 'valid':
      validPasswordErrors.value = validatePassword(validPassword.value)
      break
  }
}

const validatePasswordConfirmation = () => {
  if (!confirmTestPasswordConfirm.value) {
    confirmationError.value = ''
    return
  }
  
  if (confirmTestPassword.value !== confirmTestPasswordConfirm.value) {
    confirmationError.value = 'Passwords do not match'
  } else {
    confirmationError.value = ''
  }
}

// Backend testing functions
const testBackendShortPassword = async () => {
  try {
    const formData = new FormData()
    formData.append('email', 'test@gmail.com')
    formData.append('password', '1234567') // 7 characters
    formData.append('firstName', 'Test')
    formData.append('lastName', 'User')
    formData.append('dateOfBirth', '1990-01-01')
    formData.append('nickname', 'testuser')
    formData.append('about', 'Test user')
    formData.append('isPrivate', 'Public')
    
    const response = await axios.post('http://localhost:8080/api/register', formData, {
      headers: { 'Content-Type': 'multipart/form-data' }
    })
    
    backendTestResult.value = 'Unexpected success: ' + JSON.stringify(response.data)
  } catch (error) {
    backendTestResult.value = 'Expected error: ' + (error.response?.data || error.message)
  }
}

const testBackendSpacePassword = async () => {
  try {
    const formData = new FormData()
    formData.append('email', 'test2@gmail.com')
    formData.append('password', 'pass word') // Contains space
    formData.append('firstName', 'Test')
    formData.append('lastName', 'User')
    formData.append('dateOfBirth', '1990-01-01')
    formData.append('nickname', 'testuser2')
    formData.append('about', 'Test user')
    formData.append('isPrivate', 'Public')
    
    const response = await axios.post('http://localhost:8080/api/register', formData, {
      headers: { 'Content-Type': 'multipart/form-data' }
    })
    
    backendTestResult.value = 'Unexpected success: ' + JSON.stringify(response.data)
  } catch (error) {
    backendTestResult.value = 'Expected error: ' + (error.response?.data || error.message)
  }
}

const testBackendValidPassword = async () => {
  try {
    const formData = new FormData()
    formData.append('email', 'test3@gmail.com')
    formData.append('password', 'validpassword123') // Valid password
    formData.append('firstName', 'Test')
    formData.append('lastName', 'User')
    formData.append('dateOfBirth', '1990-01-01')
    formData.append('nickname', 'testuser3')
    formData.append('about', 'Test user')
    formData.append('isPrivate', 'Public')
    
    const response = await axios.post('http://localhost:8080/api/register', formData, {
      headers: { 'Content-Type': 'multipart/form-data' }
    })
    
    backendTestResult.value = 'Success: ' + JSON.stringify(response.data)
  } catch (error) {
    backendTestResult.value = 'Error: ' + (error.response?.data || error.message)
  }
}

const goToRegistration = () => {
  router.push('/register')
}
</script>

<style scoped>
.test-container {
  padding: 20px;
  max-width: 900px;
  margin: 0 auto;
}

.test-section {
  margin-bottom: 30px;
  padding: 20px;
  border: 1px solid #ddd;
  border-radius: 8px;
  background-color: #f9f9f9;
}

.test-case {
  margin-bottom: 25px;
  padding: 15px;
  border: 1px solid #e0e0e0;
  border-radius: 6px;
  background-color: white;
}

.test-case h4 {
  margin-top: 0;
  color: #333;
}

.test-inputs {
  display: flex;
  flex-direction: column;
  gap: 15px;
}

.test-input {
  display: flex;
  flex-direction: column;
  gap: 5px;
}

.test-input label {
  font-weight: bold;
  color: #555;
}

.error-messages, .success-message {
  margin-top: 5px;
}

.backend-test {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.test-result {
  margin-top: 15px;
  padding: 10px;
  background-color: #f8f9fa;
  border: 1px solid #dee2e6;
  border-radius: 4px;
}

.test-result pre {
  margin: 0;
  white-space: pre-wrap;
  word-wrap: break-word;
}

.p-invalid {
  border-color: #dc3545 !important;
}

.p-valid {
  border-color: #28a745 !important;
}
</style>
