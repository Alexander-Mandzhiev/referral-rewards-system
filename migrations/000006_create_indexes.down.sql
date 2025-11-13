-- Drop indexes for user_social_links table
DROP INDEX IF EXISTS idx_user_social_links_platform;

-- Drop indexes for transactions table
DROP INDEX IF EXISTS idx_transactions_related_user_id;
DROP INDEX IF EXISTS idx_transactions_created_at;
DROP INDEX IF EXISTS idx_transactions_type;
DROP INDEX IF EXISTS idx_transactions_user_id;

-- Drop indexes for user_tasks table
DROP INDEX IF EXISTS idx_user_tasks_completed_at;
DROP INDEX IF EXISTS idx_user_tasks_status;
DROP INDEX IF EXISTS idx_user_tasks_task_id;

-- Drop indexes for users table
DROP INDEX IF EXISTS idx_users_balance;
DROP INDEX IF EXISTS idx_users_referrer_id;

