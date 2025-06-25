<script setup>
import { onMounted, ref, onUnmounted } from 'vue'
import MenuComponent from '@/components/MenuComponent.vue'
import GroupJoinRequests from '@/components/GroupJoinRequests.vue'
import FollowRequests from '@/components/FollowRequests.vue';
import GroupInviteRequest from '@/components/GroupInviteRequest.vue';
import GroupEventsNotification from '@/components/GroupEventsNotification.vue';
import { useNotifications } from '@/composables/useNotifications'

const { fetchInitialNotifications, initializeRealTimeNotifications, cleanupDuplicateNotifications } = useNotifications()
const isLoading = ref(true)
const isCleaningUp = ref(false)

let cleanupNotificationListener = null;

onMounted(async () => {
  console.log("🚀 notiView.vue mounted - starting notification initialization");
  try {
    // Initialize real-time notifications (handles duplicate prevention internally)
    console.log("🔄 Initializing real-time notifications...");
    cleanupNotificationListener = initializeRealTimeNotifications()

    // Fetch initial notifications
    console.log("📡 Fetching initial notifications from notiView...");
    await fetchInitialNotifications()

    // Automatically clean up duplicates on load
    console.log("🧹 Auto-cleaning duplicate notifications...");
    await cleanupDuplicateNotifications();

    console.log("✅ notiView notification initialization complete");
  } catch (error) {
    console.error('❌ Error initializing notifications in notiView:', error)
  } finally {
    console.log("🏁 notiView loading complete, setting isLoading to false");
    isLoading.value = false
  }
})

// Handle cleanup duplicates
const handleCleanupDuplicates = async () => {
  isCleaningUp.value = true;
  try {
    const success = await cleanupDuplicateNotifications();
    if (success) {
      console.log("✅ Duplicate notifications cleaned up successfully");
    } else {
      console.error("❌ Failed to clean up duplicate notifications");
    }
  } catch (error) {
    console.error("❌ Error during cleanup:", error);
  } finally {
    isCleaningUp.value = false;
  }
}

// De-register notification listener when component is unmounted
onUnmounted(() => {
  console.log("NotiView.vue unmounted. De-registering notification listener.");
  if (cleanupNotificationListener) {
    cleanupNotificationListener();
    cleanupNotificationListener = null;
  }
});
</script>

<template>
  <MenuComponent />
  <div v-if="isLoading" class="loading-container">
    <div class="loading-spinner"></div>
    <p>Loading notifications...</p>
  </div>
  <div v-else>
    <div class="cleanup-section">
      <button
        @click="handleCleanupDuplicates"
        :disabled="isCleaningUp"
        class="cleanup-button"
      >
        <span v-if="isCleaningUp">🧹 Cleaning up...</span>
        <span v-else>🧹 Clean up duplicate notifications</span>
      </button>
    </div>
    <FollowRequests />
    <GroupJoinRequests />
    <GroupInviteRequest />
    <GroupEventsNotification />
  </div>
</template>

<style scoped>
.loading-container {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  min-height: 200px;
  padding: 20px;
}

.loading-spinner {
  width: 40px;
  height: 40px;
  border: 4px solid #f3f3f3;
  border-top: 4px solid #3498db;
  border-radius: 50%;
  animation: spin 1s linear infinite;
  margin-bottom: 10px;
}

@keyframes spin {
  0% { transform: rotate(0deg); }
  100% { transform: rotate(360deg); }
}

.cleanup-section {
  padding: 20px;
  text-align: center;
  border-bottom: 1px solid #eee;
  margin-bottom: 20px;
}

.cleanup-button {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
  border: none;
  padding: 12px 24px;
  border-radius: 8px;
  font-size: 14px;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.3s ease;
  box-shadow: 0 4px 15px rgba(102, 126, 234, 0.3);
}

.cleanup-button:hover:not(:disabled) {
  transform: translateY(-2px);
  box-shadow: 0 6px 20px rgba(102, 126, 234, 0.4);
}

.cleanup-button:disabled {
  opacity: 0.6;
  cursor: not-allowed;
  transform: none;
}
</style>
