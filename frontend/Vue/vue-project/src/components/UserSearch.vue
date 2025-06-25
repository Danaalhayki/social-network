<script setup>
import { ref, watch, onMounted } from 'vue';
import axios from 'axios';
import { useRouter } from 'vue-router';

const router = useRouter();

// Component props
const props = defineProps({
  placeholder: {
    type: String,
    default: 'Search users...'
  },
  showResults: {
    type: Boolean,
    default: true
  },
  maxResults: {
    type: Number,
    default: 10
  }
});

// Component emits
const emit = defineEmits(['userSelected', 'searchResults']);

// Reactive data
const searchQuery = ref('');
const searchResults = ref([]);
const isLoading = ref(false);
const error = ref(null);
const showDropdown = ref(false);
const searchTimeout = ref(null);

// Debounced search function
const performSearch = async (query) => {
  if (!query || query.trim().length < 1) {
    searchResults.value = [];
    showDropdown.value = false;
    emit('searchResults', []);
    error.value = null;
    return;
  }

  // Validate query length
  const trimmedQuery = query.trim();
  if (trimmedQuery.length > 100) {
    error.value = 'Search query is too long';
    searchResults.value = [];
    showDropdown.value = false;
    emit('searchResults', []);
    return;
  }

  isLoading.value = true;
  error.value = null;

  try {
    const token = localStorage.getItem('session_token');
    if (!token) {
      await router.push('/login');
      return;
    }

    const response = await axios.get(`http://localhost:8080/api/users/search?q=${encodeURIComponent(query.trim())}`, {
      headers: {
        'Authorization': `Bearer ${token}`
      }
    });

    searchResults.value = response.data || [];
    showDropdown.value = props.showResults && searchResults.value.length > 0;
    emit('searchResults', searchResults.value);
  } catch (err) {
    console.error('Search error:', err);

    // Handle different types of errors
    if (err.response?.status === 401) {
      error.value = 'Please log in to search users';
      await router.push('/login');
    } else if (err.response?.status === 400) {
      error.value = 'Invalid search query';
    } else if (err.response?.status >= 500) {
      error.value = 'Search service temporarily unavailable';
    } else if (err.code === 'NETWORK_ERROR' || !navigator.onLine) {
      error.value = 'Please check your internet connection';
    } else {
      error.value = 'Failed to search users';
    }

    searchResults.value = [];
    showDropdown.value = false;
    emit('searchResults', []);
  } finally {
    isLoading.value = false;
  }
};

// Watch for search query changes with debouncing
watch(searchQuery, (newQuery) => {
  // Clear previous timeout
  if (searchTimeout.value) {
    clearTimeout(searchTimeout.value);
  }

  // Set new timeout for debounced search
  searchTimeout.value = setTimeout(() => {
    performSearch(newQuery);
  }, 300); // 300ms debounce
});

// Handle user selection
const selectUser = (user) => {
  emit('userSelected', user);
  showDropdown.value = false;
  // Navigate to user profile
  router.push({ path: `/profile/${user.nickname}` });
};

// Handle input focus
const onInputFocus = () => {
  if (searchResults.value.length > 0 && props.showResults) {
    showDropdown.value = true;
  }
};

// Handle input blur (with delay to allow clicks)
const onInputBlur = () => {
  setTimeout(() => {
    showDropdown.value = false;
  }, 200);
};

// Clear search
const clearSearch = () => {
  searchQuery.value = '';
  searchResults.value = [];
  showDropdown.value = false;
  emit('searchResults', []);
};

// Get avatar URL
const getAvatarUrl = (avatar) => {
  if (!avatar) return '/default-avatar.jpg';
  if (avatar.startsWith('http')) return avatar;
  return `http://localhost:8080${avatar}`;
};

// Cleanup on unmount
onMounted(() => {
  return () => {
    if (searchTimeout.value) {
      clearTimeout(searchTimeout.value);
    }
  };
});
</script>

