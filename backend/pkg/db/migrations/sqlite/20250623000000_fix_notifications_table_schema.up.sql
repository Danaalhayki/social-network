-- Fix notifications table schema to match code expectations
-- The original table has user_id and is_read, but code expects receiver_id, sender_id, group_id, seen

-- Create new notifications table with correct schema
CREATE TABLE notifications_new (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    receiver_id INTEGER NOT NULL,
    sender_id INTEGER NOT NULL,
    group_id INTEGER DEFAULT 0,
    type TEXT NOT NULL,
    message TEXT NOT NULL,
    seen BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (receiver_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (sender_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (group_id) REFERENCES groups(id) ON DELETE CASCADE
);

-- Copy existing data from old table to new table (if any exists)
-- Map user_id to receiver_id, set sender_id to 0 for existing records, is_read to seen
INSERT INTO notifications_new (id, receiver_id, sender_id, group_id, type, message, seen, created_at)
SELECT id, user_id, 0, 0, type, message, is_read, created_at
FROM notifications;

-- Drop old table
DROP TABLE notifications;

-- Rename new table to original name
ALTER TABLE notifications_new RENAME TO notifications;

-- Create indexes for better performance
CREATE INDEX IF NOT EXISTS idx_notifications_receiver_id ON notifications(receiver_id);
CREATE INDEX IF NOT EXISTS idx_notifications_sender_id ON notifications(sender_id);
CREATE INDEX IF NOT EXISTS idx_notifications_type ON notifications(type);
CREATE INDEX IF NOT EXISTS idx_notifications_seen ON notifications(seen);
