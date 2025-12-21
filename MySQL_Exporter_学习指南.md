# MySQL Exporter 代码学习指南

## 0. 新增指标快速索引

本项目在原有 mysqld_exporter 基础上新增了以下用户监控指标：

### 0.1 新增指标列表

| 指标名称 | 类型 | 标签 | 说明 | 数据源 |
|---------|------|------|------|--------|
| `mysql_user_password_expired` | Gauge | `mysql_user`, `hostmask` | 用户密码是否过期 (1=过期, 0=未过期) | `mysql.user` |
| `mysql_user_account_locked` | Gauge | `mysql_user`, `hostmask` | 用户账户是否被锁定 (1=锁定, 0=未锁定) | `mysql.user` |
| `mysql_user_active_connections` | Gauge | `mysql_user`, `hostmask` | 用户当前活跃连接数 | `information_schema.PROCESSLIST` |
| `mysql_user_total_connections` | Counter | `mysql_user`, `hostmask` | 用户历史总连接数 | `performance_schema.accounts` |
| `mysql_user_access_denied_errors` | Counter | `error_type`, `hostmask` | 访问拒绝错误次数（包括认证失败、权限不足等） | `performance_schema.events_errors_summary_global_by_error` |

### 0.2 错误类型说明

`mysql_user_access_denied_errors` 指标的 `error_type` 标签值：

- `access_denied` - 用户认证失败，用户名或密码错误 (MySQL 错误码 1045)
- `db_access_denied` - 数据库访问被拒绝，用户无权访问指定数据库 (MySQL 错误码 1044)
- `table_access_denied` - 表访问被拒绝，用户无权访问指定表 (MySQL 错误码 1142)
- `column_access_denied` - 列访问被拒绝，用户无权访问指定列 (MySQL 错误码 1143)

### 0.3 快速查看指标

```bash
# 查看所有用户相关指标
curl -s http://localhost:9104/metrics | grep mysql_user_

# 查看特定指标
curl -s http://localhost:9104/metrics | grep mysql_user_password_expired
curl -s http://localhost:9104/metrics | grep mysql_user_active_connections
curl -s http://localhost:9104/metrics | grep mysql_user_failed_login_attempts
```

### 0.4 所需权限

```sql
-- 完整权限（支持所有新增功能）
CREATE USER 'mysqld_exporter'@'%' IDENTIFIED BY 'Exporter@2024!' WITH MAX_USER_CONNECTIONS 3;
GRANT PROCESS, REPLICATION CLIENT, SELECT ON *.* TO 'mysqld_exporter'@'%';
GRANT SELECT ON performance_schema.* TO 'mysqld_exporter'@'%';
FLUSH PRIVILEGES;
```

## 1. 项目概览

这是一个 Prometheus MySQL 监控指标导出器，主要功能包括：

- 连接 MySQL 数据库
- 收集各种性能指标和状态信息
- 将数据转换为 Prometheus 格式并暴露 HTTP 接口

## 2. 学习路径

### 2.1 第一阶段：核心架构理解

#### 2.1.1 主入口文件 (`mysqld_exporter.go`)
- 命令行参数解析
- HTTP 服务器设置
- 多目标支持机制

#### 2.1.2 配置管理 (`config/config.go`)
- MySQL 连接配置
- 认证模块处理

### 2.2 第二阶段：收集器架构

#### 2.2.1 收集器接口 (`collector/collector.go`)
- `Scraper` 接口定义
- 通用工具函数（`parseStatus`, `parsePrivilege`）
- 指标描述符创建

#### 2.2.2 导出器核心 (`collector/exporter.go`)
- 主收集器实现
- 数据库连接管理
- 指标收集协调

### 2.3 第三阶段：具体收集器实现

#### 2.3.1 基础收集器（按重要性学习）
- `global_status.go` - 全局状态指标
- `global_variables.go` - 全局变量
- `slave_status.go` - 主从复制状态

#### 2.3.2 性能模式收集器
- `perf_schema_*.go` 系列文件
- MySQL Performance Schema 的使用

#### 2.3.3 信息模式收集器
- `info_schema_*.go` 系列文件
- 从系统表收集指标的方法

## 3. 核心概念

### 3.1 关键设计模式
- **Scraper 模式**：每个收集器实现 `Scraper` 接口
- **指标类型**：Counter、Gauge、Histogram 的使用
- **标签处理**：为指标添加维度信息
- **错误处理**：数据库连接失败、查询错误的处理

