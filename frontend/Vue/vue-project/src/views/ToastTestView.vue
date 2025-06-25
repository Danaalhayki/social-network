<template>
  <div class="toast-test">
    <h1>🍞 Toast Notification Test</h1>
    
    <div class="test-section">
      <h3>Direct Toast Tests</h3>
      <p>These buttons test the toast notification system directly.</p>
      
      <button @click="testBasicToast" class="test-btn">Test Basic Toast</button>
      <button @click="testFollowRequestToast" class="test-btn">Test Follow Request Toast</button>
      <button @click="testNotificationFunction" class="test-btn">Test Notification Function</button>
      <button @click="testWebSocketSimulation" class="test-btn">Test WebSocket Simulation</button>
    </div>

    <div class="test-section">
      <h3>Notification System Tests</h3>
      <button @click="testAddNotification" class="test-btn">Test addNotification()</button>
      <button @click="testShowToastNotification" class="test-btn">Test showToastNotification()</button>
      <button @click="checkNotificationService" class="test-btn">Check Notification Service</button>
    </div>

    <div class="test-section">
      <h3>Debug Info</h3>
      <div class="debug-log">
        <div v-for="(log, index) in debugLogs" :key="index" :class="['log-entry', log.type]">
          [{{ log.time }}] {{ log.message }}
        </div>
      </div>
      <button @click="clearLogs" class="test-btn">Clear Logs</button>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useToast } from 'primevue/usetoast'
import { useNotifications } from '@/composables/useNotifications'
import { notificationService } from '@/services/notificationService'

const toast = useToast()
const { addNotification, showToastNotification } = useNotifications()
const debugLogs = ref([])

function log(message, type = 'info') {
  debugLogs.value.push({
    time: new Date().toLocaleTimeString(),
    message,
    type
  })
}

function clearLogs() {
  debugLogs.value = []
}

function testBasicToast() {
  log('Testing basic toast...', 'info')
  try {
    toast.add({
      severity: 'info',
      summary: 'Test Toast',
      detail: 'This is a basic test toast notification',
      life: 5000,
      closable: true
    })
    log('✅ Basic toast added successfully', 'success')
  } catch (error) {
    log(`❌ Basic toast failed: ${error.message}`, 'error')
  }
}

function testFollowRequestToast() {
  log('Testing follow request toast...', 'info')
  try {
    toast.add({
      severity: 'info',
      summary: 'Follow Request',
      detail: 'testuser1 wants to follow you',
      life: 5000,
      closable: true
    })
    log('✅ Follow request toast added successfully', 'success')
  } catch (error) {
    log(`❌ Follow request toast failed: ${error.message}`, 'error')
  }
}

function testNotificationFunction() {
  log('Testing notification function...', 'info')
  try {
    const mockNotification = {
      type: 'follow_request',
      user_nickname: 'testuser1',
      message: 'testuser1 wants to follow you',
      sender_id: 1,
      seen: false,
      created_at: new Date().toISOString()
    }
    
    showToastNotification(mockNotification)
    log('✅ Notification function called successfully', 'success')
  } catch (error) {
    log(`❌ Notification function failed: ${error.message}`, 'error')
  }
}

function testWebSocketSimulation() {
  log('Testing WebSocket simulation...', 'info')
  try {
    const mockNotification = {
      id: 999,
      sender_id: 1,
      type: 'follow_request',
      message: 'testuser1 wants to follow you',
      user_nickname: 'testuser1',
      seen: false,
      created_at: new Date().toISOString()
    }
    
    // Simulate what happens when WebSocket receives a message
    addNotification(mockNotification)
    log('✅ WebSocket simulation completed', 'success')
  } catch (error) {
    log(`❌ WebSocket simulation failed: ${error.message}`, 'error')
  }
}

function testAddNotification() {
  log('Testing addNotification directly...', 'info')
  try {
    const mockNotification = {
      id: Math.floor(Math.random() * 1000),
      sender_id: 1,
      type: 'follow_request',
      message: 'Direct test notification',
      user_nickname: 'DirectTestUser',
      seen: false,
      created_at: new Date().toISOString()
    }
    
    addNotification(mockNotification)
    log('✅ addNotification called successfully', 'success')
  } catch (error) {
    log(`❌ addNotification failed: ${error.message}`, 'error')
  }
}

function testShowToastNotification() {
  log('Testing showToastNotification directly...', 'info')
  try {
    const mockNotification = {
      type: 'follow_request',
      user_nickname: 'DirectToastTest',
      message: 'Direct toast test message'
    }
    
    showToastNotification(mockNotification)
    log('✅ showToastNotification called successfully', 'success')
  } catch (error) {
    log(`❌ showToastNotification failed: ${error.message}`, 'error')
  }
}

function checkNotificationService() {
  log('Checking notification service...', 'info')
  try {
    log(`Connection status: ${notificationService.getConnectionStatus()}`, 'info')
    log(`Callbacks count: ${notificationService.callbacks ? notificationService.callbacks.length : 'undefined'}`, 'info')
    log(`Socket state: ${notificationService.socket ? notificationService.socket.readyState : 'no socket'}`, 'info')
    log('✅ Notification service check completed', 'success')
  } catch (error) {
    log(`❌ Notification service check failed: ${error.message}`, 'error')
  }
}

onMounted(() => {
  log('Toast test view mounted', 'info')
  log('Toast service available: ' + !!toast, 'info')
  log('Notification functions available: ' + !!(addNotification && showToastNotification), 'info')
})
</script>

<style scoped>
.toast-test {
  max-width: 800px;
  margin: 0 auto;
  padding: 20px;
}

.test-section {
  background: #f8f9fa;
  padding: 20px;
  border-radius: 8px;
  margin-bottom: 20px;
}

.test-btn {
  background: #007bff;
  color: white;
  border: none;
  padding: 10px 15px;
  border-radius: 4px;
  cursor: pointer;
  margin: 5px;
}

.test-btn:hover {
  background: #0056b3;
}

.debug-log {
  background: white;
  border: 1px solid #ddd;
  border-radius: 4px;
  padding: 10px;
  height: 200px;
  overflow-y: auto;
  font-family: monospace;
  font-size: 12px;
  margin: 10px 0;
}

.log-entry {
  margin: 2px 0;
  padding: 2px 4px;
  border-radius: 2px;
}

.log-entry.info {
  background: #e7f3ff;
}

.log-entry.success {
  background: #d4edda;
}

.log-entry.error {
  background: #f8d7da;
}
</style>
