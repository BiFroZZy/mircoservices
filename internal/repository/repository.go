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
	Pool *pgxpool.Pool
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
	return &Repo{
		Pool: pool,
		log: logger,
	}, nil
}

func (r *Repo) Close(){
	r.Pool.Close()
}

func (r *Repo) AddUser(ctx context.Context, user models.User) (error) {
	_, err := r.Pool.Exec(ctx, "insert into users(id, name, reg_date) values($1, $2, $3);", uuid.New(), user.Name, time.Now())
	if err != nil{
		r.log.Err(err).Msg("Couldn't add user to database")
		return err
	}
	return nil
}

func (r *Repo) DeleteUserByID(ctx context.Context, id uuid.UUID) error{
	_, err := r.Pool.Exec(ctx, "delete from users where id=$1", id)
	if err != nil{
		r.log.Err(err).Msg("Couldn't delete user from database")
		return err
	}
	return nil
}

func (r *Repo) GetUserByID(ctx context.Context, id uuid.UUID) ([]models.User, error){
	rows, err := r.Pool.Query(ctx, "select * from users where id=$1", id)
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

func (r *Repo) GetOrderByID(ctx context.Context, id uuid.UUID) ([]models.Order, error){
	rows, err := r.Pool.Query(ctx, "select * from orders where id=$1", id)
	if err != nil{
		return nil, err
	}
	var orders []models.Order
	for rows.Next(){
		var order models.Order
		if err := rows.Scan(&order.ID, &order.Description, &order.Date); err != nil{
			return nil, err
		}
		orders = append(orders, order)
	}
	if err := rows.Err(); err !=nil{
		return nil, err
	}

	return orders, nil
}