### 3.2 技术栈
- Go 语言的 `database/sql` 包
- Prometheus Go 客户端库
- MySQL 驱动和连接管理
- HTTP 服务和路由

## 4. 环境搭建

### 4.1 依赖管理和构建

```bash
# 1. 整理依赖
go mod tidy

# 2. 验证依赖完整性
go mod verify

# 3. 构建项目
go build -v
# 或者使用 Makefile
make build

# 4. 查看帮助
./mysqld_exporter --help
```

### 4.2 学习建议

1. **阅读测试文件**
   - 每个 `*_test.go` 文件都有很好的使用示例
   - 了解如何模拟数据库查询

2. **调试单个收集器**
   - 使用 `--collect.xxx` 参数只启用特定收集器
   - 观察 `/metrics` 端点的输出

3. **理解 MySQL 知识**
   - Performance Schema 的表结构
   - Information Schema 的用途
   - MySQL 状态变量的含义

## 5. 数据库连接配置

### 5.0 快速搭建测试环境

如果你没有现成的 MySQL 服务器，可以使用 Docker 快速搭建测试环境：

#### 5.0.1 启动 MySQL 8.0 容器

```bash
sudo docker run -d \
  --name mysql8 \
  --restart=always \
  -p 3306:3306 \
  -e MYSQL_ROOT_PASSWORD=Root123456 \
  -e MYSQL_DATABASE=testdb \
  -e MYSQL_USER=admin \
  -e MYSQL_PASSWORD=Admin123456 \
  -v mysql_data:/var/lib/mysql \
  mysql:8.0
```

#### 5.0.2 启动 MySQL 5.7 容器（可选）

```bash
sudo docker run -d \
  --name mysql57 \
  --restart=always \
  -p 3307:3306 \
  -e MYSQL_ROOT_PASSWORD=Root123456 \
  -e MYSQL_DATABASE=testdb \
  -e MYSQL_USER=admin \
  -e MYSQL_PASSWORD=Admin123456 \
  -v mysql57_data:/var/lib/mysql \
  mysql:5.7
```

#### 5.0.3 验证容器运行

```bash
# 检查容器状态
docker ps | grep mysql

# 连接测试
mysql -h 127.0.0.1 -P 3306 -u root -pRoot123456
mysql -h 127.0.0.1 -P 3307 -u root -pRoot123456  # 如果启动了 5.7
```

### 5.1 快速配置步骤

#### 5.1.1 创建监控用户

在 MySQL 服务器上执行以下 SQL（一步完成）：

```sql
CREATE USER 'mysqld_exporter'@'%' IDENTIFIED BY 'Exporter@2024!' WITH MAX_USER_CONNECTIONS 3;
GRANT PROCESS, REPLICATION CLIENT, SELECT ON *.* TO 'mysqld_exporter'@'%';
GRANT SELECT ON performance_schema.* TO 'mysqld_exporter'@'%';
FLUSH PRIVILEGES;
```

**权限说明：**
- `PROCESS` - 查看所有用户的进程信息（`information_schema.PROCESSLIST`）
- `REPLICATION CLIENT` - 查看主从复制状态
- `SELECT ON *.*` - 查询所有数据库的表结构和数据（包括 `mysql.user`）
- `SELECT ON performance_schema.*` - 查询性能模式表（用于连接历史和失败登录统计）

**注意：** 如果你的 MySQL 版本较老或 performance_schema 未启用，可以只使用基础权限：
```sql
-- 最小权限版本（不包含 performance_schema 功能）
CREATE USER 'mysqld_exporter'@'%' IDENTIFIED BY 'Exporter@2024!' WITH MAX_USER_CONNECTIONS 3;
GRANT PROCESS, REPLICATION CLIENT, SELECT ON *.* TO 'mysqld_exporter'@'%';
FLUSH PRIVILEGES;
```

#### 5.1.2 创建配置文件

创建 `remote_mysql.cnf` 文件：

**生产环境示例：**
```ini
[client]
host=10.211.55.30
port=3306
user=mysqld_exporter
password=Exporter@2024!

# 如果 MySQL 服务器使用自签名证书或测试环境，可以跳过 SSL 验证
# tls=skip-verify
```

**Docker 测试环境示例：**
```ini
[client]
host=127.0.0.1
port=3306
user=mysqld_exporter
password=Exporter@2024!

# Docker 环境通常不需要 SSL
# tls=skip-verify
```

