-- 修复videos表的status枚举类型，添加processing值
-- 执行此SQL语句以修复数据库枚举类型

ALTER TABLE videos 
MODIFY COLUMN status ENUM('pending', 'processing', 'approved', 'rejected') 
DEFAULT 'pending' 
COMMENT '审核状态';

