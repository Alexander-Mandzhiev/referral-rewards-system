-- Create ENUM type for user_task status
CREATE TYPE user_task_status AS ENUM ('pending', 'completed', 'verified');

-- Table: user_tasks
CREATE TABLE user_tasks (
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    task_id UUID NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    status user_task_status DEFAULT 'pending' NOT NULL,
    completed_at TIMESTAMP,
    reward_earned INTEGER DEFAULT 0 NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP NOT NULL,
    PRIMARY KEY (user_id, task_id)
);

