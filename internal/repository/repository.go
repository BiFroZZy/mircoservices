package repository

import (
	"context"
	"fmt"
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

func NewConn(ctx context.Context, cfg *configs.Config) (*Repo, error){
	logger := logger.Logger()

	databaseURL := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable", cfg.PSQL_USER, cfg.PSQL_PASSWORD, cfg.PSQL_HOST, cfg.PSQL_PORT, cfg.PSQL_DB)
	
	pool, err := pgxpool.New(ctx, databaseURL)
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
		r.log.Err(err).Msg("Couldn't select orders from db")
		return nil, err
	}
	var users []models.User
	for rows.Next(){
		var user models.User
		if err := rows.Scan(&user.ID, &user.Name, &user.RegDate); err != nil{
			r.log.Err(err).Msg("Couldn't scan rows while getting user by id")
			return nil, err
		}
		users = append(users, user)
	}
	if err := rows.Err(); err !=nil{
		r.log.Err(err)
		return nil, err
	}

	return users, nil
}

func (r *Repo) AddOrder(ctx context.Context, order models.Order) (error) {
	_, err := r.Pool.Exec(ctx, "insert into orders(id, client, create_date, description) values($1, $2, $3, $4);", uuid.New(), order.Name, time.Now(), order.Description)
	if err != nil{
		r.log.Err(err).Msg("Couldn't add order to database")
		return err
	}
	return nil
}

func (r *Repo) DeleteOrderByID(ctx context.Context, id uuid.UUID) error{
	_, err := r.Pool.Exec(ctx, "delete from orders where id=$1", id)
	if err != nil{
		r.log.Err(err).Msg("Couldn't delete order from database")
		return err
	}
	return nil
}
func (r *Repo) GetOrderByID(ctx context.Context, id uuid.UUID) ([]models.Order, error){
	rows, err := r.Pool.Query(ctx, "select * from orders where id=$1", id)
	if err != nil{
		r.log.Err(err).Msg("Couldn't select orders from db")
		return nil, err
	}
	var orders []models.Order
	for rows.Next(){
		var order models.Order
		if err := rows.Scan(&order.ID, &order.Description, &order.Date); err != nil{
			r.log.Err(err).Msg("Couldn't scan rows while getting order by id")
			return nil, err
		}
		orders = append(orders, order)
	}
	if err := rows.Err(); err !=nil{
		return nil, err
	}

	return orders, nil
}