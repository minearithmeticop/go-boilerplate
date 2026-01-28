package dto

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// --- Custom Types for JSON Unmarshalling ---

const customDateFormat = "02/01/2006" // dd/MM/yyyy

// CustomDate is a wrapper around time.Time to handle "dd/MM/yyyy" format.
type CustomDate struct {
	time.Time
}

// UnmarshalJSON implements the json.Unmarshaler interface.
func (cd *CustomDate) UnmarshalJSON(b []byte) error {
	s := strings.Trim(string(b), "\"")
	if s == "null" || s == "" {
		cd.Time = time.Time{} // Handle null or empty string as zero time
		return nil
	}
	t, err := time.Parse(customDateFormat, s)
	if err != nil {
		return fmt.Errorf("failed to parse date string '%s' with format '%s': %w", s, customDateFormat, err)
	}
	cd.Time = t
	return nil
}

// MarshalJSON implements the json.Marshaler interface.
func (cd CustomDate) MarshalJSON() ([]byte, error) {
	if cd.Time.IsZero() {
		return []byte("null"), nil // Marshal zero time as null
	}
	return []byte(fmt.Sprintf("\"%s\"", cd.Time.Format(customDateFormat))), nil
}

// CustomBool for handling 0/1 or true/false from JSON for boolean fields.
type CustomBool bool

// UnmarshalJSON implements the json.Unmarshaler interface for CustomBool.
func (cb *CustomBool) UnmarshalJSON(b []byte) error {
	s := strings.Trim(string(b), "\"")
	if s == "true" || s == "1" {
		*cb = true
		return nil
	}
	if s == "false" || s == "0" {
		*cb = false
		return nil
	}
	// Try parsing as int for 0/1, though string "0"/"1" is already handled
	i, err := strconv.Atoi(s)
	if err == nil {
		if i == 1 {
			*cb = true
			return nil
		}
		if i == 0 {
			*cb = false
			return nil
		}
	}
	return fmt.Errorf("invalid boolean value for CustomBool: %s, expected true/false or 1/0", s)
}

// MarshalJSON implements the json.Marshaler interface for CustomBool.
func (cb CustomBool) MarshalJSON() ([]byte, error) {
	return json.Marshal(bool(cb)) // Marshal as standard true/false
}
