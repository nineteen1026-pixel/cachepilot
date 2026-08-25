package snapshot

import (
	"bytes"
	"cachepilot/internal/entry"
	"cachepilot/internal/model"
	"cachepilot/internal/policy"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

const Version = 1

type Snapshot struct {
	Version   int                 `json:"version"`
	CreatedAt time.Time           `json:"created_at"`
	Policies  []model.RoutePolicy `json:"policies"`
	Entries   []entry.Entry       `json:"entries"`
}

func Validate(s Snapshot) error {
	if err := ValidateEnvelope(s); err != nil {
		return err
	}
	for _, p := range s.Policies {
		if err := policy.Validate(p); err != nil {
			return fmt.Errorf("snapshot: policy %s: %w", p.ID, err)
		}
	}
	return nil
}

func ValidateEnvelope(s Snapshot) error {
	if s.Version != Version {
		return fmt.Errorf("snapshot: unsupported version %d", s.Version)
	}
	if s.CreatedAt.IsZero() {
		return errors.New("snapshot: created_at missing")
	}
	policies := make(map[string]bool, len(s.Policies))
	for _, p := range s.Policies {
		policies[p.ID] = true
	}
	for _, item := range s.Entries {
		if item.Key == "" || item.Hash == "" || item.PolicyID == "" {
			return errors.New("snapshot: entry identity is incomplete")
		}
		if !policies[item.PolicyID] {
			return fmt.Errorf("snapshot: entry references unknown policy %s", item.PolicyID)
		}
		if item.StoredAt.IsZero() || item.ExpiresAt.IsZero() || item.StaleUntil.IsZero() || item.ExpiresAt.Before(item.StoredAt) || item.StaleUntil.Before(item.ExpiresAt) {
			return fmt.Errorf("snapshot: entry %s has invalid lifetime", item.Key)
		}
	}
	return nil
}

func Encode(s Snapshot) ([]byte, error) {
	if s.Version == 0 {
		s.Version = Version
	}
	if s.Version != Version {
		return nil, fmt.Errorf("snapshot: unsupported version %d", s.Version)
	}
	if s.CreatedAt.IsZero() {
		return nil, errors.New("snapshot: created_at required")
	}
	return json.Marshal(s)
}
func EncodeIndent(s Snapshot) ([]byte, error) {
	data, err := Encode(s)
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	if err := json.Indent(&out, data, "", "  "); err != nil {
		return nil, err
	}
	out.WriteByte('\n')
	return out.Bytes(), nil
}
func Decode(data []byte) (Snapshot, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var s Snapshot
	if err := decoder.Decode(&s); err != nil {
		return Snapshot{}, fmt.Errorf("snapshot: decode: %w", err)
	}
	if err := Validate(s); err != nil {
		return Snapshot{}, err
	}
	for i := range s.Policies {
		s.Policies[i] = s.Policies[i].Clone()
	}
	for i := range s.Entries {
		s.Entries[i] = s.Entries[i].Clone()
	}
	return s, nil
}
func FilterLive(s Snapshot, now time.Time) Snapshot {
	out := Snapshot{Version: Version, CreatedAt: s.CreatedAt, Policies: append([]model.RoutePolicy(nil), s.Policies...)}
	for _, e := range s.Entries {
		if e.State(now) != entry.Expired {
			out.Entries = append(out.Entries, e.Clone())
		}
	}
	return out
}
