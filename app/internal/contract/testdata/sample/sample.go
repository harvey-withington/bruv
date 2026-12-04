// Package sample exercises every shape the contract generator handles.
package sample

import (
	"context"
	"encoding/json"
	"time"
)

type Kind string

const (
	KindTask Kind = "task"
	KindIdea Kind = "idea"
)

type Stamp struct {
	CreatedAt time.Time `json:"created_at"`
}

type Card struct {
	Stamp
	ID       string          `json:"id"`
	Kind     Kind            `json:"kind"`
	Tags     []string        `json:"tags"`
	Due      *time.Time      `json:"due_date"`
	Parent   *Card           `json:"parent,omitempty"`
	Meta     map[string]any  `json:"meta,omitempty"`
	Raw      json.RawMessage `json:"raw"`
	Counts   map[string]int  `json:"counts"`
	Children []*Card         `json:"children"`
	Thumb    []byte          `json:"thumb"`
	Hidden   string          `json:"-"`
	private  string
}

type API struct{}

// GetCard fetches one card.
//
// The second paragraph is folded into the same line.
func (a *API) GetCard(ctx context.Context, id string) (*Card, error) { return nil, nil }
func (a *API) ListCards(kind Kind, limit int) ([]Card, error)        { return nil, nil }
func (a *API) DeleteCard(id string) error                            { return nil }
func (a *API) UpdateCard(card Card, _ bool) Card                     { return card }
func (a *API) helper()                                               {}
