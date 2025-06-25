import { createRouter, createWebHistory } from 'vue-router'
import HomeView from '../views/HomeView.vue'
import RegisterView from '@/views/RegisterView.vue'
import ProfileView from '@/views/ProfileView.vue'
import LoginView from '../views/LoginView.vue'
import UserProfileView from '@/views/UserProfileView.vue'
import notificationsView from '@/views/notiView.vue'
import NotificationTestView from '@/views/NotificationTestView.vue'
import ToastTestView from '@/views/ToastTestView.vue'
import FollowersList from '@/views/FollowersList.vue'
import FollowingList from '@/views/FollowingList.vue'
import ChatView from '@/views/ChatView.vue'
import GroupsListView from '@/views/GroupsListView.vue'
import CreateGroupView from '@/views/CreateGroupView.vue'
import MyGroupsView from '@/views/MyGroupsView.vue'
import SearchView from '@/views/SearchView.vue'
import GroupDetailsView from '@/views/GroupDetailsView.vue'
import CView from '@/views/CView.vue'
import GroupChatView from '@/views/GroupChatView.vue'
import TextOverflowTest from '@/components/TextOverflowTest.vue'
import EventDateValidationTest from '@/components/EventDateValidationTest.vue'
import PasswordValidationTest from '@/components/PasswordValidationTest.vue'
import axios from 'axios'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: '/',
      name: 'home',
      component: HomeView,
      meta: { requiresAuth: true },
    },
    {
      path: '/register',
      name: 'register',
      component: RegisterView,
    },
    {
      path: '/profile',
      name: 'profile',
      component: ProfileView,
      props: route => ({ userId: route.query.userId }), // Pass userId as a prop
      // meta: { requiresAuth: true },
    },
    {
      path: '/chat',
      name: 'chat',
      component: ChatView,
      meta: { requiresAuth: true },
    },
    {
      path: '/search',
      name: 'search',
      component: SearchView,
      meta: { requiresAuth: true },
    },
    {
      path: '/groups',
      name: 'GroupList',
      component: GroupsListView,
      meta: { requiresAuth: true },
    },
    {
      path: '/my-groups',
      name: 'MyGroupsView',
      component: () => import('@/views/MyGroupsView.vue'),
      meta: { requiresAuth: true },
    },    
    {
      path: '/groups/create',
      name: 'CreateGroup',
      component: CreateGroupView,
      meta: { requiresAuth: true },
    },
    {
      path: '/groups/:id',
      name: 'GroupDetails',
      component: GroupDetailsView,
      meta: { requiresAuth: true }
    },    
    {
      path: '/groups/chat/:id',
      name: 'GroupChat',
      component: GroupChatView,
      meta: { requiresAuth: true }
    },    
    {
      path: '/groups/my',
      name: 'MyGroups',
      component: MyGroupsView,
      meta: { requiresAuth: true }
    },    
    {
      path: '/login',
      name: 'login',
      component: LoginView
    },
    {
      path: '/profile/:nickname',
      component: UserProfileView,
      name: 'UserProfileView',
    },
    {
      path: '/about',
      name: 'about',
      meta: { requiresAuth: true },
      // route level code-splitting
      // this generates a separate chunk (About.[hash].js) for this route
      // which is lazy-loaded when the route is visited.
      component: () => import('../views/AboutView.vue'),
    },
    {
        path: '/notification',
        name: 'notification',
        component: notificationsView,
        meta: { requiresAuth: true }
    },
    {
        path: '/notification-test',
        name: 'notification-test',
        component: NotificationTestView,
        meta: { requiresAuth: true }
    },
    {
        path: '/toast-test',
        name: 'toast-test',
        component: ToastTestView,
        meta: { requiresAuth: true }
    },
    {
        path: '/text-overflow-test',
        name: 'text-overflow-test',
        component: TextOverflowTest
    },
    {
        path: '/event-date-validation-test',
        name: 'event-date-validation-test',
        component: EventDateValidationTest
    },
    {
        path: '/password-validation-test',
        name: 'password-validation-test',
        component: PasswordValidationTest
    },
    {
      path: '/profile/:nickname/followers',
      name: 'FollowersList',
      component: FollowersList,
    },
    {
      path: '/profile/:nickname/following',
      name: 'FollowingList',
      component: FollowingList,
    },
    {
      path: '/post/:id',
      name: 'Post',
      component: CView,
      props: true
    }
  ],
})

router.beforeEach(async (to, from, next) => {
  const isAuthenticated = localStorage.getItem('session_token');

  if (to.meta.requiresAuth) {
    if (!isAuthenticated) {
      next({ name: 'login' });
      return;
    }
    // Validate session with backend
    try {
      await axios.get('/api/profile', {
        headers: { Authorization: `Bearer ${isAuthenticated}` }
      });
      next();
    } catch (error) {
      // If session is invalid or expired
      localStorage.removeItem('session_token');
      next({ name: 'login' });
    }
  } else if (to.name === 'login' && isAuthenticated) {
    next({ name: 'home' });
  } else {
    next();
  }
});

export default router
