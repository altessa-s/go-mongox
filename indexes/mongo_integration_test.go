//go:build integration

// Copyright 2021-2026 ALTESSA SOLUTIONS INC.
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package indexes_test

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/altessa-s/go-mongox/indexes"
)

func collection(t *testing.T, opts *options.ClientOptions) *mongo.Collection {
	t.Helper()

	uri := os.Getenv("MONGO_URI")
	if uri == "" {
		t.Skip("set MONGO_URI to run MongoDB integration tests")
	}

	client, err := mongo.Connect(opts.ApplyURI(uri).SetServerSelectionTimeout(10 * time.Second))
	if err != nil {
		t.Fatal(err)
	}

	coll := client.Database("go_mongox_it").Collection(bson.NewObjectID().Hex())

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), 10*time.Second)
		defer cancel()

		if err := coll.Drop(ctx); err != nil {
			t.Error(err)
		}

		if err := client.Disconnect(ctx); err != nil {
			t.Error(err)
		}
	})

	return coll
}

func TestMongoIndexConflicts(t *testing.T) {
	t.Parallel()
	coll := collection(t, options.Client())
	keys := bson.D{{Key: "rank", Value: 1}}
	builder := options.Index().SetName("rank")
	models := []mongo.IndexModel{{Keys: keys, Options: builder}}
	before := len(builder.List())

	var group sync.WaitGroup
	for range 4 {
		group.Go(func() {
			if err := indexes.Ensure(t.Context(), coll, models); err != nil {
				t.Error(err)
			}
		})
	}

	group.Wait()

	if len(builder.List()) != before {
		t.Fatal("Ensure modified shared options")
	}

	for _, tc := range []struct {
		model mongo.IndexModel
		code  int
	}{
		{mongo.IndexModel{Keys: keys, Options: options.Index().SetName("alternate_rank")}, 85},
		{mongo.IndexModel{Keys: bson.D{{Key: "other", Value: 1}}, Options: options.Index().SetName("rank")}, 86},
	} {
		err := indexes.Ensure(t.Context(), coll, []mongo.IndexModel{tc.model})

		var server mongo.ServerError
		if !errors.As(err, &server) || !server.HasErrorCode(tc.code) {
			t.Fatalf("want server code %d, got %v", tc.code, err)
		}
	}

	if err := indexes.Ensure(t.Context(), coll, models); err != nil {
		t.Fatalf("original index changed: %v", err)
	}
}
