<template>
  <div class="test-container">
    <h2>Event Date Validation Test</h2>
    <p>This component tests the date validation functionality for event creation.</p>
    
    <div class="test-section">
      <h3>Test Cases</h3>
      
      <div class="test-case">
        <h4>1. Past Date Test</h4>
        <p>Try to select a date in the past - should show error</p>
        <DatePicker 
          v-model="pastDate" 
          placeholder="Select Past Date" 
          showTime
          hourFormat="24"
          :showIcon="true"
          :minDate="minDate"
          @date-select="validatePastDate"
          :class="{ 'p-invalid': pastDateError }"
        />
        <Message v-if="pastDateError" severity="error" size="small" variant="simple">
          {{ pastDateError }}
        </Message>
      </div>

      <div class="test-case">
        <h4>2. Current Time Test</h4>
        <p>Try to select current time - should show error (needs 1 hour buffer)</p>
        <DatePicker 
          v-model="currentDate" 
          placeholder="Select Current Time" 
          showTime
          hourFormat="24"
          :showIcon="true"
          :minDate="minDate"
          @date-select="validateCurrentDate"
          :class="{ 'p-invalid': currentDateError }"
        />
        <Message v-if="currentDateError" severity="error" size="small" variant="simple">
          {{ currentDateError }}
        </Message>
      </div>

      <div class="test-case">
        <h4>3. Valid Future Date Test</h4>
        <p>Select a date at least 1 hour from now - should be valid</p>
        <DatePicker 
          v-model="futureDate" 
          placeholder="Select Future Date" 
          showTime
          hourFormat="24"
          :showIcon="true"
          :minDate="minDate"
          @date-select="validateFutureDate"
          :class="{ 'p-invalid': futureDateError, 'p-valid': futureDateValid }"
        />
        <Message v-if="futureDateError" severity="error" size="small" variant="simple">
          {{ futureDateError }}
        </Message>
        <Message v-if="futureDateValid" severity="success" size="small" variant="simple">
          Valid date selected!
        </Message>
      </div>

      <div class="test-case">
        <h4>4. Far Future Date Test</h4>
        <p>Try to select a date more than 2 years from now - should show error</p>
        <DatePicker 
          v-model="farFutureDate" 
          placeholder="Select Far Future Date" 
          showTime
          hourFormat="24"
          :showIcon="true"
          :minDate="minDate"
          @date-select="validateFarFutureDate"
          :class="{ 'p-invalid': farFutureDateError }"
        />
        <Message v-if="farFutureDateError" severity="error" size="small" variant="simple">
          {{ farFutureDateError }}
        </Message>
      </div>
    </div>

    <div class="test-section">
      <h3>Backend Validation Test</h3>
      <p>Test the backend validation by attempting to create an event with invalid dates</p>
      
      <div class="backend-test">
        <Button @click="testBackendPastDate" label="Test Backend with Past Date" severity="danger" />
        <Button @click="testBackendValidDate" label="Test Backend with Valid Date" severity="success" />
        
        <div v-if="backendTestResult" class="test-result">
          <h4>Backend Test Result:</h4>
          <pre>{{ backendTestResult }}</pre>
        </div>
      </div>
    </div>

    <div class="test-section">
      <h3>Current Time Info</h3>
      <p><strong>Current Time:</strong> {{ currentTime }}</p>
      <p><strong>Minimum Valid Time:</strong> {{ minValidTime }}</p>
      <p><strong>Maximum Valid Time:</strong> {{ maxValidTime }}</p>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import DatePicker from 'primevue/datepicker'
import Message from 'primevue/message'
import Button from 'primevue/button'
import axios from 'axios'

// Reactive data
const pastDate = ref('')
const currentDate = ref('')
const futureDate = ref('')
const farFutureDate = ref('')
const currentTime = ref('')
const backendTestResult = ref('')

// Error states
const pastDateError = ref('')
const currentDateError = ref('')
const futureDateError = ref('')
const futureDateValid = ref(false)
const farFutureDateError = ref('')

// Computed properties
const minDate = computed(() => {
  const today = new Date()
  today.setHours(0, 0, 0, 0)
  return today
})

const minValidTime = computed(() => {
  const oneHourFromNow = new Date()
  oneHourFromNow.setHours(oneHourFromNow.getHours() + 1)
  return oneHourFromNow.toLocaleString()
})