<template>
  <div class="user-search">
    <div class="search-input-container">
      <input
        v-model="searchQuery"
        type="text"
        :placeholder="placeholder"
        class="search-input"
        @focus="onInputFocus"
        @blur="onInputBlur"
      />
      <div class="search-icons">
        <div v-if="isLoading" class="loading-spinner"></div>
        <button v-else-if="searchQuery" @click="clearSearch" class="clear-button">
          ✕
        </button>
        <div v-else class="search-icon">🔍</div>
      </div>
    </div>

    <!-- Search Results Dropdown -->
    <div v-if="showDropdown && props.showResults" class="search-results">
      <div v-if="error" class="error-message">
        {{ error }}
      </div>
      <div v-else-if="searchResults.length === 0 && searchQuery.trim()" class="no-results">
        No users found for "{{ searchQuery }}"
      </div>
      <div v-else class="results-list">
        <div
          v-for="user in searchResults.slice(0, maxResults)"
          :key="user.id"
          class="result-item"
          @click="selectUser(user)"
        >
          <img :src="getAvatarUrl(user.avatar)" alt="Avatar" class="user-avatar" />
          <div class="user-info">
            <div class="user-name">
              <strong>{{ user.nickname }}</strong>
            </div>
            <div class="user-details">
              {{ user.first_name }} {{ user.last_name }}
              <span v-if="user.email && !user.is_private" class="user-email">
                • {{ user.email }}
              </span>
            </div>
          </div>
          <div v-if="user.is_private" class="private-badge">🔒</div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.user-search {
  position: relative;
  width: 100%;
  max-width: 400px;
}

.search-input-container {
  position: relative;
  display: flex;
  align-items: center;
}

.search-input {
  width: 100%;
  padding: 10px 40px 10px 15px;
  border: 2px solid #e1e5e9;
  border-radius: 25px;
  font-size: 14px;
  outline: none;
  transition: border-color 0.3s ease;
}

.search-input:focus {
  border-color: #007bff;
}

.search-icons {
  position: absolute;
  right: 15px;
  display: flex;
  align-items: center;
}

.loading-spinner {
  width: 16px;
  height: 16px;
  border: 2px solid #f3f3f3;
  border-top: 2px solid #007bff;
  border-radius: 50%;
  animation: spin 1s linear infinite;
}

@keyframes spin {
  0% { transform: rotate(0deg); }
  100% { transform: rotate(360deg); }
}

.clear-button {
  background: none;
  border: none;
  font-size: 16px;
  cursor: pointer;
  color: #666;
  padding: 0;
  width: 16px;
  height: 16px;
  display: flex;
  align-items: center;
  justify-content: center;
}

.clear-button:hover {
  color: #333;
}

.search-icon {
  color: #666;
  font-size: 16px;
}

.search-results {
  position: absolute;
  top: 100%;
  left: 0;
  right: 0;
  background: white;
  border: 1px solid #e1e5e9;
  border-radius: 8px;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
  z-index: 1000;
  max-height: 300px;
  overflow-y: auto;
  margin-top: 5px;
}

.error-message {
  padding: 15px;
  color: #dc3545;
  text-align: center;
  font-size: 14px;
}

.no-results {
  padding: 15px;
  color: #666;
  text-align: center;
  font-size: 14px;
}

.results-list {
  padding: 5px 0;
}

.result-item {
  display: flex;
  align-items: center;
  padding: 10px 15px;
  cursor: pointer;
  transition: background-color 0.2s ease;
  border-bottom: 1px solid #f8f9fa;
}

.result-item:hover {
  background-color: #f8f9fa;
}

.result-item:last-child {
  border-bottom: none;
}

.user-avatar {
  width: 40px;
  height: 40px;
  border-radius: 50%;
  object-fit: cover;
  margin-right: 12px;
  border: 2px solid #e1e5e9;
}

.user-info {
  flex: 1;
  min-width: 0;
}

.user-name {
  font-size: 14px;
  margin-bottom: 2px;
}

.user-details {
  font-size: 12px;
  color: #666;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.user-email {
  color: #888;
}

.private-badge {
  font-size: 12px;
  color: #666;
  margin-left: 8px;
}
</style>