#### 5.1.3 启动服务

```bash
./mysqld_exporter --config.my-cnf=remote_mysql.cnf
```

#### 5.1.4 验证运行

```bash
curl http://localhost:9104/metrics
```

### 5.2 配置参数说明

| 参数 | 说明 | 默认值 |
|------|------|--------|
| `host` | MySQL 服务器地址 | localhost |
| `port` | MySQL 端口 | 3306 |
| `user` | 监控用户名 | - |
| `password` | 用户密码 | - |
| `tls` | SSL 配置 | - |

### 5.3 权限升级（支持新功能）

如果你已经有现有的监控用户，需要升级权限以支持连接统计和失败登录监控：

```sql
-- 为现有用户添加 performance_schema 权限
GRANT SELECT ON performance_schema.* TO 'mysqld_exporter'@'%';
FLUSH PRIVILEGES;

-- 验证权限是否正确
SHOW GRANTS FOR 'mysqld_exporter'@'%';
```

**预期输出应包含：**
```
GRANT PROCESS, REPLICATION CLIENT, SELECT ON *.* TO `mysqld_exporter`@`%`
GRANT SELECT ON `performance_schema`.* TO `mysqld_exporter`@`%`
```

### 5.4 多目标配置

可以在同一个配置文件中配置多个 MySQL 实例：

**生产环境多实例：**
```ini
[client]
host=10.211.55.30
port=3306
user=mysqld_exporter
password=Exporter@2024!

[client.server1]
host=10.211.55.31
port=3306
user=mysqld_exporter
password=Exporter@2024!

[client.server2]
host=10.211.55.32
port=3306
user=mysqld_exporter
password=Exporter@2024!
```

**Docker 环境多版本：**
```ini
[client]
host=127.0.0.1
port=3306
user=mysqld_exporter
password=Exporter@2024!

[client.mysql57]
host=127.0.0.1
port=3307
user=mysqld_exporter
password=Exporter@2024!
```

## 6. 项目结构

### 6.1 核心文件结构

```
mysqld_exporter/
├── mysqld_exporter.go          # 主入口文件
├── collector/
│   ├── collector.go            # 收集器接口和工具函数
│   ├── exporter.go            # 主收集器实现
│   ├── global_status.go       # 全局状态收集器
│   ├── global_variables.go    # 全局变量收集器
│   ├── slave_status.go        # 主从状态收集器
│   ├── perf_schema_*.go       # 性能模式收集器系列
│   └── info_schema_*.go       # 信息模式收集器系列
├── config/
│   └── config.go              # 配置管理
└── README.md                  # 项目文档
```

### 6.2 进阶学习方向

1. **多目标支持**：理解 `/probe` 端点的实现
2. **性能优化**：连接池、查询优化
3. **监控最佳实践**：哪些指标最重要，如何设置告警

## 7. 实战 Demo

### 7.1 Demo 1: 扩展 ScrapeUser 收集器

本 Demo 演示如何在现有的 `ScrapeUser` 收集器中添加自定义指标。

#### 7.1.1 需求分析

为 MySQL 用户监控添加两个新指标：
- `mysql_password_expired` - 用户密码是否过期
- ` ` - 用户账户是否被锁定

#### 7.1.2 实现步骤

##### 7.1.2.1 修改 SQL 查询

在 `collector/mysql_user.go` 中修改查询：

```go
const mysqlUserQuery = `
  SELECT
    user,
    host,
    // ... 其他字段
    max_user_connections,
    password_expired,    // 新增
    account_locked       // 新增
  FROM mysql.user
`
```

##### 7.1.2.2 添加指标描述符

```go
userPasswordExpiredDesc = prometheus.NewDesc(
    prometheus.BuildFQName(namespace, mysqlSubsystem, "password_expired"),
    "Whether the user password is expired (1=expired, 0=not expired).",
    labelNames, nil)
userAccountLockedDesc = prometheus.NewDesc(
    prometheus.BuildFQName(namespace, mysqlSubsystem, "account_locked"),
    "Whether the user account is locked (1=locked, 0=unlocked).",
    labelNames, nil)
```

##### 7.1.2.3 声明变量并扫描数据

```go
var (
    // ... 其他变量
    password_expired string
    account_locked   string
)

err = userRows.Scan(
    // ... 其他字段
    &password_expired,
    &account_locked,
)
```

