package sqlite

const (
	CreateTable = `CREATE TABLE IF NOT EXISTS links (
	id TEXT PRIMARY KEY,
	short_url TEXT NOT NULL UNIQUE,
	long_url TEXT NOT NULL,
	created_at TEXT NOT NULL,
	blocked INTEGER NOT NULL DEFAULT 0,
	block_reason TEXT,
	created_by TEXT
);`

	CreateIndexShortURL = `CREATE UNIQUE INDEX IF NOT EXISTS idx_links_short_url ON links(short_url);`

	GetByShortURL = `SELECT long_url FROM links WHERE short_url = ? AND blocked = 0`

	ExistsByShortURL = `SELECT 1 FROM links WHERE short_url = ? LIMIT 1`

	UpsertLink = `INSERT INTO links (id, short_url, long_url, created_at, blocked, block_reason, created_by)
VALUES (?, ?, ?, ?, 0, '', ?)
ON CONFLICT(short_url) DO UPDATE SET
	long_url = excluded.long_url,
	created_at = excluded.created_at,
	created_by = excluded.created_by`
)
