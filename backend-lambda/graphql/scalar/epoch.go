package scalar

import (
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"time"
)

// Epoch is a custom scalar for handling Unix timestamps
type Epoch time.Time

// MarshalGQL implements the graphql.Marshaler interface
func (t Epoch) MarshalGQL(w io.Writer) {
	timestamp := time.Time(t).Unix()
	w.Write([]byte(strconv.FormatInt(timestamp, 10)))
}

// UnmarshalGQL implements the graphql.Unmarshaler interface
func (t *Epoch) UnmarshalGQL(v interface{}) error {
	switch v := v.(type) {
	case string:
		i, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			return fmt.Errorf("epoch must be a valid unix timestamp: %w", err)
		}
		*t = Epoch(time.Unix(i, 0))
		return nil
	case int:
		*t = Epoch(time.Unix(int64(v), 0))
		return nil
	case int64:
		*t = Epoch(time.Unix(v, 0))
		return nil
	case float64:
		*t = Epoch(time.Unix(int64(v), 0))
		return nil
	case json.Number:
		i, err := v.Int64()
		if err != nil {
			return fmt.Errorf("epoch must be a valid unix timestamp: %w", err)
		}
		*t = Epoch(time.Unix(i, 0))
		return nil
	default:
		return fmt.Errorf("epoch must be a unix timestamp")
	}
}

// MarshalJSON implements the json.Marshaler interface
func (t Epoch) MarshalJSON() ([]byte, error) {
	return json.Marshal(time.Time(t).Unix())
}

// UnmarshalJSON implements the json.Unmarshaler interface
func (t *Epoch) UnmarshalJSON(b []byte) error {
	var i int64
	err := json.Unmarshal(b, &i)
	if err != nil {
		return err
	}
	*t = Epoch(time.Unix(i, 0))
	return nil
}
