-- Drop tables in reverse dependency order
DROP TABLE IF EXISTS followers;
DROP TABLE IF EXISTS reported_post;
DROP TABLE IF EXISTS post_likes;
DROP INDEX IF EXISTS idx_post_comments_post_id_user_id;
DROP TABLE IF EXISTS post_comments;
DROP TABLE IF EXISTS post_resized_medias;
DROP TABLE IF EXISTS post_original_media;
DROP TABLE IF EXISTS posts;
DROP TABLE IF EXISTS user_interests;
DROP TABLE IF EXISTS interests;
DROP TABLE IF EXISTS user_roles;
DROP TABLE IF EXISTS users;
DROP TABLE IF EXISTS roles;
DROP TABLE IF EXISTS otp;

-- Drop ENUM types in reverse usage order
DROP TYPE IF EXISTS post_media_type_enum;
DROP TYPE IF EXISTS comment_status_enum;
DROP TYPE IF EXISTS account_type_enum;
DROP TYPE IF EXISTS gender_enum;
DROP TYPE IF EXISTS status_enum;
DROP TYPE IF EXISTS is_verified_enum;
DROP TYPE IF EXISTS sent_to_enum;
DROP TYPE IF EXISTS is_used_enum;
