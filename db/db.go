package db

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Creating custom DB struct wrapping underlying pgxpool.Pool
// Acts as receiver for db methods , instead of exposing raw pool directly everywhere,
// you can attach custom db query methods(eg: func(db *DB)GetUser(id int) directly to DB struct
type DB struct {
	Pool *pgxpool.Pool
}

// Construction function(or factory) Accepts a context.Context (to control iniitalization timeouts) and
// a dsn string( Data source name, i.e. your connection string like postgres://user:pass@localhost:5432/dbmame).
// returns a pointer to custom db struct and err if smtg went wrong
func New(ctx context.Context, dsn string) (*DB, error) {
	if dsn == "" { //stop if connection string is empty
		return nil, fmt.Errorf("DATABASE_URL is empty")
	}

	/*
		IMPORTANT : pgxpool.ParseConfig(dsn) : parses conn string into structured *pgxpool.Config object
		It handles parsing usrname,pwd,host,portand default params
	*/
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, err
	}

	// Set maximum age of any single connection
	// Dbs and firewalls often silently drop old,stable connections,forcing conn to recreate themselves every 30mmin
	//prevents "broken pipe" errors and cleans up potential mem leaks on db side
	cfg.MaxConnLifetime = 30 * time.Minute
	cfg.MaxConnIdleTime = 5 * time.Minute //destroy conn if idle for 5 min

	//Actual initialisation with pool mananger with settings defined in cfg
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}

	//pool.Ping(ctx) sends a lightweight packet to the pgsql server to verify credentials are correct
	// if server is awake & a conn can be made
	//pool.Close() if ping fails(wrong pwd? ..) ensures any background routines or parital connections intialized during NewWithConfig are safely cleaned up
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}

	return &DB{Pool: pool}, nil
}

// A safety first claean up method for DB struct
func (db *DB) Close() {
	if db != nil && db.Pool != nil { // prevents panic (nil pionter dereference)
		db.Pool.Close() // gracefully closes all active connections in the pool (may call defer db.Close() in main.go)
	}
}