##### 7.1.2.4 发送指标

```go
// 使用 parsePrivilege 解析 Y/N 格式
if passwordExpiredValue, ok := parsePrivilege([]byte(password_expired)); ok {
    ch <- prometheus.MustNewConstMetric(userPasswordExpiredDesc, prometheus.GaugeValue, passwordExpiredValue, user, host)
}
if accountLockedValue, ok := parsePrivilege([]byte(account_locked)); ok {
    ch <- prometheus.MustNewConstMetric(userAccountLockedDesc, prometheus.GaugeValue, accountLockedValue, user, host)
}
```

#### 7.1.3 关键要点

1. **解析函数选择**：MySQL 的 Y/N 字段使用 `parsePrivilege()` 而不是 `parseStatus()`
2. **重新编译**：修改代码后必须运行 `go build -v`
3. **调试技巧**：使用 `--log.level=debug` 查看详细日志

#### 7.1.4 验证结果

##### 7.1.4.1 启动服务

```bash
./mysqld_exporter --config.my-cnf=remote_mysql.cnf
```

##### 7.1.4.2 查看指标

```bash
# 查看密码过期指标
curl -s http://localhost:9104/metrics | grep mysql_user_password

# 查看账户锁定指标
curl -s http://localhost:9104/metrics | grep mysql_user_account
```

##### 7.1.4.3 输出示例

```
mysql_user_password_expired{hostmask="%",mysql_user="mysqld_exporter"} 0
mysql_user_account_locked{hostmask="localhost",mysql_user="mysql.sys"} 1
```

#### 7.1.5 扩展思路

基于这个模式，你可以添加更多 MySQL 用户相关指标：

1. 用户创建时间
2. 最后登录时间  
3. SSL 配置状态
4. 资源限制设置

### 7.2 Demo 2: 添加用户连接统计指标

本 Demo 演示如何添加用户连接和使用统计相关的指标，通过查询 `information_schema.PROCESSLIST` 表来获取实时连接信息。

#### 7.2.1 需求分析

为 MySQL 用户监控添加连接和使用统计指标：
- `mysql_active_connections` - 每个用户当前的活跃连接数
- `mysql_total_connections` - 每个用户的历史总连接数（来自 performance_schema）
- `mysql_access_denied_errors` - 访问拒绝错误统计（包括认证失败、权限不足等）

#### 7.2.2 实现步骤

##### 7.2.2.1 添加连接查询 SQL

在 `collector/mysql_user.go` 中添加新的查询：

```go
// 查询当前活跃连接数
const mysqlUserConnectionsQuery = `
  SELECT 
    USER as user,
    HOST as host,
    COUNT(*) as active_connections
  FROM information_schema.PROCESSLIST 
  WHERE USER IS NOT NULL AND USER != 'system user'
  GROUP BY USER, HOST
`

// 查询历史连接统计（需要 performance_schema 启用）
const mysqlUserConnectionHistoryQuery = `
  SELECT 
    USER as user,
    HOST as host,
    CURRENT_CONNECTIONS as current_connections,
    TOTAL_CONNECTIONS as total_connections
  FROM performance_schema.accounts
  WHERE USER IS NOT NULL
`

// 查询失败登录统计 - 按错误类型分类
const mysqlUserFailedLoginsQuery = `
  SELECT 
    CASE ERROR_NUMBER
      WHEN 1045 THEN 'access_denied'
      WHEN 1044 THEN 'db_access_denied'
      WHEN 1142 THEN 'table_access_denied'
      WHEN 1143 THEN 'column_access_denied'
      ELSE CONCAT('error_', ERROR_NUMBER)
    END as error_type,
    'all' as hostmask,
    COALESCE(SUM_ERROR_RAISED, 0) as failed_attempts
  FROM performance_schema.events_errors_summary_global_by_error 
  WHERE ERROR_NUMBER IN (1045, 1044, 1142, 1143)
    AND SUM_ERROR_RAISED > 0
`
```

##### 7.2.2.2 添加指标描述符