const maxValidTime = computed(() => {
  const twoYearsFromNow = new Date()
  twoYearsFromNow.setFullYear(twoYearsFromNow.getFullYear() + 2)
  return twoYearsFromNow.toLocaleString()
})

// Validation functions
const validatePastDate = () => {
  if (!pastDate.value) return
  
  const selectedDate = new Date(pastDate.value)
  const now = new Date()
  
  if (selectedDate < now) {
    pastDateError.value = 'Past date detected - validation working correctly!'
  } else {
    pastDateError.value = ''
  }
}

const validateCurrentDate = () => {
  if (!currentDate.value) return
  
  const selectedDate = new Date(currentDate.value)
  const oneHourFromNow = new Date()
  oneHourFromNow.setHours(oneHourFromNow.getHours() + 1)
  
  if (selectedDate < oneHourFromNow) {
    currentDateError.value = 'Date too close to current time - validation working correctly!'
  } else {
    currentDateError.value = ''
  }
}

const validateFutureDate = () => {
  if (!futureDate.value) return
  
  const selectedDate = new Date(futureDate.value)
  const now = new Date()
  const oneHourFromNow = new Date(now.getTime() + 60 * 60 * 1000)
  const twoYearsFromNow = new Date()
  twoYearsFromNow.setFullYear(twoYearsFromNow.getFullYear() + 2)
  
  if (selectedDate < oneHourFromNow) {
    futureDateError.value = 'Date too close to current time'
    futureDateValid.value = false
  } else if (selectedDate > twoYearsFromNow) {
    futureDateError.value = 'Date too far in the future'
    futureDateValid.value = false
  } else {
    futureDateError.value = ''
    futureDateValid.value = true
  }
}

const validateFarFutureDate = () => {
  if (!farFutureDate.value) return
  
  const selectedDate = new Date(farFutureDate.value)
  const twoYearsFromNow = new Date()
  twoYearsFromNow.setFullYear(twoYearsFromNow.getFullYear() + 2)
  
  if (selectedDate > twoYearsFromNow) {
    farFutureDateError.value = 'Far future date detected - validation working correctly!'
  } else {
    farFutureDateError.value = ''
  }
}

// Backend testing functions
const testBackendPastDate = async () => {
  try {
    const pastDateTime = new Date()
    pastDateTime.setDate(pastDateTime.getDate() - 1) // Yesterday
    
    const response = await axios.post('http://localhost:8080/api/groups/events/create', {
      group_id: 1, // Assuming group ID 1 exists
      title: 'Test Past Date Event',
      description: 'This should fail validation',
      datetime: pastDateTime.toISOString()
    }, {
      headers: { Authorization: `Bearer ${localStorage.getItem('session_token')}` }
    })
    
    backendTestResult.value = 'Unexpected success: ' + JSON.stringify(response.data)
  } catch (error) {
    backendTestResult.value = 'Expected error: ' + (error.response?.data || error.message)
  }
}

const testBackendValidDate = async () => {
  try {
    const validDateTime = new Date()
    validDateTime.setHours(validDateTime.getHours() + 2) // 2 hours from now
    
    const response = await axios.post('http://localhost:8080/api/groups/events/create', {
      group_id: 1, // Assuming group ID 1 exists
      title: 'Test Valid Date Event',
      description: 'This should pass validation',
      datetime: validDateTime.toISOString()
    }, {
      headers: { Authorization: `Bearer ${localStorage.getItem('session_token')}` }
    })
    
    backendTestResult.value = 'Success: ' + JSON.stringify(response.data)
  } catch (error) {
    backendTestResult.value = 'Error: ' + (error.response?.data || error.message)
  }
}

// Update current time
const updateCurrentTime = () => {
  currentTime.value = new Date().toLocaleString()
}

let timeInterval

onMounted(() => {
  updateCurrentTime()
  timeInterval = setInterval(updateCurrentTime, 1000)
})

onUnmounted(() => {
  if (timeInterval) {
    clearInterval(timeInterval)
  }
})
</script>

<style scoped>
.test-container {
  padding: 20px;
  max-width: 800px;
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
  margin-bottom: 20px;
  padding: 15px;
  border: 1px solid #e0e0e0;
  border-radius: 6px;
  background-color: white;
}

.test-case h4 {
  margin-top: 0;
  color: #333;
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
  border-color: #e24c4c !important;
}

.p-valid {
  border-color: #28a745 !important;
}
</style>
