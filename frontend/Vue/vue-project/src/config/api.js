// API Configuration for different environments

const getApiBaseUrl = () => {
  // Check if we're in a Docker container environment
  if (import.meta.env.VITE_API_BASE_URL) {
    return import.meta.env.VITE_API_BASE_URL;
  }
  
  // Check if we're running in production (served by nginx)
  if (import.meta.env.PROD) {
    // In production with nginx proxy, use relative URLs
    return '';
  }
  
  // Development environment
  return 'http://localhost:8080';
};

export const API_BASE_URL = getApiBaseUrl();

// API endpoints
export const API_ENDPOINTS = {
  // Authentication
  LOGIN: `${API_BASE_URL}/api/login`,
  REGISTER: `${API_BASE_URL}/api/register`,
  LOGOUT: `${API_BASE_URL}/api/logout`,
  
  // Profile
  PROFILE: `${API_BASE_URL}/api/profile`,
  PROFILE_ME: `${API_BASE_URL}/api/profile/me`,
  OTHER_PROFILE: `${API_BASE_URL}/api/otherprofile`,
  UPDATE_PRIVACY: `${API_BASE_URL}/api/profile/update-privacy`,
  
  // Posts
  POSTS: `${API_BASE_URL}/api/posts`,
  POST_COUNT: `${API_BASE_URL}/api/postcount`,
  
  // Users
  USERS: `${API_BASE_URL}/api/users`,
  USERS_SEARCH: `${API_BASE_URL}/api/users/search`,
  NEWEST_USERS: `${API_BASE_URL}/api/newest-users`,
  
  // Follow system
  FOLLOW_COUNT: `${API_BASE_URL}/api/myfollowcount`,
  
  // Groups
  GROUPS: `${API_BASE_URL}/api/groups`,
  NEWEST_GROUPS: `${API_BASE_URL}/api/newest-groups`,
  GROUP_EVENTS: `${API_BASE_URL}/api/groups/events`,
  
  // Chat and messaging
  CHAT: `${API_BASE_URL}/api/chat`,
  
  // Notifications
  NOTIFICATIONS: `${API_BASE_URL}/api/notifications`,
  
  // Static files
  STATIC_FILES: `${API_BASE_URL}/backend/pkg/db/Img`,
  AVATARS: `${API_BASE_URL}/backend/pkg/db/Img/Avatars`,
  POST_MEDIA: `${API_BASE_URL}/backend/pkg/db/Img/PostMedia`,
  GROUP_IMAGES: `${API_BASE_URL}/backend/pkg/db/Img/Group_img`,
};

// WebSocket configuration
export const getWebSocketUrl = () => {
  const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
  
  if (import.meta.env.VITE_API_BASE_URL) {
    // Docker environment
    const baseUrl = import.meta.env.VITE_API_BASE_URL.replace('http://', '').replace('https://', '');
    return `${protocol}//${baseUrl}/ws`;
  }
  
  if (import.meta.env.PROD) {
    // Production with nginx proxy
    return `${protocol}//${window.location.host}/ws`;
  }
  
  // Development
  return 'ws://localhost:8080/ws';
};

export const WS_URL = getWebSocketUrl();

// Helper function to get full URL for static assets
export const getStaticAssetUrl = (path) => {
  if (!path) return '';
  
  // If path already includes the full URL, return as is
  if (path.startsWith('http')) {
    return path;
  }
  
  // If path starts with /backend, it's already a full path
  if (path.startsWith('/backend')) {
    return `${API_BASE_URL}${path}`;
  }
  
  // Otherwise, construct the full path
  return `${API_ENDPOINTS.STATIC_FILES}/${path}`;
};

// Helper function to get avatar URL
export const getAvatarUrl = (avatarPath) => {
  if (!avatarPath) {
    return `${API_ENDPOINTS.AVATARS}/default_avatar.jpg`;
  }
  
  if (avatarPath.startsWith('http')) {
    return avatarPath;
  }
  
  if (avatarPath.startsWith('/backend')) {
    return `${API_BASE_URL}${avatarPath}`;
  }
  
  return `${API_ENDPOINTS.AVATARS}/${avatarPath}`;
};

console.log('API Configuration:', {
  API_BASE_URL,
  WS_URL,
  ENVIRONMENT: import.meta.env.MODE,
  IS_PRODUCTION: import.meta.env.PROD,
  VITE_API_BASE_URL: import.meta.env.VITE_API_BASE_URL
});
