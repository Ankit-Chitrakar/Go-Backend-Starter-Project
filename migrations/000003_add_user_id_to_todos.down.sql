-- Drop index
DROP INDEX IF EXISTS idx_todos_user_id;

-- Drop foreign key constraint
ALTER TABLE todos DROP CONSTRAINT IF EXISTS fk_todos_user_id;

-- Remove user_id column
ALTER TABLE todos DROP COLUMN IF EXISTS user_id;