```go
userPasswordExpiredDesc = prometheus.NewDesc(
    prometheus.BuildFQName(namespace, "user", "password_expired"),
    "Whether the user password is expired (1=expired, 0=not expired).",
    labelNames, nil)
userAccountLockedDesc = prometheus.NewDesc(
    prometheus.BuildFQName(namespace, "user", "account_locked"),
    "Whether the user account is locked (1=locked, 0=unlocked).",
    labelNames, nil)
userActiveConnectionsDesc = prometheus.NewDesc(
    prometheus.BuildFQName(namespace, "user", "active_connections"),
    "The number of active connections by user.",
    labelNames, nil)
userTotalConnectionsDesc = prometheus.NewDesc(
    prometheus.BuildFQName(namespace, "user", "total_connections"),
    "The total number of connections by user (historical).",
    labelNames, nil)
userFailedLoginsDesc = prometheus.NewDesc(
    prometheus.BuildFQName(namespace, "user", "failed_login_attempts"),
    "The number of failed login attempts by error type.",
    []string{"error_type", "hostmask"}, nil)
```

##### 7.2.2.3 实现连接统计收集函数

**活跃连接统计：**
```go
// scrapeUserConnections 收集用户连接统计信息
func scrapeUserConnections(ctx context.Context, db *sql.DB, ch chan<- prometheus.Metric, logger *slog.Logger) error {
    connectionRows, err := db.QueryContext(ctx, mysqlUserConnectionsQuery)
    if err != nil {
        return fmt.Errorf("failed to query user connections: %w", err)
    }
    defer connectionRows.Close()

    var (
        user              string
        host              string
        activeConnections uint32
    )

    for connectionRows.Next() {
        err = connectionRows.Scan(&user, &host, &activeConnections)
        if err != nil {
            logger.Warn("Failed to scan connection row", "error", err)
            continue
        }

        // 清理 host 格式，移除端口号
        hostParts := strings.Split(host, ":")
        cleanHost := hostParts[0]

        logger.Debug("Adding active_connections metric", "user", user, "host", cleanHost, "connections", activeConnections)
        ch <- prometheus.MustNewConstMetric(
            userActiveConnectionsDesc,
            prometheus.GaugeValue,
            float64(activeConnections),
            user, cleanHost,
        )
    }

    return connectionRows.Err()
}
```

**失败登录统计（带 NULL 值处理）：**
```go
// scrapeUserFailedLogins 收集用户失败登录统计信息
func scrapeUserFailedLogins(ctx context.Context, db *sql.DB, ch chan<- prometheus.Metric, logger *slog.Logger) error {
    // 检查表是否存在
    var tableExists int
    checkTableQuery := `
        SELECT COUNT(*) 
        FROM information_schema.tables 
        WHERE table_schema = 'performance_schema' 
          AND table_name = 'events_errors_summary_global_by_error'
    `
    
    if err := db.QueryRowContext(ctx, checkTableQuery).Scan(&tableExists); err != nil {
        return fmt.Errorf("failed to check table existence: %w", err)
    }
    
    if tableExists == 0 {
        logger.Debug("performance_schema.events_errors_summary_global_by_error table not available")
        return nil
    }

    failedRows, err := db.QueryContext(ctx, mysqlUserFailedLoginsQuery)
    if err != nil {
        return fmt.Errorf("failed to query user failed logins: %w", err)
    }
    defer failedRows.Close()

    var (
        errorType      string
        hostmask       string
        failedAttempts sql.NullInt64  // 使用 NullInt64 处理可能的 NULL 值
    )

    for failedRows.Next() {
        err = failedRows.Scan(&errorType, &hostmask, &failedAttempts)
        if err != nil {
            logger.Warn("Failed to scan failed login row", "error", err)
            continue
        }

        // 跳过空错误类型或无效数据
        if errorType == "" || !failedAttempts.Valid {
            continue
        }

        logger.Debug("Adding failed_login_attempts metric", "error_type", errorType, "hostmask", hostmask, "attempts", failedAttempts.Int64)
        ch <- prometheus.MustNewConstMetric(
            userFailedLoginsDesc,
            prometheus.CounterValue,
            float64(failedAttempts.Int64),
            errorType, hostmask,
        )
    }

    return failedRows.Err()
}
```

##### 7.2.2.4 在主 Scrape 函数中调用

```go
// 收集活跃连接数统计
if err := scrapeUserConnections(ctx, db, ch, logger); err != nil {
    logger.Warn("Failed to scrape user connections", "error", err)
}

// 收集历史连接统计
if err := scrapeUserConnectionHistory(ctx, db, ch, logger); err != nil {
    logger.Warn("Failed to scrape user connection history", "error", err)
}

// 收集失败登录统计
if err := scrapeUserFailedLogins(ctx, db, ch, logger); err != nil {
    logger.Warn("Failed to scrape user failed logins", "error", err)
}
```

