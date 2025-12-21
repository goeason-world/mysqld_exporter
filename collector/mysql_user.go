// Copyright 2018 The Prometheus Authors
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Scrape `mysql.user`.

package collector

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"strings"

	"github.com/alecthomas/kingpin/v2"
	"github.com/prometheus/client_golang/prometheus"
)

// mysqlSubsystem used for metric names.
const mysqlSubsystem = "mysql"

const mysqlUserQuery = `
		  SELECT
		    user,
		    host,
		    Select_priv,
		    Insert_priv,
		    Update_priv,
		    Delete_priv,
		    Create_priv,
		    Drop_priv,
		    Reload_priv,
		    Shutdown_priv,
		    Process_priv,
		    File_priv,
		    Grant_priv,
		    References_priv,
		    Index_priv,
		    Alter_priv,
		    Show_db_priv,
		    Super_priv,
		    Create_tmp_table_priv,
		    Lock_tables_priv,
		    Execute_priv,
		    Repl_slave_priv,
		    Repl_client_priv,
		    Create_view_priv,
		    Show_view_priv,
		    Create_routine_priv,
		    Alter_routine_priv,
		    Create_user_priv,
		    Event_priv,
		    Trigger_priv,
		    Create_tablespace_priv,
		    max_questions,
		    max_updates,
		    max_connections,
		    max_user_connections,
		    password_expired,
		    account_locked
		  FROM mysql.user
		`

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

