#!/bin/bash

# 设置 MySQL 密码环境变量
export MYSQLD_EXPORTER_PASSWORD="your_actual_password"

echo "启动 MySQL Exporter 连接到 10.211.55.30..."

./mysqld_exporter \
  --config.my-cnf=remote_mysql.cnf \
  --web.listen-address=:9104 \
  --web.telemetry-path=/metrics \
  --log.level=info \
  --collect.global_status \
  --collect.global_variables \
  --collect.slave_status \
  --collect.info_schema.processlist

echo "MySQL Exporter 已启动"
echo "访问 http://localhost:9104/metrics 查看指标"
echo "访问 http://localhost:9104/ 查看状态页面"