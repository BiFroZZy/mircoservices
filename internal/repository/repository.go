package repository

import (
	"context"
	"microservices/internal/configs"

	"github.com/jackc/pgx/v5"
)

type Repo struct {
	conn *pgx.Conn
	ctx context.Context

}
func NewConn() (*Repo, error){
	cfg, err := configs.Load()
	if err != nil {
		return nil, err
	}
	ctx := context.Background()

	conn, err := pgx.Connect(ctx, cfg.DB_URL)
	if err != nil{
		return nil, err
	}
	return &Repo{
		conn: conn,
		ctx: ctx,
	}, nil
}

func (r *Repo) Close() error{
	if err := r.conn.Close(r.ctx); err != nil{
		return err
	}
	return nil
}

func (r *Repo) AddUser() {

}