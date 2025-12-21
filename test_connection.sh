#!/bin/bash

echo "测试 MySQL 连接到 10.211.55.30..."

# 方法1: 使用命令行参数测试
./mysqld_exporter \
  --mysqld.address=10.211.55.30:3306 \
  --mysqld.username=exporter \
  --web.listen-address=:9104 \
  --collect.global_status \
  --collect.global_variables &

EXPORTER_PID=$!
sleep 5

echo "检查 exporter 是否正常启动..."
curl -s http://localhost:9104/metrics | head -10

kill $EXPORTER_PID
echo "测试完成"