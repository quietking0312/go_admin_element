-- =====================================================
-- Admin 管理系统数据库脚本 (幂等版本)
-- 数据库: admin
-- 表: user(用户表), role(角色表), menu(菜单表), operation_log(操作日志表)
-- 特性: 支持重复执行，不会报错
-- =====================================================

-- 创建数据库 (如果不存在)
CREATE DATABASE IF NOT EXISTS `admin` DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

USE `admin`;

-- 禁用外键检查，避免删除表时的外键约束错误
SET FOREIGN_KEY_CHECKS = 0;

-- =====================================================
-- 1. 角色表 (role)
-- =====================================================
CREATE TABLE IF NOT EXISTS `role` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    `role_name` VARCHAR(50) NOT NULL COMMENT '角色名称',
    `role_code` VARCHAR(50) NOT NULL COMMENT '角色编码',
    `description` VARCHAR(200) NOT NULL DEFAULT '' COMMENT '角色描述',
    `status` TINYINT NOT NULL DEFAULT 1 COMMENT '状态: 0-禁用, 1-启用',
    `sort_order` INT NOT NULL DEFAULT 0 COMMENT '排序',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    `deleted_at` DATETIME DEFAULT NULL COMMENT '删除时间(软删除)',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_role_code` (`role_code`),
    KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='角色表';

-- =====================================================
-- 2. 用户表 (user)
-- =====================================================
CREATE TABLE IF NOT EXISTS `user` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    `username` VARCHAR(50) NOT NULL COMMENT '用户名',
    `password` VARCHAR(100) NOT NULL COMMENT '密码(加密存储)',
    `nickname` VARCHAR(50) NOT NULL DEFAULT '' COMMENT '昵称',
    `email` VARCHAR(100) NOT NULL DEFAULT '' COMMENT '邮箱',
    `phone` VARCHAR(20) NOT NULL DEFAULT '' COMMENT '手机号',
    `avatar` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '头像URL',
    `role_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '角色ID',
    `status` TINYINT NOT NULL DEFAULT 1 COMMENT '状态: 0-禁用, 1-启用',
    `last_login_time` DATETIME DEFAULT NULL COMMENT '最后登录时间',
    `last_login_ip` VARCHAR(50) NOT NULL DEFAULT '' COMMENT '最后登录IP',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    `deleted_at` DATETIME DEFAULT NULL COMMENT '删除时间(软删除)',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_username` (`username`),
    UNIQUE KEY `uk_email` (`email`),
    KEY `idx_role_id` (`role_id`),
    KEY `idx_status` (`status`),
    KEY `idx_created_at` (`created_at`),
    CONSTRAINT `fk_user_role` FOREIGN KEY (`role_id`) REFERENCES `role` (`id`) ON DELETE SET DEFAULT ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户表';

-- =====================================================
-- 3. 菜单/权限表 (menu)
-- =====================================================
CREATE TABLE IF NOT EXISTS `menu` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    `parent_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '父菜单ID, 0为顶级菜单',
    `menu_name` VARCHAR(50) NOT NULL COMMENT '菜单名称',
    `menu_code` VARCHAR(50) NOT NULL DEFAULT '' COMMENT '菜单编码(权限标识)',
    `path` VARCHAR(200) NOT NULL DEFAULT '' COMMENT '路由路径',
    `component` VARCHAR(200) NOT NULL DEFAULT '' COMMENT '组件路径',
    `icon` VARCHAR(50) NOT NULL DEFAULT '' COMMENT '菜单图标',
    `menu_type` TINYINT NOT NULL DEFAULT 1 COMMENT '菜单类型: 1-目录, 2-菜单, 3-按钮',
    `permission` VARCHAR(100) NOT NULL DEFAULT '' COMMENT '权限标识(如: user:add)',
    `sort_order` INT NOT NULL DEFAULT 0 COMMENT '排序',
    `status` TINYINT NOT NULL DEFAULT 1 COMMENT '状态: 0-禁用, 1-启用',
    `is_hidden` TINYINT NOT NULL DEFAULT 0 COMMENT '是否隐藏: 0-显示, 1-隐藏',
    `is_external` TINYINT NOT NULL DEFAULT 0 COMMENT '是否外链: 0-否, 1-是',
    `external_link` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '外链地址',
    `keep_alive` TINYINT NOT NULL DEFAULT 0 COMMENT '是否缓存: 0-否, 1-是',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    `deleted_at` DATETIME DEFAULT NULL COMMENT '删除时间(软删除)',
    PRIMARY KEY (`id`),
    KEY `idx_parent_id` (`parent_id`),
    KEY `idx_menu_type` (`menu_type`),
    KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='菜单权限表';

