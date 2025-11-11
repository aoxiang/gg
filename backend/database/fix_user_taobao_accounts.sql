-- 修复 user_taobao_accounts 表结构
-- 如果 created_at 字段不存在，则添加它

ALTER TABLE `user_taobao_accounts` 
ADD COLUMN IF NOT EXISTS `created_at` datetime(3) NULL COMMENT '创建时间';

-- 如果表已经存在但没有 created_at 字段，上面的语句会添加它
-- 如果字段已存在，则不会报错（取决于 MySQL 版本）

