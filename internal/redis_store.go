package internal

import (
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const defaultHoldTTL = 2 * time.Minute

// Redis store implements the sesssion based seat booking backed by redis

//Key structure {MovieID}:{SeatID}  -> session JSON(TTL = held, no TTL = confirmed)
//session:{SessionID}               -> seat key {Reverse lookup}

type RedisStore struct {
	rdb *redis.Client
}

func NewRedisStore(rdb *redis.Client) *RedisStore {
	return &RedisStore{rdb:rdb}
}

//sessionKey builds the reverse lookup key for a session
func sessionKey(id string) string {
	return fmt.Sprintf("Session: %s", id)
}

func (s *RedisStore) Book(b Booking) error {
	session, err := s.hold(b)

	if(err != nil) {
		return err
	}
	log.Printf("Session Booked %v", session)

	return nil
}

func (s *RedisStore) ListBookings(movieID string) []Booking {
	return []Booking{}
}

func (s *RedisStore) hold(b Booking) (Booking, error) {
	id := uuid.New().String()
	now := time.Now()

	return Booking{
		ID: id,
		MovieID: b.MovieID,
		SeatID: b.SeatID,
		UserID: b.UserID,
		Status: "held",
		ExpiresAt: now.Add(defaultHoldTTL), 
	}, nil
}