// 查询 MySQL 错误统计 - 访问拒绝相关错误
const mysqlErrorStatsQuery = `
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

// Tunable flags.
var (
	userPrivilegesFlag = kingpin.Flag(
		"collect.mysql.user.privileges",
		"Enable collecting user privileges from mysql.user",
	).Default("false").Bool()
)

var (
	labelNames = []string{"mysql_user", "hostmask"}
)

// Metric descriptors.
var (
	userMaxQuestionsDesc = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, mysqlSubsystem, "max_questions"),
		"The number of max_questions by user.",
		labelNames, nil)
	userMaxUpdatesDesc = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, mysqlSubsystem, "max_updates"),
		"The number of max_updates by user.",
		labelNames, nil)
	userMaxConnectionsDesc = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, mysqlSubsystem, "max_connections"),
		"The number of max_connections by user.",
		labelNames, nil)
	userMaxUserConnectionsDesc = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, mysqlSubsystem, "max_user_connections"),
		"The number of max_user_connections by user.",
		labelNames, nil)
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
	mysqlErrorStatsDesc = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, "error", "access_denied_total"),
		"Total number of access denied errors by error type (authentication failures, permission denials, etc.).",
		[]string{"error_type"}, nil)
)

// ScrapeUser collects from `information_schema.processlist`.
type ScrapeUser struct{}

// Name of the Scraper. Should be unique.
func (ScrapeUser) Name() string {
	return mysqlSubsystem + ".user"
}

// Help describes the role of the Scraper.
func (ScrapeUser) Help() string {
	return "Collect data from mysql.user"
}

// Version of MySQL from which scraper is available.
func (ScrapeUser) Version() float64 {
	return 5.1
}

// Scrape collects data from database connection and sends it over channel as prometheus metric.
func (ScrapeUser) Scrape(ctx context.Context, instance *instance, ch chan<- prometheus.Metric, logger *slog.Logger) error {
	db := instance.getDB()
	var (
		userRows *sql.Rows
		err      error
	)

	// 首先收集用户基本信息
	userQuery := fmt.Sprint(mysqlUserQuery)
	userRows, err = db.QueryContext(ctx, userQuery)
	if err != nil {
		return err
	}
	defer userRows.Close()

	var (
		user                   string
		host                   string
		Select_priv            string
		Insert_priv            string
		Update_priv            string
		Delete_priv            string
		Create_priv            string
		Drop_priv              string
		Reload_priv            string
		Shutdown_priv          string
		Process_priv           string
		File_priv              string
		Grant_priv             string
		References_priv        string
		Index_priv             string
		Alter_priv             string
		Show_db_priv           string
		Super_priv             string
		Create_tmp_table_priv  string
		Lock_tables_priv       string
		Execute_priv           string
		Repl_slave_priv        string
		Repl_client_priv       string
		Create_view_priv       string
		Show_view_priv         string
		Create_routine_priv    string
		Alter_routine_priv     string
		Create_user_priv       string
		Event_priv             string
		Trigger_priv           string
		Create_tablespace_priv string
		max_questions          uint32
		max_updates            uint32
		max_connections        uint32
		max_user_connections   uint32
		password_expired       string
		account_locked         string
	)

	for userRows.Next() {
		err = userRows.Scan(
			&user,
			&host,
			&Select_priv,
			&Insert_priv,
			&Update_priv,
			&Delete_priv,
			&Create_priv,
			&Drop_priv,
			&Reload_priv,
			&Shutdown_priv,
			&Process_priv,
			&File_priv,
			&Grant_priv,
			&References_priv,
			&Index_priv,
			&Alter_priv,
			&Show_db_priv,
			&Super_priv,
			&Create_tmp_table_priv,
			&Lock_tables_priv,
			&Execute_priv,
			&Repl_slave_priv,
			&Repl_client_priv,
			&Create_view_priv,
			&Show_view_priv,
			&Create_routine_priv,
			&Alter_routine_priv,
			&Create_user_priv,
			&Event_priv,
			&Trigger_priv,
			&Create_tablespace_priv,
			&max_questions,
			&max_updates,
			&max_connections,
			&max_user_connections,
			&password_expired,
			&account_locked,
		)

		if err != nil {
			return err
		}

		if *userPrivilegesFlag {
			userCols, err := userRows.Columns()
			if err != nil {
				return err
			}

			scanArgs := make([]interface{}, len(userCols))
			for i := range scanArgs {
				scanArgs[i] = &sql.RawBytes{}
			}

			if err := userRows.Scan(scanArgs...); err != nil {
				return err
			}

			for i, col := range userCols {
				if value, ok := parsePrivilege(*scanArgs[i].(*sql.RawBytes)); ok { // Silently skip unparsable values.
					ch <- prometheus.MustNewConstMetric(
						prometheus.NewDesc(
							prometheus.BuildFQName(namespace, mysqlSubsystem, strings.ToLower(col)),
							col+" by user.",
							labelNames,
							nil,
						),
						prometheus.GaugeValue,
						value,
						user, host,
					)
				}
			}
		}

		ch <- prometheus.MustNewConstMetric(userMaxQuestionsDesc, prometheus.GaugeValue, float64(max_questions), user, host)
		ch <- prometheus.MustNewConstMetric(userMaxUpdatesDesc, prometheus.GaugeValue, float64(max_updates), user, host)
		ch <- prometheus.MustNewConstMetric(userMaxConnectionsDesc, prometheus.GaugeValue, float64(max_connections), user, host)
		ch <- prometheus.MustNewConstMetric(userMaxUserConnectionsDesc, prometheus.GaugeValue, float64(max_user_connections), user, host)

		// 添加自定义指标
		logger.Debug("Processing user", "user", user, "host", host, "password_expired", password_expired, "account_locked", account_locked)
		if passwordExpiredValue, ok := parsePrivilege([]byte(password_expired)); ok {
			logger.Debug("Adding password_expired metric", "user", user, "value", passwordExpiredValue)
			ch <- prometheus.MustNewConstMetric(userPasswordExpiredDesc, prometheus.GaugeValue, passwordExpiredValue, user, host)
		} else {
			logger.Debug("Failed to parse password_expired", "user", user, "raw_value", password_expired)
		}
		if accountLockedValue, ok := parsePrivilege([]byte(account_locked)); ok {
			logger.Debug("Adding account_locked metric", "user", user, "value", accountLockedValue)
			ch <- prometheus.MustNewConstMetric(userAccountLockedDesc, prometheus.GaugeValue, accountLockedValue, user, host)
		} else {
			logger.Debug("Failed to parse account_locked", "user", user, "raw_value", account_locked)
		}
	}

	// 收集活跃连接数统计
	if err := scrapeUserConnections(ctx, db, ch, logger); err != nil {
		logger.Warn("Failed to scrape user connections", "error", err)
		// 不返回错误，继续执行其他指标收集
	}

	// 收集历史连接统计
	if err := scrapeUserConnectionHistory(ctx, db, ch, logger); err != nil {
		logger.Warn("Failed to scrape user connection history", "error", err)
		// 不返回错误，继续执行其他指标收集
	}

	// 收集 MySQL 错误统计
	if err := scrapeMySQLErrorStats(ctx, db, ch, logger); err != nil {
		logger.Warn("Failed to scrape MySQL error stats", "error", err)
		// 不返回错误，继续执行其他指标收集
	}

	return nil
}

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

// scrapeUserConnectionHistory 收集用户历史连接统计信息
func scrapeUserConnectionHistory(ctx context.Context, db *sql.DB, ch chan<- prometheus.Metric, logger *slog.Logger) error {
	// 首先检查 performance_schema.accounts 表是否存在
	var tableExists int
	checkTableQuery := `
		SELECT COUNT(*) 
		FROM information_schema.tables 
		WHERE table_schema = 'performance_schema' 
		  AND table_name = 'accounts'
	`

	if err := db.QueryRowContext(ctx, checkTableQuery).Scan(&tableExists); err != nil {
		return fmt.Errorf("failed to check accounts table existence: %w", err)
	}

	if tableExists == 0 {
		logger.Debug("performance_schema.accounts table not available, skipping connection history")
		return nil
	}

	historyRows, err := db.QueryContext(ctx, mysqlUserConnectionHistoryQuery)
	if err != nil {
		return fmt.Errorf("failed to query user connection history: %w", err)
	}
	defer historyRows.Close()

	var (
		user               string
		host               string
		currentConnections sql.NullInt64
		totalConnections   sql.NullInt64
	)

	for historyRows.Next() {
		err = historyRows.Scan(&user, &host, &currentConnections, &totalConnections)
		if err != nil {
			logger.Warn("Failed to scan connection history row", "error", err)
			continue
		}

		// 跳过空用户
		if user == "" {
			continue
		}

		// 清理 host 格式
		cleanHost := strings.Split(host, ":")[0]
		if cleanHost == "" {
			cleanHost = "localhost"
		}

		// 发送总连接数指标
		if totalConnections.Valid {
			logger.Debug("Adding total_connections metric", "user", user, "host", cleanHost, "total", totalConnections.Int64)
			ch <- prometheus.MustNewConstMetric(
				userTotalConnectionsDesc,
				prometheus.CounterValue,
				float64(totalConnections.Int64),
				user, cleanHost,
			)
		}
	}

	return historyRows.Err()
}

// scrapeMySQLErrorStats 收集 MySQL 错误统计信息
func scrapeMySQLErrorStats(ctx context.Context, db *sql.DB, ch chan<- prometheus.Metric, logger *slog.Logger) error {

	// 检查 performance_schema.events_errors_summary_global_by_error 表是否存在
	var tableExists int
	checkTableQuery := `
		SELECT COUNT(*) 
		FROM information_schema.tables 
		WHERE table_schema = 'performance_schema' 
		  AND table_name = 'events_errors_summary_global_by_error'
	`

	if err := db.QueryRowContext(ctx, checkTableQuery).Scan(&tableExists); err != nil {
		return fmt.Errorf("failed to check events_errors_summary_global_by_error table existence: %w", err)
	}

	if tableExists == 0 {
		logger.Debug("performance_schema.events_errors_summary_global_by_error table not available, skipping access denied errors")
		return nil
	}

	logger.Debug("Querying access denied errors using events_errors_summary_global_by_error")

	// 检查是否有包含 "Access denied" 的记录
	var accessDeniedRows int
	checkAccessDeniedQuery := "SELECT COUNT(*) FROM performance_schema.events_statements_summary_by_digest WHERE DIGEST_TEXT LIKE '%Access denied%'"
	if err := db.QueryRowContext(ctx, checkAccessDeniedQuery).Scan(&accessDeniedRows); err != nil {
		logger.Warn("Failed to check access denied records", "error", err)
	} else {
		logger.Debug("Access denied records found", "count", accessDeniedRows)
	}

	failedRows, err := db.QueryContext(ctx, mysqlUserAccessDeniedQuery)
	if err != nil {
		return fmt.Errorf("failed to query user access denied errors: %w", err)
	}
	defer failedRows.Close()

	var (
		errorType      string
		hostmask       string
		failedAttempts sql.NullInt64
		foundRows      int
	)

	for failedRows.Next() {
		foundRows++
		err = failedRows.Scan(&errorType, &hostmask, &failedAttempts)
		if err != nil {
			logger.Warn("Failed to scan failed login row", "error", err)
			continue
		}

		// 跳过空错误类型或无效数据
		if errorType == "" || !failedAttempts.Valid {
			continue
		}

		logger.Debug("Adding access_denied_errors metric", "error_type", errorType, "hostmask", hostmask, "errors", failedAttempts.Int64)
		ch <- prometheus.MustNewConstMetric(
			userAccessDeniedDesc,
			prometheus.CounterValue,
			float64(failedAttempts.Int64),
			errorType, hostmask,
		)
	}

	logger.Debug("Access denied errors query completed", "rows_found", foundRows)
	return failedRows.Err()
}