-- =====================================================
-- 4. 角色菜单关联表 (role_menu)
-- =====================================================
CREATE TABLE IF NOT EXISTS `role_menu` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    `role_id` BIGINT UNSIGNED NOT NULL COMMENT '角色ID',
    `menu_id` BIGINT UNSIGNED NOT NULL COMMENT '菜单ID',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_role_menu` (`role_id`, `menu_id`),
    KEY `idx_role_id` (`role_id`),
    KEY `idx_menu_id` (`menu_id`),
    CONSTRAINT `fk_role_menu_role` FOREIGN KEY (`role_id`) REFERENCES `role` (`id`) ON DELETE CASCADE ON UPDATE CASCADE,
    CONSTRAINT `fk_role_menu_menu` FOREIGN KEY (`menu_id`) REFERENCES `menu` (`id`) ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='角色菜单关联表';

-- =====================================================
-- 5. 操作日志表 (operation_log)
-- =====================================================
CREATE TABLE IF NOT EXISTS `operation_log` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    `user_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '操作用户ID',
    `username` VARCHAR(50) NOT NULL DEFAULT '' COMMENT '操作用户名',
    `module` VARCHAR(50) NOT NULL DEFAULT '' COMMENT '操作模块',
    `action` VARCHAR(50) NOT NULL DEFAULT '' COMMENT '操作类型',
    `description` VARCHAR(500) NOT NULL DEFAULT '' COMMENT '操作描述',
    `request_method` VARCHAR(10) NOT NULL DEFAULT '' COMMENT '请求方法(GET/POST/PUT/DELETE)',
    `request_url` VARCHAR(500) NOT NULL DEFAULT '' COMMENT '请求URL',
    `request_params` TEXT NOT NULL COMMENT '请求参数',
    `response_data` TEXT NOT NULL COMMENT '响应数据',
    `ip` VARCHAR(50) NOT NULL DEFAULT '' COMMENT '操作IP',
    `ip_location` VARCHAR(100) NOT NULL DEFAULT '' COMMENT 'IP归属地',
    `user_agent` VARCHAR(500) NOT NULL DEFAULT '' COMMENT '浏览器UA',
    `execute_time` INT NOT NULL DEFAULT 0 COMMENT '执行时长(ms)',
    `status` TINYINT NOT NULL DEFAULT 1 COMMENT '操作状态: 0-失败, 1-成功',
    `error_msg` TEXT NOT NULL COMMENT '错误信息',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    PRIMARY KEY (`id`),
    KEY `idx_user_id` (`user_id`),
    KEY `idx_module` (`module`),
    KEY `idx_action` (`action`),
    KEY `idx_status` (`status`),
    KEY `idx_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='操作日志表';

-- 重新启用外键检查
SET FOREIGN_KEY_CHECKS = 1;

-- 修复操作日志表字符集（如果已存在的表字符集不正确）
ALTER TABLE IF EXISTS `operation_log` 
    CONVERT TO CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

-- 修复 TEXT 字段字符集（MariaDB/MySQL 某些版本需要单独设置）
ALTER TABLE IF EXISTS `operation_log` 
    MODIFY `request_params` TEXT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '请求参数',
    MODIFY `response_data` TEXT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '响应数据',
    MODIFY `error_msg` TEXT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '错误信息';

-- =====================================================
-- 初始化数据 (使用 INSERT IGNORE 避免重复插入报错)
-- =====================================================

-- 初始化角色 (忽略重复)
INSERT IGNORE INTO `role` (`id`, `role_name`, `role_code`, `description`, `status`, `sort_order`) VALUES
(1, '超级管理员', 'super_admin', '拥有所有权限', 1, 1),
(2, '普通管理员', 'admin', '拥有部分管理权限', 1, 2),
(3, '普通用户', 'user', '普通用户权限', 1, 3);

-- 初始化菜单 (忽略重复)
-- 注意：仪表盘是静态路由，不从数据库加载
-- 先插入顶级菜单
INSERT IGNORE INTO `menu` (`id`, `parent_id`, `menu_name`, `menu_code`, `path`, `component`, `icon`, `menu_type`, `permission`, `sort_order`) VALUES
(1, 0, '系统管理', 'system', '/system', '', 'Setting', 1, '', 1),
(5, 0, '日志管理', 'log', '/log', '', 'Document', 1, '', 2);

-- 再插入子菜单
INSERT IGNORE INTO `menu` (`id`, `parent_id`, `menu_name`, `menu_code`, `path`, `component`, `icon`, `menu_type`, `permission`, `sort_order`) VALUES
(2, 1, '用户管理', 'system:user', '/system/user', 'views/system/user/index', 'User', 2, 'user:list', 1),
(3, 1, '角色管理', 'system:role', '/system/role', 'views/system/role/index', 'UserFilled', 2, 'role:list', 2),
(4, 1, '菜单管理', 'system:menu', '/system/menu', 'views/system/menu/index', 'Menu', 2, 'menu:list', 3),
(6, 5, '操作日志', 'log:operation', '/log/operation', 'views/log/operation/index', 'DocumentChecked', 2, 'log:operation:list', 1),
(7, 6, '删除日志', 'log:operation:delete', '', '', '', 3, 'log:delete', 1);

-- 初始化超级管理员用户 (密码: admin123)
-- 密码使用 bcrypt 加密: $2a$10$rSqgwcqvgbvN.nqVSkWoJu23UhobV7MQeKYZ4x7uanPKOiwcCtO46
-- 使用 ON DUPLICATE KEY UPDATE 更新已存在的用户
INSERT INTO `user` (`id`, `username`, `password`, `nickname`, `email`, `phone`, `role_id`, `status`) VALUES
(1, 'admin', '$2a$10$rSqgwcqvgbvN.nqVSkWoJu23UhobV7MQeKYZ4x7uanPKOiwcCtO46', '管理员', 'admin@example.com', '13800138000', 1, 1)
ON DUPLICATE KEY UPDATE
    `role_id` = VALUES(`role_id`),
    `status` = VALUES(`status`);

-- 为超级管理员分配所有菜单权限 (忽略重复)
INSERT IGNORE INTO `role_menu` (`role_id`, `menu_id`)
SELECT 1, id FROM menu WHERE deleted_at IS NULL OR deleted_at = '1970-01-01 00:00:00';

-- 为普通管理员分配日志管理权限（包括删除按钮）
-- 日志管理模块菜单
INSERT IGNORE INTO `role_menu` (`role_id`, `menu_id`) VALUES
(2, 5),  -- 日志管理目录
(2, 6),  -- 操作日志菜单
(2, 7);  -- 删除日志按钮权限

-- =====================================================
-- 完成
-- =====================================================
SELECT 'Database initialization completed successfully!' AS message;
