package repository

import (
	"context"
	"microservices/internal/configs"
	"microservices/internal/logger"
	"microservices/internal/models"
	"time"

	"github.com/google/uuid"
	_ "github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog"
)

type Repo struct {
	pool *pgxpool.Pool
	log zerolog.Logger
}

func NewConn(ctx context.Context) (*Repo, error){
	cfg, err := configs.Load()
	if err != nil {
		return nil, err
	}
	logger := logger.Logger()

	pool, err := pgxpool.New(ctx, cfg.DB_URL)
	if err != nil{
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil{
		logger.Err(err).Msg("Couldn't ping database")
		pool.Close()
		return nil, err
	}
	return &Repo{
		pool: pool,
		log: logger,
	}, nil
}

func (r *Repo) AddUser(ctx context.Context, user models.User) (error) {
	_, err := r.pool.Exec(ctx, "insert into users(id, name, reg_date) values($1, $2, $3);", uuid.New(), user.Name, time.Now())
	if err != nil{
		r.log.Err(err).Msg("Couldn't add user to database")
		return err
	}
	return nil
}

func (r *Repo) DeleteUserByID(ctx context.Context, id uuid.UUID) error{
	_, err := r.pool.Exec(ctx, "delete from users where id=$1", id)
	if err != nil{
		r.log.Err(err).Msg("Couldn't delete user from database")
		return err
	}
	return nil
}

func (r *Repo) UpdateUser() {
 // сделаю функцию позже
}

func (r *Repo) GetUserByID(ctx context.Context, id uuid.UUID) ([]models.User, error){
	rows, err := r.pool.Query(ctx, "select * from users where id=$1", id)
	if err != nil{
		return nil, err
	}
	var users []models.User
	for rows.Next(){
		var user models.User
		if err := rows.Scan(&user.ID, &user.Name, &user.RegDate); err != nil{
			return nil, err
		}
		users = append(users, user)
	}
	if err := rows.Err(); err !=nil{
		return nil, err
	}

	return users, nil
}