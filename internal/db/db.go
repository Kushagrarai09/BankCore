package db

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migrations/*.sql
var migrationFS embed.FS

func Connect(ctx context.Context, url string) (*pgxpool.Pool,error) {
	cfg,err:=pgxpool.ParseConfig(url); if err!=nil{return nil,err}
	cfg.MaxConns=20
	pool,err:=pgxpool.NewWithConfig(ctx,cfg); if err!=nil{return nil,err}
	if err=pool.Ping(ctx); err!=nil {pool.Close();return nil,err}
	return pool,nil
}
func Migrate(ctx context.Context,pool *pgxpool.Pool) error {
	b,err:=migrationFS.ReadFile("migrations/001_init.sql"); if err!=nil{return err}
	_,err=pool.Exec(ctx,string(b)); if err!=nil{return fmt.Errorf("apply schema: %w",err)}
	return nil
}
