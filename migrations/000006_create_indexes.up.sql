-- Indexes for users table
CREATE INDEX idx_users_referrer_id ON users(referrer_id);
CREATE INDEX idx_users_balance ON users(balance DESC);

-- Indexes for user_tasks table
-- Note: PRIMARY KEY (user_id, task_id) already creates an index on (user_id, task_id)
-- which is efficient for lookups by user_id, so we only need indexes for task_id, status and completed_at
CREATE INDEX idx_user_tasks_task_id ON user_tasks(task_id);
CREATE INDEX idx_user_tasks_status ON user_tasks(status);
CREATE INDEX idx_user_tasks_completed_at ON user_tasks(completed_at);

-- Indexes for transactions table
CREATE INDEX idx_transactions_user_id ON transactions(user_id);
CREATE INDEX idx_transactions_type ON transactions(type);
CREATE INDEX idx_transactions_created_at ON transactions(created_at DESC);
CREATE INDEX idx_transactions_related_user_id ON transactions(related_user_id);

-- Indexes for user_social_links table
-- Note: PRIMARY KEY (user_id, platform) already creates an index
-- Additional index for platform lookups (e.g., find all users with Telegram)
CREATE INDEX idx_user_social_links_platform ON user_social_links(platform);

