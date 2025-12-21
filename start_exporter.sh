#!/bin/bash

# 使用远程 MySQL 配置文件启动
./mysqld_exporter \
  --config.my-cnf=remote_mysql.cnf \
  --web.listen-address=:9104 \
  --web.telemetry-path=/metrics \
  --log.level=info \
  --collect.global_status \
  --collect.global_variables \
  --collect.slave_status \
  --collect.info_schema.processlist \
  --collect.info_schema.tables \
  --collect.perf_schema.eventsstatements

echo "MySQL Exporter started on http://localhost:9104/metrics"