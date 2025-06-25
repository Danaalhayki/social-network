CREATE TABLE group_invite_notifications (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    receiver_id INTEGER NOT NULL, -- User who receives the notification
    sender_id INTEGER NOT NULL,   -- User who sends the notification (group creator)
    group_id INTEGER NOT NULL,    -- The group for which the notification is sent
    type TEXT NOT NULL,           -- Type of notification (e.g., 'group_invite')
    message TEXT NOT NULL,        -- Notification message
    status TEXT CHECK(status IN ('unread', 'read')) DEFAULT 'unread',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (receiver_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (sender_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (group_id) REFERENCES groups(id) ON DELETE CASCADE
);