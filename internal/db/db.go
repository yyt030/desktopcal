package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

type DB struct {
	conn *sql.DB
	path string
}

// Path 返回数据库文件的绝对路径。
func (d *DB) Path() string {
	return d.path
}

// New 打开（必要时创建）应用数据库并完成建表迁移。
func New() (*DB, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = os.TempDir()
	}
	dbDir := filepath.Join(dir, "desktopcal")
	if err := os.MkdirAll(dbDir, 0755); err != nil {
		return nil, fmt.Errorf("创建数据目录失败: %w", err)
	}

	// busy_timeout：并发写入时等待而非立刻返回 SQLITE_BUSY；
	// journal_mode=WAL：读写可并发，避免界面查询被写事务阻塞。
	//
	// 驱动为纯 Go 的 modernc.org/sqlite（不走 CGO，便于交叉编译到 Windows），
	// 其 PRAGMA 通过 _pragma=名(值) 传递。文件名刻意不加 file: 前缀：
	// 该驱动只在带 file: 时才交给 SQLite 按 URI 解析，否则剥掉参数后当普通
	// 路径打开——这样 Windows 的盘符路径（C:\...）才不会被 URI 规则误判。
	dbPath := filepath.Join(dbDir, "calendar.db")
	dsn := dbPath + "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)"
	conn, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("打开数据库失败: %w", err)
	}
	// 桌面端单用户场景：串行化连接，彻底规避 SQLite 写锁竞争。
	conn.SetMaxOpenConns(1)
	conn.SetMaxIdleConns(1)

	db := &DB{conn: conn, path: dbPath}
	if err := db.migrate(); err != nil {
		conn.Close()
		return nil, err
	}
	return db, nil
}

func (d *DB) Close() error {
	return d.conn.Close()
}

func (d *DB) migrate() error {
	_, err := d.conn.Exec(`
		CREATE TABLE IF NOT EXISTS events (
			id TEXT PRIMARY KEY,
			title TEXT NOT NULL,
			description TEXT DEFAULT '',
			date TEXT NOT NULL,
			start_time TEXT DEFAULT '',
			end_time TEXT DEFAULT '',
			color TEXT DEFAULT '#4A90D9',
			completed INTEGER DEFAULT 0,
			important INTEGER DEFAULT 0,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		);
		CREATE INDEX IF NOT EXISTS idx_events_date ON events(date);

		CREATE TABLE IF NOT EXISTS day_backgrounds (
			date TEXT PRIMARY KEY,
			color TEXT NOT NULL
		);

		CREATE TABLE IF NOT EXISTS settings (
			key TEXT PRIMARY KEY,
			value TEXT NOT NULL
		);
	`)
	if err != nil {
		return fmt.Errorf("数据库迁移失败: %w", err)
	}

	// 兼容旧库：completed 列在早期版本中缺失，确认后才补建，
	// 避免每次启动都执行一次必然失败的 ALTER TABLE。
	exists, err := d.columnExists("events", "completed")
	if err != nil {
		return fmt.Errorf("检查表结构失败: %w", err)
	}
	if !exists {
		if _, err := d.conn.Exec(`ALTER TABLE events ADD COLUMN completed INTEGER DEFAULT 0`); err != nil {
			return fmt.Errorf("补充 completed 列失败: %w", err)
		}
	}

	// 兼容旧库：important 列在重要日子功能中新增。
	exists, err = d.columnExists("events", "important")
	if err != nil {
		return fmt.Errorf("检查表结构失败: %w", err)
	}
	if !exists {
		if _, err := d.conn.Exec(`ALTER TABLE events ADD COLUMN important INTEGER DEFAULT 0`); err != nil {
			return fmt.Errorf("补充 important 列失败: %w", err)
		}
	}
	return nil
}

// columnExists 通过 PRAGMA table_info 判断表中是否已存在指定列。
func (d *DB) columnExists(table, column string) (bool, error) {
	rows, err := d.conn.Query(fmt.Sprintf("PRAGMA table_info(%s)", table))
	if err != nil {
		return false, err
	}
	defer rows.Close()

	for rows.Next() {
		var (
			cid          int
			name         string
			columnType   string
			notNull      int
			defaultValue sql.NullString
			primaryKey   int
		)
		if err := rows.Scan(&cid, &name, &columnType, &notNull, &defaultValue, &primaryKey); err != nil {
			return false, err
		}
		if name == column {
			return true, nil
		}
	}
	return false, rows.Err()
}
