-- Add user_id column to todos table 
ALTER TABLE todos ADD COLUMN user_id INTEGER;

-- Add foreign key constraints
ALTER TABLE todos ADD CONSTRAINT fk_todos_user_id
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE;

-- Create index for faster queries by user_id
CREATE INDEX idx_todos_user_id ON todos(user_id)