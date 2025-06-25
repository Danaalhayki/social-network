<template>
  <div class="test-container">
    <h2>Text Overflow Test Component</h2>
    <p>This component tests various text overflow scenarios to ensure our fixes work correctly.</p>
    
    <div class="test-section">
      <h3>1. Input Text Fields</h3>
      <div class="test-item">
        <label>Normal Input:</label>
        <InputText v-model="normalText" placeholder="Type some very long text here to test overflow behavior..." />
      </div>
      
      <div class="test-item">
        <label>Small Container Input:</label>
        <div class="small-container">
          <InputText v-model="smallContainerText" placeholder="This input is in a small container..." />
        </div>
      </div>
    </div>

    <div class="test-section">
      <h3>2. Textarea Fields</h3>
      <div class="test-item">
        <label>Normal Textarea:</label>
        <Textarea v-model="textareaText" rows="3" placeholder="Type multiple lines of very long text here to test how the textarea handles overflow and word wrapping..." />
      </div>
      
      <div class="test-item">
        <label>Auto-resize Textarea:</label>
        <Textarea v-model="autoResizeText" autoResize rows="2" placeholder="This textarea auto-resizes..." />
      </div>
    </div>

    <div class="test-section">
      <h3>3. MultiSelect and Select</h3>
      <div class="test-item">
        <label>MultiSelect with long options:</label>
        <MultiSelect 
          v-model="selectedOptions" 
          :options="longOptions" 
          optionLabel="name" 
          placeholder="Select options with very long names..."
          multiple
        />
      </div>
    </div>

    <div class="test-section">
      <h3>4. Responsive Test</h3>
      <div class="responsive-container">
        <InputText v-model="responsiveText" placeholder="Resize window to test responsive behavior..." />
      </div>
    </div>

    <div class="test-section">
      <h3>5. Chat-like Input</h3>
      <div class="chat-input-container">
        <input v-model="chatText" placeholder="Type a very long message here to test chat input overflow..." />
        <button>Send</button>
      </div>
    </div>

    <div class="test-section">
      <h3>6. Message Display</h3>
      <div class="message-container">
        <div class="message-content">
          {{ longMessage }}
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import InputText from 'primevue/inputtext'
import Textarea from 'primevue/textarea'
import MultiSelect from 'primevue/multiselect'

const normalText = ref('')
const smallContainerText = ref('')
const textareaText = ref('')
const autoResizeText = ref('')
const selectedOptions = ref([])
const responsiveText = ref('')
const chatText = ref('')

const longOptions = ref([
  { name: 'This is a very long option name that should test text overflow behavior in dropdowns', value: 'option1' },
  { name: 'Another extremely long option name to test how the component handles overflow', value: 'option2' },
  { name: 'Short option', value: 'option3' },
  { name: 'Yet another incredibly long option name that goes on and on and on', value: 'option4' }
])

const longMessage = ref('This is a very long message that should test how message content is displayed and whether it properly wraps within its container without overflowing outside the designated area. It should break words appropriately and maintain proper spacing.')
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

.test-item {
  margin-bottom: 15px;
}

.test-item label {
  display: block;
  margin-bottom: 5px;
  font-weight: bold;
}

.small-container {
  width: 200px;
  border: 2px solid #ff6b6b;
  padding: 10px;
  background-color: #ffe0e0;
}

.responsive-container {
  width: 100%;
  max-width: 300px;
  border: 2px solid #4ecdc4;
  padding: 10px;
  background-color: #e0f7f7;
}

.chat-input-container {
  display: flex;
  gap: 10px;
  padding: 10px;
  border: 1px solid #ddd;
  border-radius: 8px;
  background-color: white;
}

.chat-input-container input {
  flex: 1;
  padding: 10px;
  border: 1px solid #ccc;
  border-radius: 4px;
}

.chat-input-container button {
  padding: 10px 20px;
  background-color: #007bff;
  color: white;
  border: none;
  border-radius: 4px;
  cursor: pointer;
}

.message-container {
  max-width: 300px;
  border: 2px solid #6c5ce7;
  padding: 10px;
  background-color: #f0efff;
}

.message-content {
  padding: 10px;
  background-color: #ddd6fe;
  border-radius: 8px;
}
</style>
