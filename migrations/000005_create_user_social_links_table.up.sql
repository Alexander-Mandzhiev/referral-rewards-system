-- Table: user_social_links
-- Normalized structure: one record per user per platform
CREATE TABLE user_social_links (
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    platform VARCHAR(50) NOT NULL, -- 'telegram', 'twitter', 'discord', etc.
    username VARCHAR(255) NOT NULL,
    verified_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP NOT NULL,
    PRIMARY KEY (user_id, platform),
    UNIQUE(platform, username) -- дедупликация: один username на платформе может быть только у одного пользователя
);
