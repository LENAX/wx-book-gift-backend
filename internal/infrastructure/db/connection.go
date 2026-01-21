package db

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/jmoiron/sqlx"
	_ "github.com/go-sql-driver/mysql"
	_ "github.com/mattn/go-sqlite3"
	
	"wx-book-gift/pkg/config"
)

// NewConnection 创建数据库连接
func NewConnection(cfg *config.Config) (*sqlx.DB, error) {
	var dsn string
	var driver string

	switch cfg.Database.Type {
	case "sqlite":
		driver = "sqlite3"
		// 确保目录存在
		path := cfg.Database.SQLite.Path
		dir := filepath.Dir(path)
		if err := ensureDir(dir); err != nil {
			return nil, fmt.Errorf("failed to create database directory: %w", err)
		}
		dsn = path
	case "mysql":
		driver = "mysql"
		mysqlCfg := cfg.Database.MySQL
		dsn = fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=True&loc=Local",
			mysqlCfg.User,
			mysqlCfg.Password,
			mysqlCfg.Host,
			mysqlCfg.Port,
			mysqlCfg.Database,
			mysqlCfg.Charset,
		)
	default:
		return nil, fmt.Errorf("unsupported database type: %s", cfg.Database.Type)
	}

	db, err := sqlx.Connect(driver, dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// 设置连接池参数
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)

	return db, nil
}

// ensureDir 确保目录存在
func ensureDir(dir string) error {
	if dir == "" || dir == "." {
		return nil
	}
	return os.MkdirAll(dir, 0755)
}