#### 7.2.3 关键技术要点

1. **多表查询策略**：分离基础用户信息和动态连接信息的查询
2. **错误处理**：各个统计模块失败不影响其他指标收集
3. **数据清理**：处理 HOST 字段中的端口号信息
4. **性能考虑**：使用 GROUP BY 减少数据传输量
5. **表存在性检查**：在查询 performance_schema 表前检查表是否存在
6. **NULL 值处理**：
   - 使用 `sql.NullInt64` 处理可能的 NULL 值
   - 使用 `COALESCE(SUM_ERROR_RAISED, 0)` 在 SQL 层面处理 NULL
   - 检查 `failedAttempts.Valid` 确保数据有效性
7. **指标类型选择**：
   - 活跃连接使用 Gauge（可增可减的瞬时值）
   - 历史连接和失败登录使用 Counter（只增不减的累计值）
8. **指标命名规范**：
   - 使用 `namespace="mysql"` 和 `subsystem="user"` 
   - 生成格式：`mysql_user_<metric_name>`
   - 避免重复前缀（如 `mysql_mysql_`）
9. **错误类型映射**：使用 CASE 语句将 MySQL 错误码映射为可读的错误类型名称

#### 7.2.4 验证结果

##### 7.2.4.1 重新编译和启动

```bash
go build -v
./mysqld_exporter --config.my-cnf=remote_mysql.cnf --log.level=debug
```

##### 7.2.4.2 查看连接统计指标

```bash
# 查看活跃连接指标
curl -s http://localhost:9104/metrics | grep mysql_user_active_connections

# 查看历史连接统计
curl -s http://localhost:9104/metrics | grep mysql_user_total_connections

# 查看失败登录统计
curl -s http://localhost:9104/metrics | grep mysql_user_failed_login_attempts

# 创建一些测试连接后再次查看
mysql -h 10.211.55.30 -u mysqld_exporter -p &
curl -s http://localhost:9104/metrics | grep mysql_user_active_connections
```

##### 7.2.4.3 输出示例

```
# 活跃连接数
mysql_user_active_connections{hostmask="10.211.55.1",mysql_user="mysqld_exporter"} 2
mysql_user_active_connections{hostmask="localhost",mysql_user="root"} 1

# 历史总连接数
mysql_user_total_connections{hostmask="10.211.55.1",mysql_user="mysqld_exporter"} 156
mysql_user_total_connections{hostmask="localhost",mysql_user="root"} 89

# 失败登录尝试次数（按错误类型分类）
mysql_user_failed_login_attempts{error_type="access_denied",hostmask="all"} 5
mysql_user_failed_login_attempts{error_type="db_access_denied",hostmask="all"} 2
```

#### 7.2.5 扩展思路

基于这个连接统计模式，你可以进一步添加：

1. **连接状态分类**：
   - 按连接状态（Sleep, Query, Locked 等）分组统计
   - 长时间运行的查询数量

2. **连接时长统计**：
   - 平均连接时长
   - 最长连接时长

3. **数据库级别统计**：
   - 每个数据库的连接数
   - 每个用户访问的数据库数量

4. **历史统计**（需要额外存储）：
   - 连接峰值记录
   - 连接趋势分析

#### 7.2.6 性能优化建议

1. **查询频率控制**：连接统计查询相对频繁，建议适当增加采集间隔
2. **索引优化**：确保相关查询有适当的索引支持
3. **权限配置**：确保监控用户有必要的权限：
   ```sql
   -- 完整权限（支持所有功能）
   GRANT PROCESS, REPLICATION CLIENT, SELECT ON *.* TO 'mysqld_exporter'@'%';
   GRANT SELECT ON performance_schema.* TO 'mysqld_exporter'@'%';
   
   -- 检查当前用户权限
   SHOW GRANTS FOR 'mysqld_exporter'@'%';
   ```
4. **Performance Schema 配置**：确保相关的 performance_schema 表已启用：
   ```sql
   -- 检查 performance_schema 状态
   SHOW VARIABLES LIKE 'performance_schema';
   
   -- 检查 accounts 表是否启用
   SELECT * FROM performance_schema.setup_objects 
   WHERE object_type = 'TABLE' AND object_name = 'accounts';
   ```
5. **监控影响**：在高并发环境下监控查询本身对性能的影响
6. **错误容忍**：各个统计模块独立运行，单个模块失败不影响整体监控

