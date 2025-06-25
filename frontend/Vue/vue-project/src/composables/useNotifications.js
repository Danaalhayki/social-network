import { ref, computed } from 'vue'
import { notificationService } from '@/services/notificationService'
import { useToast } from 'primevue/usetoast'

// Global notification state
const notifications = ref([])
const unreadCount = ref(0)
const chatNotifications = ref([])
const isInChatView = ref(false)

let isRealTimeNotificationsInitialized = false; // New flag to ensure singleton initialization
let notificationCallback = null; // Store the callback reference for cleanup

export function useNotifications() {
    const toast = useToast()

    // Computed properties
    const totalUnreadCount = computed(() => unreadCount.value)
    const hasUnreadNotifications = computed(() => unreadCount.value > 0)

    // Get notifications by type
    const getNotificationsByType = (type) => {
        return computed(() => {
            const filtered = notifications.value.filter(n => n.type === type);
            // Only log when there are notifications to avoid spam
            if (filtered.length > 0) {
                console.log(`🔍 getNotificationsByType('${type}'):`, filtered.length, 'notifications');
            }
            return filtered;
        })
    }

    // Get unread count by type
    const getUnreadCountByType = (type) => {
        return computed(() => notifications.value.filter(n => n.type === type && !n.seen).length)
    }

    // Check if user is currently in chat view
    const isUserInChat = () => {
        return isInChatView.value
    }

    // Set chat view status
    const setInChatView = (inChat) => {
        isInChatView.value = inChat
    }

    // Add notification to store
    const addNotification = (notification) => {
        console.log("🔔 Attempting to add notification:", notification);
        console.log("🔍 Current notifications in store:", notifications.value.length);
        console.log("🔍 Existing follow_request notifications:", notifications.value.filter(n => n.type === 'follow_request'));

        // Handle chat notifications separately
        if (notification.type === 'chat_message') {
            addChatNotification(notification)
            return
        }

        // Enhanced duplicate check - check by ID and by content
        const exists = notifications.value.some(n => {
            // Check by ID first (exact match)
            if (n.id === notification.id) return true;

            // For real-time notifications, only check for exact duplicates by ID
            // Don't block new notifications based on content similarity
            // This allows new follow requests even if old ones exist
            return false;
        });

        console.log("🔍 Duplicate check result:", exists);

        if (!exists) {
            notifications.value.unshift(notification)
            if (!notification.seen) {
                unreadCount.value++
            }
            console.log("✅ Notification added to store. Current notifications:", notifications.value.length);
            console.log("Total unread count:", unreadCount.value);

            // Show toast notification
            console.log("🍞 About to call showToastNotification for:", notification.type);
            showToastNotification(notification)
        } else {
            console.log("⚠️ Skipping duplicate notification:", {
                id: notification.id,
                type: notification.type,
                sender_id: notification.sender_id,
                group_id: notification.group_id
            });
        }
    }

    // Add chat notification
    const addChatNotification = (notification) => {
        console.log("💬 Attempting to add chat notification:", notification);
        console.log("Current isUserInChat status:", isUserInChat());

        // Always store chat notifications for sidebar badges
        // The chat component will handle filtering for active users

        // Add to chat notifications (temporary, not persistent)
        const exists = chatNotifications.value.some(n =>
            n.sender_id === notification.sender_id &&
            n.receiver_id === notification.receiver_id &&
            n.created_at === notification.created_at
        )

        if (!exists) {
            chatNotifications.value.unshift(notification)
            unreadCount.value++
            console.log("✅ Chat notification added. Current chat notifications:", chatNotifications.value);
            console.log("Total unread count:", unreadCount.value);
        } else {
            console.log("Skipping duplicate chat notification:", notification.sender_id);
        }

        // Only show toast notification if user is not in chat
        if (!isUserInChat()) {
            showToastNotification(notification)
        }
    }

    // Mark notification as read
    const markAsRead = async (notificationId) => {
        const notification = notifications.value.find(n => n.id === notificationId)
        if (notification && !notification.seen) {
            // Update frontend state immediately for responsive UI
            notification.seen = true
            unreadCount.value = Math.max(0, unreadCount.value - 1)
            console.log(`Notification ${notificationId} marked as read. New unread count: ${unreadCount.value}`);

            // Also update the backend
            try {
                const token = localStorage.getItem('session_token')
                if (token) {
                    await fetch('http://localhost:8080/api/notifications/mark-seen', {
                        method: 'POST',
                        headers: {
                            'Authorization': `Bearer ${token}`,
                            'Content-Type': 'application/json'
                        },
                        body: JSON.stringify({ notification_id: notificationId })
                    })
                    console.log(`✅ Notification ${notificationId} marked as seen in backend`);
                }
            } catch (error) {
                console.error(`❌ Failed to mark notification ${notificationId} as seen in backend:`, error);
                // Don't revert frontend state as the user action was successful
            }
        }
    }

    // Mark all notifications as read
    const markAllAsRead = () => {
        notifications.value.forEach(n => {
            if (!n.seen) {
                n.seen = true
            }
        })
        unreadCount.value = 0
        console.log("All notifications marked as read. Total unread count: 0");
    }

    // Remove notification
    const removeNotification = (notificationId) => {
        const index = notifications.value.findIndex(n => n.id === notificationId)
        if (index > -1) {
            const notification = notifications.value[index]
            if (!notification.seen) {
                unreadCount.value = Math.max(0, unreadCount.value - 1)
            }
            notifications.value.splice(index, 1)
            console.log(`Notification ${notificationId} removed. New unread count: ${unreadCount.value}`);
        }
    }

    // Clear chat notifications for a specific user
    const clearChatNotifications = (senderID) => {
        const initialLength = chatNotifications.value.length
        chatNotifications.value = chatNotifications.value.filter(n => n.sender_id !== senderID)
        const removedCount = initialLength - chatNotifications.value.length
        unreadCount.value = Math.max(0, unreadCount.value - removedCount)
        console.log(`Cleared chat notifications for sender ${senderID}. Removed: ${removedCount}. New unread count: ${unreadCount.value}`);
    }

    // Clear all chat notifications
    const clearAllChatNotifications = () => {
        const chatCount = chatNotifications.value.length
        chatNotifications.value = []
        unreadCount.value = Math.max(0, unreadCount.value - chatCount)
        console.log(`Cleared all chat notifications. Removed: ${chatCount}. New unread count: ${unreadCount.value}`);
    }

    // Get chat notification count
    const getChatNotificationCount = computed(() => chatNotifications.value.length)

    // Create custom content for chat notifications with image preview
    const createChatNotificationContent = (notification) => {
        let content = `${notification.user_nickname}: ${notification.chat_preview}`

        // Add image preview indicator if present
        if (notification.image_preview) {
            content = `${notification.user_nickname}: 📷 Photo`
            if (notification.chat_preview) {
                content += ` - ${notification.chat_preview}`
            }
        } else if (notification.gif_preview) {
            content = `${notification.user_nickname}: 🎬 GIF`
            if (notification.chat_preview) {
                content += ` - ${notification.chat_preview}`
            }
        }

        return content
    }

    // Navigate to chat with specific user
    const navigateToChat = (senderId) => {
        // Navigate to the chat view and select the user
        // This assumes the chat component can handle URL parameters
        window.location.href = `/chat?user=${senderId}`
    }

    // Show toast notification
    const showToastNotification = (notification) => {
        console.log("🍞 Attempting to show toast for notification:", notification);
        console.log("🍞 Toast service available:", !!toast);
        console.log("🍞 Notification type:", notification.type);
        console.log("🍞 User nickname:", notification.user_nickname);

        let toastConfig = {
            life: 5000,
            closable: true
        }

        switch (notification.type) {
            case 'group_invite':
                toast.add({
                    severity: 'info',
                    summary: 'Group Invitation',
                    detail: `${notification.user_nickname} invited you to join ${notification.group_name}`,
                    ...toastConfig
                })
                break
            case 'group_request':
                toast.add({
                    severity: 'info',
                    summary: 'Group Join Request',
                    detail: `${notification.user_nickname} wants to join ${notification.group_name}`,
                    ...toastConfig
                })
                break
            case 'follow_request':
                console.log("🍞 Creating follow_request toast with detail:", `${notification.user_nickname} wants to follow you`);
                toast.add({
                    severity: 'info',
                    summary: 'Follow Request',
                    detail: `${notification.user_nickname} wants to follow you`,
                    life: 5000,
                    closable: true
                })
                console.log("🍞 Follow request toast added successfully!");
                break
            case 'new_follower':
                toast.add({
                    severity: 'success',
                    summary: 'New Follower',
                    detail: `${notification.user_nickname} started following you`,
                    ...toastConfig
                })
                break
            case 'follow_accepted':
                toast.add({
                    severity: 'success',
                    summary: 'Follow Request Accepted',
                    detail: `${notification.user_nickname} accepted your follow request`,
                    ...toastConfig
                })
                break
            case 'follow_declined':
                toast.add({
                    severity: 'warn',
                    summary: 'Follow Request Declined',
                    detail: `${notification.user_nickname} declined your follow request`,
                    ...toastConfig
                })
                break
            case 'follow_request_sent':
                toast.add({
                    severity: 'success',
                    summary: 'Follow Request Sent',
                    detail: `Follow request sent to ${notification.user_nickname}`,
                    ...toastConfig
                })
                break
            case 'follow_success':
                toast.add({
                    severity: 'success',
                    summary: 'Now Following',
                    detail: `You are now following ${notification.user_nickname}`,
                    ...toastConfig
                })
                break
            case 'comment':
                toast.add({
                    severity: 'info',
                    summary: 'New Comment',
                    detail: `${notification.user_nickname} commented on your post`,
                    ...toastConfig
                })
                break
            case 'group_event':
                toast.add({
                    severity: 'success',
                    summary: 'New Event',
                    detail: `New event in ${notification.group_name}`,
                    ...toastConfig
                })
                break
            case 'chat_message':
                // Create custom content for chat notifications with image preview
                const toastContent = createChatNotificationContent(notification)

                toast.add({
                    severity: 'info',
                    summary: 'New Message',
                    detail: toastContent,
                    ...toastConfig,
                    // Add click handler to navigate to chat
                    onClick: () => navigateToChat(notification.sender_id)
                })
                break
            default:
                toast.add({
                    severity: 'info',
                    summary: 'Notification',
                    detail: notification.message || 'You have a new notification',
                    ...toastConfig
                })
        }
    }

    // Deduplicate notifications array
    const deduplicateNotifications = (notifications) => {
        const seen = new Set();
        const deduplicated = [];

        for (const notification of notifications) {
            // Create a unique key based on notification properties
            const key = `${notification.sender_id}-${notification.type}-${notification.group_id}-${notification.seen}`;

            if (!seen.has(key)) {
                seen.add(key);
                deduplicated.push(notification);
            } else {
                console.log("🧹 Frontend deduplication: Removing duplicate notification", {
                    id: notification.id,
                    type: notification.type,
                    sender_id: notification.sender_id,
                    group_id: notification.group_id
                });
            }
        }

        return deduplicated;
    }

    // Call backend to clean up duplicate notifications
    const cleanupDuplicateNotifications = async () => {
        const token = localStorage.getItem('session_token');
        if (!token) {
            console.log("❌ No session token found, cannot cleanup duplicates");
            return false;
        }

        try {
            console.log("🧹 Calling backend to cleanup duplicate notifications...");
            const response = await fetch('http://localhost:8080/api/notifications/cleanup', {
                method: 'POST',
                headers: {
                    'Authorization': `Bearer ${token}`,
                    'Content-Type': 'application/json'
                }
            });

            if (!response.ok) {
                throw new Error(`HTTP error! status: ${response.status}`);
            }

            const result = await response.json();
            console.log("✅ Backend cleanup successful:", result.message);

            // Refresh notifications after cleanup
            await fetchInitialNotifications();
            return true;
        } catch (error) {
            console.error('❌ Error cleaning up duplicate notifications:', error);
            return false;
        }
    }

    // Initialize notifications from API
    const fetchInitialNotifications = async () => {
        const token = localStorage.getItem('session_token')
        console.log("🔄 fetchInitialNotifications called, token exists:", !!token);

        if (!token) {
            console.log("❌ No session token found, skipping notification fetch");
            return
        }

        try {
            console.log("📡 Fetching notifications from /api/notifications...");
            // Fetch all notifications from the main endpoint (now includes group invites)
            const response = await fetch('http://localhost:8080/api/notifications', {
                headers: { Authorization: `Bearer ${token}` }
            })

            console.log("📡 Response status:", response.status, response.statusText);

            if (!response.ok) {
                throw new Error(`HTTP error! status: ${response.status}`)
            }

            const allNotifications = await response.json()
            console.log("📡 Raw notifications received:", allNotifications);

            // Log notification types
            const notificationTypes = allNotifications.reduce((acc, n) => {
                acc[n.type] = (acc[n.type] || 0) + 1;
                return acc;
            }, {});
            console.log("📊 Notification types breakdown:", notificationTypes);

            // Deduplicate notifications on the frontend as well
            const deduplicatedNotifications = deduplicateNotifications(allNotifications);
            console.log(`🧹 Deduplication: ${allNotifications.length} -> ${deduplicatedNotifications.length} notifications`);

            notifications.value = deduplicatedNotifications.sort((a, b) => new Date(b.created_at) - new Date(a.created_at))
            unreadCount.value = deduplicatedNotifications.filter(n => !n.seen).length

            console.log("✅ Notifications stored in global state:");
            console.log("  - Total notifications:", notifications.value.length);
            console.log("  - Follow requests:", notifications.value.filter(n => n.type === 'follow_request').length);
            console.log("  - Group requests:", notifications.value.filter(n => n.type === 'group_request').length);
            console.log("  - Group invites:", notifications.value.filter(n => n.type === 'group_invite').length);
            console.log("  - Unread count:", unreadCount.value);

        } catch (error) {
            console.error('❌ Error fetching initial notifications:', error)
        }
    }

    // Initialize real-time notifications (singleton)
    const initializeRealTimeNotifications = () => {
        if (isRealTimeNotificationsInitialized) {
            console.log("Real-time notifications already initialized. Skipping.");
            return () => {}; // Return empty cleanup function
        }

        // Create the notification callback function
        notificationCallback = (notification) => {
            // Handle connection status updates
            if (notification.type === 'connection') {
                if (notification.status === 'connected') {
                    console.log('✅ Notification service connected')
                } else if (notification.status === 'disconnected') {
                    console.log('🔌 Notification service disconnected')
                }
                return
            }

            // Handle actual notifications
            addNotification(notification)
        };

        // Register the callback with the notification service
        notificationService.onNotification(notificationCallback);
        
        // Ensure service is connected
        if (!notificationService.getConnectionStatus()) {
            console.log("Notification service not connected, attempting to connect...");
            notificationService.connect();
        }

        isRealTimeNotificationsInitialized = true;
        console.log("Real-time notifications successfully initialized.");

        // Return cleanup function
        return () => {
            if (notificationCallback) {
                notificationService.offNotification(notificationCallback);
                notificationCallback = null;
            }
            isRealTimeNotificationsInitialized = false;
            console.log("Real-time notifications cleaned up.");
        };
    };

    // Cleanup function for when user logs out
    const cleanupNotifications = () => {
        if (notificationCallback) {
            notificationService.offNotification(notificationCallback);
            notificationCallback = null;
        }
        isRealTimeNotificationsInitialized = false;
        notifications.value = [];
        chatNotifications.value = [];
        unreadCount.value = 0;
        notificationService.disconnect();
        console.log("All notifications cleaned up.");
    };

    return {
        // State
        notifications: computed(() => notifications.value),
        chatNotifications: computed(() => chatNotifications.value),
        unreadCount: totalUnreadCount,
        hasUnreadNotifications,
        getChatNotificationCount,

        // Methods
        addNotification,
        markAsRead,
        markAllAsRead,
        removeNotification,
        clearChatNotifications,
        clearAllChatNotifications,
        setInChatView,
        isUserInChat,
        getNotificationsByType,
        getUnreadCountByType,
        fetchInitialNotifications,
        initializeRealTimeNotifications,
        cleanupNotifications,
        cleanupDuplicateNotifications,
        showToastNotification
    }
}