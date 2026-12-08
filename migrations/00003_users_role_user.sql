-- +goose Up
ALTER TABLE users DROP CONSTRAINT IF EXISTS users_role_check;
UPDATE users SET role = 'user' WHERE role = 'captain';
ALTER TABLE users ALTER COLUMN role SET DEFAULT 'user';
ALTER TABLE users ADD CONSTRAINT users_role_check CHECK (role IN ('user', 'admin'));

-- +goose Down
ALTER TABLE users DROP CONSTRAINT IF EXISTS users_role_check;
UPDATE users SET role = 'captain' WHERE role = 'user';
ALTER TABLE users ALTER COLUMN role SET DEFAULT 'captain';
ALTER TABLE users ADD CONSTRAINT users_role_check CHECK (role IN ('captain', 'admin'));