#### 7.2.7 权限故障排除

如果遇到权限相关错误，可以按以下步骤排查：

##### 7.2.7.1 检查当前权限

```sql
-- 查看用户权限
SHOW GRANTS FOR 'mysqld_exporter'@'%';

-- 检查 performance_schema 是否启用
SHOW VARIABLES LIKE 'performance_schema';

-- 检查具体表是否存在
SELECT table_name 
FROM information_schema.tables 
WHERE table_schema = 'performance_schema' 
  AND table_name IN ('accounts', 'events_statements_summary_by_digest');
```

##### 7.2.7.2 常见错误和解决方案

**错误1：** `Access denied for user 'mysqld_exporter'@'%' to database 'performance_schema'`
```sql
-- 解决方案：添加 performance_schema 权限
GRANT SELECT ON performance_schema.* TO 'mysqld_exporter'@'%';
FLUSH PRIVILEGES;
```

**错误2：** `Table 'performance_schema.accounts' doesn't exist`
```sql
-- 检查 performance_schema 配置
SELECT * FROM performance_schema.setup_objects 
WHERE object_type = 'TABLE' AND object_name = 'accounts';

-- 如果表不存在，相关指标会被跳过，不影响其他功能
```

**错误3：** `Access denied; you need (at least one of) the PROCESS privilege(s)`
```sql
-- 解决方案：确保有 PROCESS 权限
GRANT PROCESS ON *.* TO 'mysqld_exporter'@'%';
FLUSH PRIVILEGES;
```

##### 7.2.7.3 权限升级脚本

如果你已经有旧版本的监控用户，可以使用以下脚本升级权限：

```sql
-- 升级现有用户权限以支持新功能
GRANT SELECT ON performance_schema.* TO 'mysqld_exporter'@'%';
FLUSH PRIVILEGES;

-- 验证权限
SHOW GRANTS FOR 'mysqld_exporter'@'%';
```

##### 7.2.7.4 MySQL 版本兼容性

**功能支持情况：**

| 功能 | MySQL 5.7 | MySQL 8.0+ | 说明 |
|------|-----------|-------------|------|
| 活跃连接统计 | ✅ | ✅ | 使用 `information_schema.PROCESSLIST` |
| 历史连接统计 | ✅ | ✅ | 使用 `performance_schema.accounts` |
| 失败登录统计 | ✅ | ✅ | 统计所有用户的失败登录总数 |

**注意事项：**
- 失败登录统计按错误类型分类：`mysql_mysql_failed_login_attempts{error_type="access_denied"}`
- 主要错误类型包括：
  - `access_denied` - 用户认证失败 (错误码 1045)
  - `db_access_denied` - 数据库访问被拒绝 (错误码 1044)
  - `table_access_denied` - 表访问被拒绝 (错误码 1142)
  - `column_access_denied` - 列访问被拒绝 (错误码 1143)

## 8. 学习路径总结

### 8.1 项目价值

这个项目是学习 Go 语言数据库编程和 Prometheus 监控的绝佳例子。建议从主入口开始，逐步深入到具体的收集器实现。

### 8.2 推荐学习顺序

1. 理解整体架构和 HTTP 服务
2. 掌握 Scraper 接口设计模式
3. 学习具体收集器的实现细节
4. 深入 MySQL 相关知识
5. 实践调试和性能优化

### 8.3 技能收获

通过这个项目，你将学会：

1. **Go 语言数据库编程**
   - `database/sql` 包的使用
   - 连接池管理
   - 错误处理

2. **Prometheus 指标收集和暴露**
   - 指标类型的选择和使用
   - 标签设计
   - HTTP 接口暴露

3. **MySQL 监控的最佳实践**
   - 关键指标识别
   - 性能瓶颈分析
   - 监控告警设置

4. **微服务架构中的监控设计**
   - 可观测性设计
   - 指标标准化
   - 服务发现集成

## 9. 新增指标列表

本项目新增的所有 MySQL 用户监控指标：

1. **mysql_user_password_expired** - 用户密码是否过期
2. **mysql_user_account_locked** - 用户账户是否被锁定
3. **mysql_user_active_connections** - 用户当前活跃连接数
4. **mysql_user_total_connections** - 用户历史总连接数
5. **mysql_user_failed_login_attempts** - 失败登录尝试次数（按错误类型分类）

详细说明请参考第 0 章的快速索引表格。