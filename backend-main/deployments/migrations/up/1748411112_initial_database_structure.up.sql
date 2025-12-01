CREATE TABLE roles (
    id SERIAL PRIMARY KEY,
    name VARCHAR(20) NOT NULL UNIQUE,
    code VARCHAR(20) NOT NULL UNIQUE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP,
    deleted_at TIMESTAMP
);

CREATE TYPE is_verified_enum AS ENUM ('YES', 'NO');
CREATE TYPE status_enum AS ENUM ('ACTIVE', 'INACTIVE', 'SUSPENDED');
CREATE TYPE gender_enum AS ENUM ('MALE', 'FEMALE', 'OTHER', 'NON_BINARY', 'PREFER_NOT_TO_SAY');
CREATE TYPE account_type_enum AS ENUM ('PUBLIC', 'PRIVATE');

CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    email VARCHAR(100) UNIQUE NOT NULL,
    name VARCHAR(100),
    username VARCHAR(50) UNIQUE NOT NULL,
    mobile VARCHAR(20),
    gender gender_enum,
    dob DATE,
    bio VARCHAR(1000),
    website VARCHAR(200),
    account_type account_type_enum DEFAULT 'PUBLIC',
    is_verified is_verified_enum DEFAULT 'NO',
    status status_enum DEFAULT 'ACTIVE',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP,
    deleted_at TIMESTAMP
);

CREATE TABLE user_roles (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL,
    role_id INT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP,
    CONSTRAINT user_roles_unique UNIQUE (user_id, role_id),
    CONSTRAINT user_roles_fk_1 FOREIGN KEY (role_id) REFERENCES roles(id),
    CONSTRAINT user_roles_fk_2 FOREIGN KEY (user_id) REFERENCES users(id)
);


CREATE TABLE interests (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL UNIQUE,
    emoji VARCHAR(10),
    sequence INT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP
);


CREATE TABLE user_interests (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL,
    interest_id INT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP,
    deleted_at TIMESTAMP,
    CONSTRAINT user_interests_fk_1 FOREIGN KEY (user_id) REFERENCES users(id),
    CONSTRAINT user_interests_fk_2 FOREIGN KEY (interest_id) REFERENCES interests(id),
    CONSTRAINT unique_user_interest UNIQUE (user_id, interest_id)
);


CREATE TABLE posts (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL,
    caption VARCHAR(1500),
    location VARCHAR(255),
    likes_count INT NOT NULL DEFAULT 0,
    comments_count INT NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP,
    deleted_at TIMESTAMP,
    CONSTRAINT posts_fk_1 FOREIGN KEY (user_id) REFERENCES users(id)
);

CREATE TYPE post_media_type_enum AS ENUM ('IMAGE', 'VIDEO');

CREATE TABLE post_original_media (
    id SERIAL PRIMARY KEY,
    uuid UUID NOT NULL UNIQUE,
    post_id INT NOT NULL,
    media_type post_media_type_enum,
    name VARCHAR(100) NOT NULL,
    sequence INT NOT NULL,
    media_path VARCHAR(255) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP,
    deleted_at TIMESTAMP,
    CONSTRAINT post_original_media_fk_1 FOREIGN KEY (post_id) REFERENCES posts(id)
);

CREATE TABLE post_resized_media (
    id SERIAL PRIMARY KEY,
    post_id INT NOT NULL,
    original_media_id INT NOT NULL,
    name VARCHAR(200) NOT NULL,
    width INT NOT NULL,
    height INT NOT NULL,
    media_path VARCHAR(255) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP,
    deleted_at TIMESTAMP,
    CONSTRAINT post_resized_media_fk_1 FOREIGN KEY (post_id) REFERENCES posts(id),
    CONSTRAINT post_resized_media_fk_2 FOREIGN KEY (original_media_id) REFERENCES post_original_media(id)
);

CREATE TYPE comment_status_enum AS ENUM ('VISIBLE', 'HIDDEN', 'BLOCKED');

CREATE TABLE post_comments (
    id SERIAL PRIMARY KEY,
    post_id INT NOT NULL,
    user_id INT NOT NULL,
    post_comment_id INT, -- Self-referencing FK
    comment VARCHAR(300) NOT NULL,
    status comment_status_enum NOT NULL DEFAULT 'VISIBLE',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP,
    deleted_at TIMESTAMP,
    CONSTRAINT post_comments_fk_1 FOREIGN KEY (post_id) REFERENCES posts(id),
    CONSTRAINT post_comments_fk_2 FOREIGN KEY (user_id) REFERENCES users(id),
    CONSTRAINT post_comments_fk_3 FOREIGN KEY (post_comment_id) REFERENCES post_comments(id)
);

CREATE INDEX idx_post_comments_post_id_user_id ON post_comments(post_id, user_id);

CREATE TABLE post_likes (
    id SERIAL PRIMARY KEY,
    post_id INT NOT NULL,
    user_id INT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP,
    deleted_at TIMESTAMP,
    CONSTRAINT unique_post_id_user_id UNIQUE (post_id, user_id),
    CONSTRAINT post_likes_fk_1 FOREIGN KEY (post_id) REFERENCES posts(id),
    CONSTRAINT post_likes_fk_2 FOREIGN KEY (user_id) REFERENCES users(id)
);

CREATE TABLE reported_posts (
    id SERIAL PRIMARY KEY,
    post_user_id INT NOT NULL,
    post_id INT NOT NULL,
    reported_by_id INT NOT NULL,
    reason VARCHAR(255) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP,
    CONSTRAINT reported_post_fk_1r FOREIGN KEY (post_user_id) REFERENCES users(id),
    CONSTRAINT reported_post_fk_2 FOREIGN KEY (post_id) REFERENCES posts(id),
    CONSTRAINT reported_post_fk_3 FOREIGN KEY (reported_by_id) REFERENCES users(id)
);

CREATE TABLE followers (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL,
    follower_id INT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP,
    deleted_at TIMESTAMP,
    CONSTRAINT followers_fk_user FOREIGN KEY (user_id) REFERENCES users(id),
    CONSTRAINT followers_fk_follower FOREIGN KEY (follower_id) REFERENCES users(id),
    CONSTRAINT unique_user_follower UNIQUE (user_id, follower_id)
);

CREATE TYPE sent_to_enum AS ENUM ('MOBILE', 'EMAIL');
CREATE TYPE is_used_enum AS ENUM ('YES', 'NO', 'FORCEFULLY_YES');

CREATE TABLE otp (
    id SERIAL PRIMARY KEY,
    uuid UUID NOT NULL UNIQUE,
    otp VARCHAR(100) NOT NULL,
    sent_to sent_to_enum NOT NULL,   
    sent_on VARCHAR(100) NOT NULL,
    otp_for VARCHAR(50) NOT NULL,
    is_used is_used_enum NOT NULL DEFAULT 'NO',
    expires_on TIMESTAMP NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP,
    deleted_at TIMESTAMP
);