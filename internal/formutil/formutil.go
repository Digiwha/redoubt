// Package formutil holds tiny helpers shared by every module's HTML-form
// parsing code, since an empty numeric form field should default to zero
// rather than fail to parse.
package formutil

import "strconv"

// OrZero returns "0" if s is empty, otherwise s unchanged.
func OrZero(s string) string {
	if s == "" {
		return "0"
	}
	return s
}

// Float parses s as a float64, treating an empty string as 0.
func Float(s string) (float64, error) {
	return strconv.ParseFloat(OrZero(s), 64)
}

// Int parses s as an int64, treating an empty string as 0.
func Int(s string) (int64, error) {
	return strconv.ParseInt(OrZero(s), 10, 64)
}
