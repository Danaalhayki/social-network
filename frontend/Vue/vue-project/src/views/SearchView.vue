<script setup>
import { ref, onMounted, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import MenuComponent from '@/components/MenuComponent.vue';
import UserSearch from '@/components/UserSearch.vue';

const route = useRoute();
const router = useRouter();

// Reactive data
const searchResults = ref([]);
const isLoading = ref(false);
const searchQuery = ref('');
const hasSearched = ref(false);

// Initialize search query from URL parameter
onMounted(() => {
  const queryParam = route.query.q;
  if (queryParam) {
    searchQuery.value = queryParam;
    hasSearched.value = true;
  }
});

// Watch for route changes to update search query
watch(() => route.query.q, (newQuery) => {
  if (newQuery) {
    searchQuery.value = newQuery;
    hasSearched.value = true;
  } else {
    searchQuery.value = '';
    hasSearched.value = false;
    searchResults.value = [];
  }
});

// Handle search results from UserSearch component
const handleSearchResults = (results) => {
  searchResults.value = results;
  hasSearched.value = true;
  
  // Update URL with search query
  if (searchQuery.value.trim()) {
    router.replace({ 
      path: '/search', 
      query: { q: searchQuery.value.trim() } 
    });
  }
};

// Handle user selection
const handleUserSelected = (user) => {
  // Navigation is handled by the UserSearch component
  console.log('User selected:', user);
};

// Get avatar URL
const getAvatarUrl = (avatar) => {
  if (!avatar) return '/default-avatar.jpg';
  if (avatar.startsWith('http')) return avatar;
  return `http://localhost:8080${avatar}`;
};

// Navigate to user profile
const goToProfile = (user) => {
  router.push({ path: `/profile/${user.nickname}` });
};
</script>

<template>
  <div>
    <MenuComponent />
    
    <div class="search-page">
      <div class="search-container">
        <h1>Search Users</h1>
        
        <!-- Enhanced Search Component -->
        <div class="search-input-section">
          <UserSearch 
            v-model:searchQuery="searchQuery"
            placeholder="Search for users by name, username, or email..."
            :showResults="false"
            @searchResults="handleSearchResults"
            @userSelected="handleUserSelected"
          />
        </div>

        <!-- Search Results Section -->
        <div class="search-results-section">
          <!-- Loading State -->
          <div v-if="isLoading" class="loading-state">
            <div class="loading-spinner"></div>
            <p>Searching users...</p>
          </div>

          <!-- No Search Performed Yet -->
          <div v-else-if="!hasSearched" class="no-search-state">
            <div class="search-illustration">🔍</div>
            <h3>Find other users</h3>
            <p>Search for users by their username, name, or email address to connect with them.</p>
          </div>

          <!-- No Results Found -->
          <div v-else-if="searchResults.length === 0 && hasSearched" class="no-results-state">
            <div class="no-results-illustration">😔</div>
            <h3>No users found</h3>
            <p>We couldn't find any users matching "{{ searchQuery }}". Try a different search term.</p>
          </div>

          <!-- Search Results -->
          <div v-else class="results-grid">
            <h3>Search Results ({{ searchResults.length }})</h3>
            <div class="user-cards">
              <div
                v-for="user in searchResults"
                :key="user.id"
                class="user-card"
                @click="goToProfile(user)"
              >
                <div class="user-avatar-container">
                  <img :src="getAvatarUrl(user.avatar)" alt="Avatar" class="user-avatar" />
                  <div v-if="user.is_private" class="private-badge">🔒</div>
                </div>
                
                <div class="user-info">
                  <h4 class="user-nickname">{{ user.nickname }}</h4>
                  <p class="user-name">{{ user.first_name }} {{ user.last_name }}</p>
                  <p v-if="user.email && !user.is_private" class="user-email">{{ user.email }}</p>
                  <p v-else-if="user.is_private" class="private-note">Private Profile</p>
                </div>
                
                <div class="user-actions">
                  <button class="view-profile-btn">View Profile</button>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.search-page {
  padding-top: 100px; /* Account for fixed navbar */
  min-height: 100vh;
  background-color: #f8f9fa;
}

.search-container {
  max-width: 800px;
  margin: 0 auto;
  padding: 20px;
}

h1 {
  text-align: center;
  color: #333;
  margin-bottom: 30px;
  font-size: 2.5rem;
  font-weight: 600;
}

.search-input-section {
  margin-bottom: 40px;
}

.search-results-section {
  min-height: 400px;
}

/* Loading State */
.loading-state {
  text-align: center;
  padding: 60px 20px;
}

.loading-spinner {
  width: 40px;
  height: 40px;
  border: 4px solid #f3f3f3;
  border-top: 4px solid #007bff;
  border-radius: 50%;
  animation: spin 1s linear infinite;
  margin: 0 auto 20px;
}

@keyframes spin {
  0% { transform: rotate(0deg); }
  100% { transform: rotate(360deg); }
}

/* Empty States */
.no-search-state,
.no-results-state {
  text-align: center;
  padding: 60px 20px;
  color: #666;
}

.search-illustration,
.no-results-illustration {
  font-size: 4rem;
  margin-bottom: 20px;
}

.no-search-state h3,
.no-results-state h3 {
  font-size: 1.5rem;
  margin-bottom: 10px;
  color: #333;
}

.no-search-state p,
.no-results-state p {
  font-size: 1rem;
  line-height: 1.5;
}

/* Results Grid */
.results-grid h3 {
  margin-bottom: 20px;
  color: #333;
  font-size: 1.25rem;
}

.user-cards {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 20px;
}

.user-card {
  background: white;
  border-radius: 12px;
  padding: 20px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
  cursor: pointer;
  transition: all 0.3s ease;
  border: 1px solid #e1e5e9;
}

.user-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.15);
}

.user-avatar-container {
  position: relative;
  text-align: center;
  margin-bottom: 15px;
}

.user-avatar {
  width: 80px;
  height: 80px;
  border-radius: 50%;
  object-fit: cover;
  border: 3px solid #e1e5e9;
}

.private-badge {
  position: absolute;
  top: 0;
  right: calc(50% - 50px);
  background: rgba(0, 0, 0, 0.7);
  color: white;
  padding: 4px 8px;
  border-radius: 12px;
  font-size: 0.75rem;
}

.user-info {
  text-align: center;
  margin-bottom: 15px;
}

.user-nickname {
  font-size: 1.25rem;
  font-weight: 600;
  color: #333;
  margin-bottom: 5px;
}

.user-name {
  font-size: 1rem;
  color: #666;
  margin-bottom: 5px;
}

.user-email {
  font-size: 0.875rem;
  color: #888;
}

.private-note {
  font-size: 0.875rem;
  color: #666;
  font-style: italic;
}

.user-actions {
  text-align: center;
}

.view-profile-btn {
  background: #007bff;
  color: white;
  border: none;
  padding: 8px 16px;
  border-radius: 6px;
  cursor: pointer;
  font-size: 0.875rem;
  transition: background-color 0.2s ease;
}

.view-profile-btn:hover {
  background: #0056b3;
}

/* Responsive Design */
@media (max-width: 768px) {
  .search-container {
    padding: 15px;
  }
  
  h1 {
    font-size: 2rem;
  }
  
  .user-cards {
    grid-template-columns: 1fr;
  }
}
</style>
