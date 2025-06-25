-- +goose Down
-- Drop in reverse order of creation
DROP INDEX IF EXISTS idx_group_posts_created;
DROP INDEX IF EXISTS idx_group_posts_user;
DROP INDEX IF EXISTS idx_group_posts_group;
DROP TABLE IF EXISTS group_posts;

-- +goose Down
DROP INDEX IF EXISTS idx_group_events_datetime;
DROP INDEX IF EXISTS idx_group_events_creator_id;
DROP INDEX IF EXISTS idx_group_events_group_id;
DROP TABLE IF EXISTS group_events;

-- +goose Down
DROP INDEX IF EXISTS idx_group_comments_post_id;
DROP TABLE IF EXISTS group_comments;