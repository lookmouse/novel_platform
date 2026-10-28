-- database/init.sql

-- 1. 创建用户库
CREATE DATABASE IF NOT EXISTS novel_platform_user CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

-- 2. 创建内容库
CREATE DATABASE IF NOT EXISTS novel_platform_content CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

-- 创建审核库
CREATE DATABASE IF NOT EXISTS novel_platform_audit CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
-- 3. 确保你的用户 (lookmouse) 拥有这两个新库的所有权限
GRANT ALL PRIVILEGES ON novel_platform_user.* TO 'lookmouse'@'%';
GRANT ALL PRIVILEGES ON novel_platform_content.* TO 'lookmouse'@'%';
GRANT ALL PRIVILEGES ON novel_platform_audit.* TO 'lookmouse'@'%';
-- 4. 刷新权限
FLUSH PRIVILEGES;