package store

import (
	"context"
	"fmt"
	"time"

	"f1database/internal/driver"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const (
	dbName         = "f1"
	collectionName = "drivers"
)

// Store handles MongoDB access for drivers.
type Store struct {
	coll *mongo.Collection
}

// New creates a Store using the given MongoDB URI. Database and collection are fixed.
func New(ctx context.Context, uri string) (*Store, error) {
	opts := options.Client().ApplyURI(uri)
	client, err := mongo.Connect(ctx, opts)
	if err != nil {
		return nil, fmt.Errorf("mongo connect: %w", err)
	}
	if err := client.Ping(ctx, nil); err != nil {
		_ = client.Disconnect(ctx)
		return nil, fmt.Errorf("mongo ping: %w", err)
	}
	coll := client.Database(dbName).Collection(collectionName)
	s := &Store{coll: coll}
	if err := s.ensureIndexes(ctx); err != nil {
		_ = client.Disconnect(ctx)
		return nil, err
	}
	return s, nil
}

// NewWithClient creates a Store with an existing collection (e.g. for tests or when connection is managed elsewhere).
func NewWithClient(coll *mongo.Collection) *Store {
	return &Store{coll: coll}
}

func (s *Store) ensureIndexes(ctx context.Context) error {
	// _id already has a unique index by default in MongoDB; do not create it explicitly.
	var err error
	for _, idx := range []string{"country", "debutYear", "championships", "raceWins"} {
		_, err = s.coll.Indexes().CreateOne(ctx, mongo.IndexModel{
			Keys: bson.D{{Key: idx, Value: 1}},
		})
		if err != nil {
			return fmt.Errorf("create index %s: %w", idx, err)
		}
	}
	return nil
}

// UpsertDriver inserts or replaces a driver by _id.
func (s *Store) UpsertDriver(ctx context.Context, d *driver.Driver) error {
	doc := bson.M{
		"_id":           d.ID,
		"name":          d.Name,
		"firstTeam":     d.FirstTeam,
		"lastTeam":      d.LastTeam,
		"country":       d.Country,
		"number":        d.Number,
		"debutYear":     d.DebutYear,
		"championships": d.Championships,
		"races":         d.Races,
		"raceWins":      d.RaceWins,
		"podiums":       d.Podiums,
	}
	opts := options.Replace().SetUpsert(true)
	_, err := s.coll.ReplaceOne(ctx, bson.M{"_id": d.ID}, doc, opts)
	return err
}

// GetByID returns the driver with the given id, or nil if not found.
func (s *Store) GetByID(ctx context.Context, id string) (*driver.Driver, error) {
	var d driver.Driver
	err := s.coll.FindOne(ctx, bson.M{"_id": id}).Decode(&d)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &d, nil
}

// ListOptions are optional filters and sort for listing drivers.
type ListOptions struct {
	Country       string
	ChampionsOnly bool   // if true, only drivers with championships >= 1
	SortBy        string // "championships", "raceWins", "debutYear", "name", ""
	Desc          bool
	Limit         int
	Offset        int
}

// List returns drivers matching the options.
func (s *Store) List(ctx context.Context, opts ListOptions) ([]*driver.Driver, error) {
	filter := bson.M{}
	if opts.Country != "" {
		filter["country"] = opts.Country
	}
	if opts.ChampionsOnly {
		filter["championships"] = bson.M{"$gte": 1}
	}
	findOpts := options.Find()
	if opts.Limit > 0 {
		findOpts.SetLimit(int64(opts.Limit))
	}
	if opts.Offset > 0 {
		findOpts.SetSkip(int64(opts.Offset))
	}
	switch opts.SortBy {
	case "championships", "raceWins", "debutYear", "name":
		order := 1
		if opts.Desc {
			order = -1
		}
		findOpts.SetSort(bson.D{{Key: opts.SortBy, Value: order}})
	default:
		findOpts.SetSort(bson.D{{Key: "_id", Value: 1}})
	}
	cur, err := s.coll.Find(ctx, filter, findOpts)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	var list []*driver.Driver
	for cur.Next(ctx) {
		var d driver.Driver
		if err := cur.Decode(&d); err != nil {
			return nil, err
		}
		list = append(list, &d)
	}
	return list, cur.Err()
}

// Count returns the number of drivers in the collection.
func (s *Store) Count(ctx context.Context) (int64, error) {
	return s.coll.CountDocuments(ctx, bson.M{})
}

// SeedDrivers inserts or replaces all given drivers (e.g. from seed data).
func (s *Store) SeedDrivers(ctx context.Context, drivers []*driver.Driver) error {
	for _, d := range drivers {
		if err := s.UpsertDriver(ctx, d); err != nil {
			return err
		}
	}
	return nil
}

// Ping verifies the store is reachable.
func (s *Store) Ping(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return s.coll.Database().Client().Ping(ctx, nil)
}
