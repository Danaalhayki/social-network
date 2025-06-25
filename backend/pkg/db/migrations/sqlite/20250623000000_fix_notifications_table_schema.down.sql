-- Rollback notifications table schema fix
-- Revert back to original schema with user_id and is_read

-- Drop indexes
DROP INDEX IF EXISTS idx_notifications_seen;
DROP INDEX IF EXISTS idx_notifications_type;
DROP INDEX IF EXISTS idx_notifications_sender_id;
DROP INDEX IF EXISTS idx_notifications_receiver_id;

-- Create original notifications table
CREATE TABLE notifications_original (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL,
    type TEXT NOT NULL,
    message TEXT NOT NULL,
    is_read BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

-- Copy data back (map receiver_id to user_id, seen to is_read)
INSERT INTO notifications_original (id, user_id, type, message, is_read, created_at)
SELECT id, receiver_id, type, message, seen, created_at
FROM notifications;

-- Drop current table
DROP TABLE notifications;

-- Rename back to original name
ALTER TABLE notifications_original RENAME TO notifications;
