package booking

import (
	"context"
	"encoding/json"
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
	ctx := context.Background()
	key := fmt.Sprintf("Seat:%s:%s", b.MovieID,b.SeatID)
	
	b.ID = id
	val, _ := json.Marshal(b) // Marshal takes interface and returns byte[] slice and error

	res := s.rdb.SetArgs(ctx, key, val, redis.SetArgs{
		Mode: "NX",
		TTL: defaultHoldTTL,
	})
	ok := res.Val() == "OK"
	if !ok {
		return Booking{}, ErrSeatAlreadyBooked
	}

	s.rdb.Set(ctx, sessionKey(id), key, defaultHoldTTL)

	return Booking{
		ID: id,
		MovieID: b.MovieID,
		SeatID: b.SeatID,
		UserID: b.UserID,
		Status: "held",
		ExpiresAt: now.Add(defaultHoldTTL), 
	}, nil
}