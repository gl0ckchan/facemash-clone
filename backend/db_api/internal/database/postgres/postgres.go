package postgres

import (
	"context"
	"fmt"
	"log"
	"time"

	"postgres-crud/internal/config"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Storage struct {
	db *pgxpool.Pool
}

func New(cfg config.Postgres) (*Storage, error) {
	const op = "database.postgres.New"

	dsn := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host,
		cfg.Port,
		cfg.User,
		cfg.Password,
		cfg.DBName,
		cfg.SSLMode,
	)

	poolConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("%s: parse config: %w", op, err)
	}

	poolConfig.MaxConns = 20
	poolConfig.MinConns = 5
	poolConfig.MaxConnLifetime = time.Hour
	poolConfig.MaxConnIdleTime = time.Minute * 30
	poolConfig.HealthCheckPeriod = time.Minute

	db, err := pgxpool.NewWithConfig(context.Background(), poolConfig)
	if err != nil {
		return nil, fmt.Errorf("%s: create pool: %w", op, err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = db.Ping(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: ping: %w", op, err)
	}

	_, err = db.Exec(context.Background(), `
		CREATE TABLE IF NOT EXISTS photos (
			id SERIAL PRIMARY KEY,
			photo TEXT NOT NULL,
			rating FLOAT DEFAULT 1400.0
		);
	`)
	if err != nil {
		return nil, fmt.Errorf("%s: create table: %w", op, err)
	}

	log.Printf("%s: connection pool created (max: %d, min: %d)", op, poolConfig.MaxConns, poolConfig.MinConns)
	return &Storage{db: db}, nil
}

func (s *Storage) Close() {
	if s.db != nil {
		s.db.Close()
		log.Println("database.postgres: connection pool closed")
	}
}

func (s *Storage) Count() (int, error) {
	const op = "database.postgres.Count"

	var count int
	err := s.db.QueryRow(context.Background(),
		"SELECT COUNT(*) FROM photos;").Scan(&count)
	if err != nil {
		log.Println(op, "count error:", err)
		return 0, err
	}

	log.Println(op, "get count", count)
	return count, nil
}

func (s *Storage) GetRandomPhoto() (string, error) {
	const op = "database.postgres.GetRandomPhoto"

	var photoPath string
	err := s.db.QueryRow(context.Background(),
		"SELECT photo FROM photos ORDER BY RANDOM() LIMIT 1;").Scan(&photoPath)
	if err != nil {
		log.Println(op, "error:", err)
		return "", err
	}
	return photoPath, nil
}

func (s *Storage) GetRatingByPhoto(photo string) (float64, error) {
	const op = "database.postgres.GetRatingByPhoto"

	var rating float64
	err := s.db.QueryRow(context.Background(),
		"SELECT rating FROM photos WHERE photo = $1;",
		photo).Scan(&rating)
	if err != nil {
		log.Println(op, "error:", err)
		return 0, err
	}
	return rating, nil
}

func (s *Storage) UpdateRatings(winner string, winnerRating float64, loser string, loserRating float64) error {
	const op = "database.postgres.UpdateRatings"

	tx, err := s.db.Begin(context.Background())
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())

	_, err = tx.Exec(context.Background(),
		"UPDATE photos SET rating = $1 WHERE photo = $2;",
		winnerRating, winner)
	if err != nil {
		return err
	}

	_, err = tx.Exec(context.Background(),
		"UPDATE photos SET rating = $1 WHERE photo = $2;",
		loserRating, loser)
	if err != nil {
		return err
	}

	return tx.Commit(context.Background())
}

func (s *Storage) AddPhoto(photo string) (int, error) {
	const op = "database.postgres.GetRatingByPhoto"

	var id int
	err := s.db.QueryRow(context.Background(),
		"INSERT INTO photos(photo) VALUES ($1) RETURNING id;",
		photo).Scan(&id)
	if err != nil {
		log.Println(op, "error:", err)
		return 0, err
	}
	return id, nil
}
