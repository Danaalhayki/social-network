<script setup>
import Menubar from 'primevue/menubar';
import Badge from 'primevue/badge';
import { ref, onMounted, onUnmounted } from 'vue';
import { useRouter } from 'vue-router';
import axios from 'axios';
import { useNotifications } from '@/composables/useNotifications';
import { notificationService } from '@/services/notificationService';
import UserSearch from './UserSearch.vue';

// Initialize notifications
const { unreadCount, hasUnreadNotifications, getChatNotificationCount, fetchInitialNotifications, initializeRealTimeNotifications, cleanupNotifications } = useNotifications()

let cleanupNotificationListener = null; // Declare a variable to hold the cleanup function

// Initialize the navbar items
const items = ref([
  {
    label: 'Home',
    route: '/',
  },
  {
    label: 'Notifications',
    route: '/notification',
    badge: unreadCount,
    class: 'notification-menu-item'
  },
  {
    label: 'Chat',
    route: '/chat',
    badge: getChatNotificationCount,
    class: 'chat-menu-item'
  },
  {
    label: 'Search',
    route: '/search',
  },
  {
    label: 'Groups',
    route: '/groups',
  },
  {
    label: 'Logout',
    command: async () => {
      await handleLogout();
    },
  },
]);

// User profile data
const userProfile = ref(null);
const avatarUrl = ref(''); // To store the avatar image URL
const router = useRouter();

// Fetch user profile on mount
onMounted(async () => {
  const token = localStorage.getItem('session_token');
  if (!token) {
    return;
  }

  try {
    const response = await axios.get('http://localhost:8080/api/profile', {
      headers: {
        Authorization: `Bearer ${token}`,
      },
    });
    userProfile.value = response.data;
    avatarUrl.value = userProfile.value.avatar || 'bh-module-2/Social-network/Social-network/backend/pkg/db/Img/Avatars/default_avatar.jpg';

    // Initialize notifications (the composable handles duplicate prevention internally)
    await fetchInitialNotifications();
    cleanupNotificationListener = initializeRealTimeNotifications();
  } catch (error) {
    console.error('Error fetching user profile:', error);
  }
});

// De-register notification listener when component is unmounted
onUnmounted(() => {
  console.log("MenuComponent unmounted. De-registering notification listener.");
  if (cleanupNotificationListener) {
    cleanupNotificationListener(); // Call the cleanup function
    cleanupNotificationListener = null; // Clear the reference
  }
});

// Handle logout
const handleLogout = async () => {
  try {
    const token = localStorage.getItem('session_token');
    if (token) {
      await axios.post('http://localhost:8080/api/logout', {}, {
        headers: {
          Authorization: `Bearer ${token}`,
        },
      });
    }
  } catch (error) {
    console.error('Error during logout:', error);
  } finally {
    // Clean up notifications
    cleanupNotifications();
    
    // Clear local storage and redirect
    localStorage.removeItem('session_token');
    router.push('/login');
  }
};

</script>

<template>
  <Menubar :model="items">
    <!-- Start Slot: Logo and Search -->
    <template #start>
      <div class="navbar-start flex items-center gap-4">
        <!-- Logo -->
        <router-link :to="{ path: '/' }" class="flex items-center">
            <img src="@/assets/logo.png" alt="Logo" class="logo" height="55px" width="auto" />
        </router-link>

        <!-- Search Component -->
        <div class="search-container">
          <UserSearch placeholder="Search users..." />
        </div>
      </div>
    </template>

    <!-- Middle Part for the Menu Items -->
    <template #item="{ item, props, hasSubmenu, root }">
      <router-link v-if="item.route" :to="item.route" v-bind="props.action" class="flex items-center">
        <span>{{ item.label }}</span>
        <Badge v-if="item.badge && item.badge > 0" :value="item.badge" severity="danger" class="ml-2" />
        <i v-if="hasSubmenu" :class="['pi pi-angle-down ml-auto', { 'pi-angle-down': root, 'pi-angle-right': !root }]"></i>
      </router-link>
    </template>

    <!-- End Slot: Avatar and Username -->
    <template #end>
      <div v-if="userProfile" class="flex items-center gap-4">
        <!-- Link to Profile Page with Avatar -->
         <div class="nav-profile-link items-center">
            <router-link :to="{ path: '/profile', query: { userId: userProfile.id } }" class="flex items-center">
              <Avatar :image="avatarUrl" shape="circle" size="large" />
              <span class="ml-2">{{ userProfile.nickname }}</span>
            </router-link>
            <p @click="handleLogout" class="logout-link">Log out</p>
            <!-- <Button @click="handleLogout" class="logout-button" label="Log out" severity="danger" /> -->
         </div>
      </div>
    </template>
  </Menubar>
</template>

<style scoped>
/* Style for the logo */
.logo {
  width: 150px;
  height: auto;
}

/* Menubar positioning */
.p-menubar {
  position: fixed;
  width: 100vw;
  z-index: 5;
  margin: 0 auto;
  padding: 0vw 3vw;
  height: 80px;
  background-color: white;
}

.p-menubar-start{
    display: flex;
    align-items: center;
    justify-content: center;
}

/* Avatar styling */
.avatar {
  width: 40px;
  height: 40px;
  border-radius: 50%;
  object-fit: cover;
}

.navbar-start{
    display: flex !important;
    align-items: center;
}

.navbar-start img{
    height: 55px;
    width: auto;
}

.search-container {
    margin-left: 20px;
    flex: 1;
    max-width: 400px;
}

.p-inputtext{
    background-color: #F3F3F3;
    border-radius: 50px;
    border: none;
    height: 45px;
    margin: 0 auto;
}

.p-menubar-root-list {
    margin-left: 10vw !important;
}

.nav-profile-link a{
  text-decoration: none;
  margin-right: 25px;
  color: #857e7e;
  font-weight: bold;
  font-size: 17px;
}

.nav-profile-link a img{
  height: 40px;
  width: 40px;
  background-size: cover;
  border-radius: 30px;
  margin-right: 5px;
}

.logout-link{
  color: red;
  text-transform: uppercase;
  cursor: pointer;
  font-weight: bold;
  opacity: 0.5;
  transition: all 0.2s ease-in;
}

.logout-link:hover{
  opacity: 1;
}

/* Notification badge styling */
.notification-menu-item .p-badge {
  margin-left: 8px;
  font-size: 0.75rem;
  min-width: 18px;
  height: 18px;
  line-height: 18px;
}

.p-badge.p-badge-danger {
  background-color: #ef4444;
  color: white;
}

@media screen and (max-width: 968px) {
  .p-menubar {
    padding: 0vw 2vw;
  }
  .p-inputtext{
    display: none;
  }
  .logout-link{
    display: none;
  }
  .search-container {
    display: none;
  }
}

</style>
