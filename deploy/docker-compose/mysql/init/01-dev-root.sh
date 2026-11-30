#!/bin/bash
# 由 MySQL 镜像的入口脚本加载，复用已认证的本地 socket 客户端。
"${mysql[@]}" <<'SQL'
SELECT CONCAT('CREATE USER ''root''@''%'' IDENTIFIED WITH ', plugin, ' AS ', QUOTE(authentication_string))
INTO @create_dev_root
FROM mysql.user
WHERE User = 'root' AND Host = 'localhost';
PREPARE create_dev_root FROM @create_dev_root;
EXECUTE create_dev_root;
DEALLOCATE PREPARE create_dev_root;
GRANT ALL PRIVILEGES ON dev.* TO 'root'@'%';
SQL
