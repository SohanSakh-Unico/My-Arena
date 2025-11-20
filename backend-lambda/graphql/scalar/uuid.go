package scalar

import (
	"encoding/json"
	"fmt"
	"github.com/google/uuid"
	"io"
)

// Epoch is a custom scalar for handling Unix timestamps
type UUID uuid.UUID

// MarshalGQL implements the graphql.Marshaler interface
func (t UUID) MarshalGQL(w io.Writer) {
	timestamp := fmt.Sprintf("\"%s\"", (uuid.UUID(t)).String())
	w.Write([]byte(timestamp))
}

// UnmarshalGQL implements the graphql.Unmarshaler interface
func (t *UUID) UnmarshalGQL(v interface{}) error {
	switch v := v.(type) {
	case string:
		uu, err := uuid.Parse(v)
		if err != nil {
			return err
		}
		u := UUID(uu)
		*t = u
		return nil
	default:
		return fmt.Errorf("epoch must be a unix timestamp")
	}
}

// MarshalJSON implements the json.Marshaler interface
func (t UUID) MarshalJSON() ([]byte, error) {
	return json.Marshal(uuid.UUID(t).String())
}

// UnmarshalJSON implements the json.Unmarshaler interface
func (t *UUID) UnmarshalJSON(b []byte) error {
	var s string
	err := json.Unmarshal(b, &s)
	if err != nil {
		return err
	}
	uu, err := uuid.Parse(s)
	if err != nil {
		return err
	}
	u := UUID(uu)
	*t = u
	return nil
}
