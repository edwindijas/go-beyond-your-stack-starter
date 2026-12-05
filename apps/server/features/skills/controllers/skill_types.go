package controllers

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"time"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/services"
)

// skillResource is the wire representation of a skill in API responses.
type skillResource struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	ParentID  *int64 `json:"parent_id"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// toSkillResource converts a service view into its wire representation.
// Timestamps are formatted as UTC RFC 3339; ParentID stays nil (JSON null) for roots.
func toSkillResource(v services.SkillView) skillResource {
	return skillResource{
		ID:        v.ID,
		Name:      v.Name,
		ParentID:  v.ParentID,
		CreatedAt: v.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt: v.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

// skillInput is the request body for create and update. Pointer fields let the
// controller distinguish a missing value from a zero value.
type skillInput struct {
	Name     *string `json:"name"`
	ParentID *int64  `json:"parent_id"`
}

// encodeSkillInput serializes a skillInput to JSON.
func encodeSkillInput(in skillInput) ([]byte, error) {
	return json.Marshal(in)
}

// parseSkillInput strictly decodes a single JSON object into a skillInput,
// rejecting unknown fields and trailing data.
func parseSkillInput(data []byte) (skillInput, error) {
	var in skillInput
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return skillInput{}, errors.New("request body must be a JSON object, got null")
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		return skillInput{}, err
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return skillInput{}, errors.New("unexpected trailing data after JSON object")
	}
	return in, nil
}
