// Package usecase only passes calls on.
package usecase

import (
	"context"

	"github.com/alextanhongpin/clean-architecture-learn/docs/guide/examples/tags/layered"
)

// Store keeps tags.
type Store interface {
	ListTags(context.Context) ([]layered.Tag, error)
	// RenameTag returns layered.ErrTagNotFound when no tag has the ID.
	RenameTag(ctx context.Context, id int64, name string) error
}

// Tags groups the use cases for tags.
type Tags struct{ store Store }

// NewTags returns Tags that are kept in store.
func NewTags(store Store) *Tags { return &Tags{store: store} }

// List returns all tags.
func (t *Tags) List(ctx context.Context) ([]layered.Tag, error) {
	return t.store.ListTags(ctx)
}

// Rename changes the name of a tag.
func (t *Tags) Rename(ctx context.Context, id int64, name string) error {
	return t.store.RenameTag(ctx, id, name)
}
