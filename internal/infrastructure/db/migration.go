package db

import (
	"fmt"

	"github.com/jmoiron/sqlx"
	"wx-book-gift/pkg/config"
)

// Migrate 执行数据库迁移
func Migrate(db *sqlx.DB, cfg *config.Config) error {
	isSQLite := cfg.Database.Type == "sqlite"
	
	// 创建用户表
	if err := createUserTable(db, isSQLite); err != nil {
		return fmt.Errorf("failed to create user table: %w", err)
	}

	// 创建活动表
	if err := createActivityTable(db, isSQLite); err != nil {
		return fmt.Errorf("failed to create activity table: %w", err)
	}

	// 创建礼品表
	if err := createGiftTable(db, isSQLite); err != nil {
		return fmt.Errorf("failed to create gift table: %w", err)
	}

	// 创建抽奖结果表
	if err := createDrawResultTable(db, isSQLite); err != nil {
		return fmt.Errorf("failed to create draw_result table: %w", err)
	}

	return nil
}

// createUserTable 创建用户表
func createUserTable(db *sqlx.DB, isSQLite bool) error {
	var sql string
	if isSQLite {
		sql = `
		CREATE TABLE IF NOT EXISTS t_user (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			openid TEXT DEFAULT '',
			nickname TEXT NOT NULL DEFAULT '',
			avatar TEXT DEFAULT '',
			mobile TEXT DEFAULT '',
			receiver_name TEXT DEFAULT '',
			receiver_mobile TEXT DEFAULT '',
			receiver_province TEXT DEFAULT '',
			receiver_city TEXT DEFAULT '',
			receiver_area TEXT DEFAULT '',
			receiver_detail TEXT DEFAULT '',
			create_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			update_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
		CREATE INDEX IF NOT EXISTS idx_user_openid ON t_user(openid) WHERE openid != '';
		CREATE UNIQUE INDEX IF NOT EXISTS idx_user_mobile ON t_user(mobile) WHERE mobile != '';
		`
	} else {
		sql = `
		CREATE TABLE IF NOT EXISTS t_user (
			id INT PRIMARY KEY AUTO_INCREMENT,
			openid VARCHAR(64) DEFAULT '',
			nickname VARCHAR(64) NOT NULL DEFAULT '',
			avatar VARCHAR(255) DEFAULT '',
			mobile VARCHAR(20) DEFAULT '',
			receiver_name VARCHAR(32) DEFAULT '',
			receiver_mobile VARCHAR(20) DEFAULT '',
			receiver_province VARCHAR(32) DEFAULT '',
			receiver_city VARCHAR(32) DEFAULT '',
			receiver_area VARCHAR(32) DEFAULT '',
			receiver_detail VARCHAR(255) DEFAULT '',
			create_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			update_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
		CREATE INDEX IF NOT EXISTS idx_user_openid ON t_user(openid);
		CREATE UNIQUE INDEX IF NOT EXISTS idx_user_mobile ON t_user(mobile);
		`
	}

	_, err := db.Exec(sql)
	return err
}

// createActivityTable 创建活动表
func createActivityTable(db *sqlx.DB, isSQLite bool) error {
	var sql string
	if isSQLite {
		sql = `
		CREATE TABLE IF NOT EXISTS t_activity (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			status INTEGER NOT NULL DEFAULT 0,
			sign_start_time DATETIME NOT NULL,
			sign_end_time DATETIME NOT NULL,
			draw_time DATETIME NOT NULL,
			create_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			update_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
		CREATE INDEX IF NOT EXISTS idx_activity_status ON t_activity(status);
		CREATE INDEX IF NOT EXISTS idx_activity_draw_time ON t_activity(draw_time);
		`
	} else {
		sql = `
		CREATE TABLE IF NOT EXISTS t_activity (
			id INT PRIMARY KEY AUTO_INCREMENT,
			name VARCHAR(64) NOT NULL,
			status TINYINT NOT NULL DEFAULT 0,
			sign_start_time DATETIME NOT NULL,
			sign_end_time DATETIME NOT NULL,
			draw_time DATETIME NOT NULL,
			create_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			update_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
		CREATE INDEX IF NOT EXISTS idx_activity_status ON t_activity(status);
		CREATE INDEX IF NOT EXISTS idx_activity_draw_time ON t_activity(draw_time);
		`
	}

	_, err := db.Exec(sql)
	return err
}

// createGiftTable 创建礼品表
func createGiftTable(db *sqlx.DB, isSQLite bool) error {
	var sql string
	if isSQLite {
		sql = `
		CREATE TABLE IF NOT EXISTS t_gift (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			activity_id INTEGER NOT NULL,
			user_id INTEGER NOT NULL,
			book_name TEXT NOT NULL,
			book_desc TEXT DEFAULT '',
			user_message TEXT DEFAULT '',
			create_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			update_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(activity_id, user_id)
		);
		CREATE INDEX IF NOT EXISTS idx_gift_activity_user ON t_gift(activity_id, user_id);
		`
	} else {
		sql = `
		CREATE TABLE IF NOT EXISTS t_gift (
			id INT PRIMARY KEY AUTO_INCREMENT,
			activity_id INT NOT NULL,
			user_id INT NOT NULL,
			book_name VARCHAR(128) NOT NULL,
			book_desc VARCHAR(512) DEFAULT '',
			user_message VARCHAR(255) DEFAULT '',
			create_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			update_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
			UNIQUE KEY uk_activity_user (activity_id, user_id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
		CREATE INDEX IF NOT EXISTS idx_gift_activity_user ON t_gift(activity_id, user_id);
		`
	}

	_, err := db.Exec(sql)
	return err
}

// createDrawResultTable 创建抽奖结果表
func createDrawResultTable(db *sqlx.DB, isSQLite bool) error {
	var sql string
	if isSQLite {
		sql = `
		CREATE TABLE IF NOT EXISTS t_draw_result (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			activity_id INTEGER NOT NULL,
			user_id INTEGER NOT NULL,
			paired_user_id INTEGER NOT NULL,
			create_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(activity_id, user_id)
		);
		CREATE INDEX IF NOT EXISTS idx_draw_result_activity_user ON t_draw_result(activity_id, user_id);
		CREATE INDEX IF NOT EXISTS idx_draw_result_activity_paired ON t_draw_result(activity_id, paired_user_id);
		`
	} else {
		sql = `
		CREATE TABLE IF NOT EXISTS t_draw_result (
			id INT PRIMARY KEY AUTO_INCREMENT,
			activity_id INT NOT NULL,
			user_id INT NOT NULL,
			paired_user_id INT NOT NULL,
			create_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			UNIQUE KEY uk_activity_user (activity_id, user_id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
		CREATE INDEX IF NOT EXISTS idx_draw_result_activity_user ON t_draw_result(activity_id, user_id);
		CREATE INDEX IF NOT EXISTS idx_draw_result_activity_paired ON t_draw_result(activity_id, paired_user_id);
		`
	}

	_, err := db.Exec(sql)
	return err
}
