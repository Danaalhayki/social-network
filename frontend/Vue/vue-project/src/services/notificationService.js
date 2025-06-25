/**
 * Real-time Notification Service
 * Handles WebSocket connection for receiving notifications in real-time
 */
class NotificationService {
    constructor() {
        this.socket = null;
        this.callbacks = [];
        this.isConnected = false;
        this.reconnectAttempts = 0;
        this.maxReconnectAttempts = 5;
        this.reconnectDelay = 3000; // 3 seconds
        this.isConnecting = false; // Prevent multiple simultaneous connection attempts
    }
    
    /**
     * Connect to the notifications WebSocket
     */
    connect() {
        const token = localStorage.getItem("session_token");
        if (!token) {
            console.warn("No session token found. Cannot connect to notifications WebSocket.");
            return;
        }

        // Prevent multiple simultaneous connection attempts
        if (this.isConnecting) {
            console.log("Connection attempt already in progress, skipping...");
            return;
        }

        // If a socket already exists and is open, don't create a new one
        if (this.socket && this.socket.readyState === WebSocket.OPEN) {
            console.log("WebSocket already connected.");
            return;
        }

        this.isConnecting = true;

        try {
            console.log("🔌 Attempting to connect to notifications WebSocket...");
            this.socket = new WebSocket(`ws://localhost:8080/notifications-ws?session_token=${token}`);
            
            this.socket.onopen = () => {
                console.log("✅ Connected to notifications WebSocket");
                this.isConnected = true;
                this.isConnecting = false;
                this.reconnectAttempts = 0;
                
                // Notify all callbacks about connection status
                this.notifyCallbacks({
                    type: 'connection',
                    status: 'connected'
                });
            };

            this.socket.onmessage = (event) => {
                try {
                    const data = JSON.parse(event.data);
                    console.log("📨 Received notification:", data);
                    
                    if (data.type === "notification") {
                        // Broadcast to all registered callbacks
                        this.notifyCallbacks(data.data);
                    }
                } catch (error) {
                    console.error("Error parsing notification message:", error);
                }
            };

            this.socket.onclose = (event) => {
                console.log("🔌 Notifications WebSocket closed:", event.code, event.reason);
                this.isConnected = false;
                this.isConnecting = false;
                
                // Notify callbacks about disconnection
                this.notifyCallbacks({
                    type: 'connection',
                    status: 'disconnected',
                    code: event.code,
                    reason: event.reason
                });
                
                // Attempt to reconnect if not a normal closure (1000 is normal)
                if (event.code !== 1000 && this.reconnectAttempts < this.maxReconnectAttempts) {
                    console.log(`Attempting to reconnect (${this.reconnectAttempts + 1}/${this.maxReconnectAttempts})...`);
                    this.scheduleReconnect();
                } else if (event.code === 1000) {
                    console.log("Notifications WebSocket closed normally.");
                }
            };

            this.socket.onerror = (error) => {
                console.error("❌ Notifications WebSocket error:", error);
                this.isConnecting = false;
                
                // Notify callbacks about error
                this.notifyCallbacks({
                    type: 'connection',
                    status: 'error',
                    error: error
                });
            };

        } catch (error) {
            console.error("Failed to create WebSocket connection:", error);
            this.isConnecting = false;
        }
    }
    
    /**
     * Schedule a reconnection attempt
     */
    scheduleReconnect() {
        this.reconnectAttempts++;
        const delay = this.reconnectDelay * this.reconnectAttempts;
        
        console.log(`🔄 Scheduling reconnection attempt ${this.reconnectAttempts}/${this.maxReconnectAttempts} in ${delay}ms`);
        
        setTimeout(() => {
            if (!this.isConnected && !this.isConnecting) {
                this.connect();
            }
        }, delay);
    }
    
    /**
     * Register a callback to receive notifications
     * @param {Function} callback - Function to call when notification is received
     */
    onNotification(callback) {
        if (typeof callback === 'function') {
            // Prevent adding the same callback multiple times
            if (!this.callbacks.includes(callback)) {
                this.callbacks.push(callback);
                console.log("Registered new notification callback. Total:", this.callbacks.length);
            } else {
                console.log("Callback already registered.");
            }
        } else {
            console.error("Notification callback must be a function");
        }
    }
    
    /**
     * De-register a callback from receiving notifications
     * @param {Function} callback - Function to remove
     */
    offNotification(callback) {
        const index = this.callbacks.indexOf(callback);
        if (index > -1) {
            this.callbacks.splice(index, 1);
            console.log("De-registered notification callback. Remaining:", this.callbacks.length);
        } else {
            console.warn("Attempted to de-register a callback that was not found.");
        }
    }
    
    /**
     * Notify all registered callbacks
     * @param {Object} notification - Notification data
     */
    notifyCallbacks(data) {
        if (!this.callbacks) {
            console.error("Callbacks array is null or undefined! Re-initializing.");
            this.callbacks = []; // Ensure it's an array
        }
        console.log("Notifying callbacks with data:", data);
        console.log("Current callbacks count:", this.callbacks.length);
        this.callbacks.forEach(callback => {
            try {
                callback(data);
            } catch (error) {
                console.error("Error in notification callback:", error, "for data:", data);
            }
        });
    }
    
    /**
     * Disconnect from the WebSocket
     */
    disconnect() {
        if (this.socket) {
            console.log("🔌 Disconnecting from notifications WebSocket");
            this.socket.close(1000, "Manual disconnect");
            this.socket = null;
        }
        this.isConnected = false;
        this.isConnecting = false;
        this.callbacks = [];
    }
    
    /**
     * Get connection status
     * @returns {boolean} - True if connected
     */
    getConnectionStatus() {
        return this.isConnected;
    }
    
    /**
     * Send a ping to keep connection alive (if needed)
     */
    ping() {
        if (this.socket && this.isConnected) {
            try {
                this.socket.send(JSON.stringify({ type: 'ping' }));
            } catch (error) {
                console.error("Error sending ping:", error);
            }
        }
    }
}

// Create and export a singleton instance
export const notificationService = new NotificationService();

// Keep connection alive with periodic pings (only if connected)
setInterval(() => {
    if (notificationService.getConnectionStatus()) {
        notificationService.ping();
    }
}, 30000);
