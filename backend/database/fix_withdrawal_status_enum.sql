-- 修复 withdrawals 表的 status 枚举类型
-- 添加 waiting_payment 和 completed 状态

ALTER TABLE withdrawals 
MODIFY COLUMN status ENUM('pending', 'waiting_payment', 'completed', 'rejected') 
DEFAULT 'pending' 
COMMENT '提现状态';

