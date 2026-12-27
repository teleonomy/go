package teleonomy

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"
)

// Nullable is a field that the API can send as null, such as a measurement
// that is not available. Its zero value is an absent field.
type Nullable[T any] struct {
	value T
	state nullableState
}

type nullableState uint8

const (
	nullableAbsent nullableState = iota
	nullableNull
	nullableSet
)

// NewNullable returns a field set to value.
func NewNullable[T any](value T) Nullable[T] {
	return Nullable[T]{value: value, state: nullableSet}
}

// Null returns a field set to null.
func Null[T any]() Nullable[T] { return Nullable[T]{state: nullableNull} }

// Get returns the value and true, or the zero value and false when the field is
// null or absent.
func (n Nullable[T]) Get() (T, bool) { return n.value, n.state == nullableSet }

// IsNull reports whether the field is present and null.
func (n Nullable[T]) IsNull() bool { return n.state == nullableNull }

// IsZero reports whether the field is absent. encoding/json uses it to omit
// the field.
func (n Nullable[T]) IsZero() bool { return n.state == nullableAbsent }

// MarshalJSON encodes the value, or null when there is none.
func (n Nullable[T]) MarshalJSON() ([]byte, error) {
	if n.state != nullableSet {
		return []byte("null"), nil
	}
	return json.Marshal(n.value)
}

// UnmarshalJSON decodes a value or null.
func (n *Nullable[T]) UnmarshalJSON(data []byte) error {
	if bytes.Equal(data, []byte("null")) {
		*n = Null[T]()
		return nil
	}
	var value T
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*n = NewNullable(value)
	return nil
}

// Double is a floating-point number. The API writes values that JSON numbers
// cannot express as the strings "NaN", "Infinity" and "-Infinity".
type Double float64

// MarshalJSON encodes d as a number or as one of the three strings.
func (d Double) MarshalJSON() ([]byte, error) {
	switch f := float64(d); {
	case math.IsNaN(f):
		return []byte(`"NaN"`), nil
	case math.IsInf(f, 1):
		return []byte(`"Infinity"`), nil
	case math.IsInf(f, -1):
		return []byte(`"-Infinity"`), nil
	default:
		return json.Marshal(f)
	}
}

// UnmarshalJSON decodes a number or one of the three strings.
func (d *Double) UnmarshalJSON(data []byte) error {
	switch string(data) {
	case `"NaN"`:
		*d = Double(math.NaN())
	case `"Infinity"`:
		*d = Double(math.Inf(1))
	case `"-Infinity"`:
		*d = Double(math.Inf(-1))
	default:
		return json.Unmarshal(data, (*float64)(d))
	}
	return nil
}

// Duration is a signed number of seconds with up to nine fractional digits and
// the suffix s, such as "3s" or "-0.001s". It can be longer than a
// [time.Duration].
type Duration string

// NewDuration returns d as the API writes it.
func NewDuration(d time.Duration) Duration {
	sign, n := "", uint64(d) //nolint:gosec // The negation below undoes the wrap, also for the smallest duration.
	if d < 0 {
		sign, n = "-", -n
	}
	text := fmt.Sprintf("%s%d.%09d", sign, n/uint64(time.Second), n%uint64(time.Second))
	return Duration(strings.TrimSuffix(strings.TrimRight(text, "0"), ".") + "s")
}

// TimeDuration returns d as a [time.Duration], or an error when d is malformed
// or out of its range of about 292 years.
func (d Duration) TimeDuration() (time.Duration, error) {
	return time.ParseDuration(string(d))
}
