package controllers

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/services"
	"pgregory.net/rapid"
)

// Feature: skills-routes, Property 19: Skill resources serialize with exactly the required fields
// **Validates: Requirements 12.1, 12.2**
func TestProperty19_SkillResourceSerializesWithExactFields(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		view := services.SkillView{
			ID:        rapid.Int64Min(1).Draw(t, "id"),
			Name:      rapid.String().Draw(t, "name"),
			CreatedAt: time.Unix(rapid.Int64Range(0, 4_000_000_000).Draw(t, "created"), 0),
			UpdatedAt: time.Unix(rapid.Int64Range(0, 4_000_000_000).Draw(t, "updated"), 0),
		}
		if rapid.Bool().Draw(t, "hasParent") {
			p := rapid.Int64Min(1).Draw(t, "parent")
			view.ParentID = &p
		}

		data, err := json.Marshal(toSkillResource(view))
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}

		var raw map[string]json.RawMessage
		if err := json.Unmarshal(data, &raw); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}

		want := []string{"id", "name", "parent_id", "created_at", "updated_at"}
		if len(raw) != len(want) {
			t.Fatalf("got %d keys, want %d: %s", len(raw), len(want), data)
		}
		for _, k := range want {
			if _, ok := raw[k]; !ok {
				t.Fatalf("missing key %q in %s", k, data)
			}
		}

		isNull := string(raw["parent_id"]) == "null"
		if isNull != (view.ParentID == nil) {
			t.Fatalf("parent_id null=%v but ParentID nil=%v: %s", isNull, view.ParentID == nil, data)
		}
	})
}

// Feature: skills-routes, Property 20: Timestamps serialize as UTC RFC 3339
// **Validates: Requirements 12.3**
func TestProperty20_TimestampsSerializeAsUTCRFC3339(t *testing.T) {
	genTime := rapid.Custom(func(t *rapid.T) time.Time {
		offset := rapid.IntRange(-14*3600, 14*3600).Draw(t, "offsetSeconds")
		sec := rapid.Int64Range(0, 4102444800).Draw(t, "unixSeconds") // 1970..2100
		nsec := rapid.Int64Range(0, 999_999_999).Draw(t, "nanos")
		return time.Unix(sec, nsec).In(time.FixedZone("zone", offset))
	})

	rapid.Check(t, func(t *rapid.T) {
		created := genTime.Draw(t, "createdAt")
		updated := genTime.Draw(t, "updatedAt")

		res := toSkillResource(services.SkillView{
			ID:        1,
			Name:      "n",
			CreatedAt: created,
			UpdatedAt: updated,
		})

		for _, c := range []struct {
			field string
			got   string
			want  time.Time
		}{
			{"created_at", res.CreatedAt, created},
			{"updated_at", res.UpdatedAt, updated},
		} {
			parsed, err := time.Parse(time.RFC3339, c.got)
			if err != nil {
				t.Fatalf("%s %q does not parse as RFC 3339: %v", c.field, c.got, err)
			}
			if _, off := parsed.Zone(); off != 0 || c.got[len(c.got)-1] != 'Z' {
				t.Fatalf("%s %q is not UTC", c.field, c.got)
			}
			// RFC 3339 output has second precision.
			if want := c.want.UTC().Truncate(time.Second); !parsed.Equal(want) {
				t.Fatalf("%s %q = %v, want instant %v", c.field, c.got, parsed, want)
			}
		}
	})
}

// Feature: skills-routes, Property 21: Skill_Resource round-trips through JSON
// **Validates: Requirements 12.5**
func TestSkillResourceRoundTripProperty(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		ts := func(label string) string {
			sec := rapid.Int64Range(0, 4102444800).Draw(t, label)
			return time.Unix(sec, 0).UTC().Format(time.RFC3339)
		}

		want := skillResource{
			ID:        rapid.Int64Min(1).Draw(t, "id"),
			Name:      rapid.String().Draw(t, "name"),
			ParentID:  rapid.Ptr(rapid.Int64Min(1), true).Draw(t, "parent_id"),
			CreatedAt: ts("created_at"),
			UpdatedAt: ts("updated_at"),
		}

		first, err := json.Marshal(want)
		if err != nil {
			t.Fatalf("first encode: %v", err)
		}

		var decoded skillResource
		if err := json.Unmarshal(first, &decoded); err != nil {
			t.Fatalf("decode %s: %v", first, err)
		}
		if !reflect.DeepEqual(want, decoded) {
			t.Fatalf("decoded value differs: want %+v, got %+v", want, decoded)
		}

		second, err := json.Marshal(decoded)
		if err != nil {
			t.Fatalf("second encode: %v", err)
		}
		if !bytes.Equal(first, second) {
			t.Fatalf("re-encoded JSON differs:\nfirst:  %s\nsecond: %s", first, second)
		}
	})
}

// Feature: skills-routes, Property 22: Skill_Input round-trips through JSON
// **Validates: Requirements 12.6**
func TestProperty22_SkillInputRoundTripsThroughJSON(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		var in skillInput
		if rapid.Bool().Draw(t, "hasName") {
			name := rapid.String().Draw(t, "name")
			in.Name = &name
		}
		if rapid.Bool().Draw(t, "hasParent") {
			parent := rapid.Int64Min(1).Draw(t, "parent")
			in.ParentID = &parent
		}

		encoded, err := encodeSkillInput(in)
		if err != nil {
			t.Fatalf("encode: %v", err)
		}
		first, err := parseSkillInput(encoded)
		if err != nil {
			t.Fatalf("parse of %s: %v", encoded, err)
		}
		reencoded, err := encodeSkillInput(first)
		if err != nil {
			t.Fatalf("re-encode: %v", err)
		}
		second, err := parseSkillInput(reencoded)
		if err != nil {
			t.Fatalf("second parse of %s: %v", reencoded, err)
		}
		if !reflect.DeepEqual(first, second) {
			t.Fatalf("round trip mismatch: %+v != %+v", first, second)
		}
	})
}
