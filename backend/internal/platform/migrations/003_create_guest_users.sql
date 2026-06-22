-- 游客用户池：创建10000个游客用户 (guest_1 到 guest_10000)
-- 密码使用随机哈希，游客登录不校验密码

DO $$
DECLARE
    i INTEGER;
    guest_password_hash VARCHAR(255) := '$2a$10$GuestPasswordHashForGuestUsersOnlyDoNotUseForRealAuth';
    now_ts BIGINT := EXTRACT(EPOCH FROM NOW());
BEGIN
    FOR i IN 1..10000 LOOP
        INSERT INTO users (username, password_hash, real_name, status, created_at, updated_at)
        VALUES (
            'guest_' || i,
            guest_password_hash,
            '游客用户' || i,
            1,
            now_ts,
            now_ts
        )
        ON CONFLICT (username) DO NOTHING;
    END LOOP;
END $$;

-- 添加游客角色索引（便于查询）
CREATE INDEX IF NOT EXISTS idx_users_username_guest ON users(username) WHERE username LIKE 'guest_%';
