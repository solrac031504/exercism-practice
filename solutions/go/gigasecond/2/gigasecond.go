// Package gigasecond contains methods for altering dates with gigaseconds.
package gigasecond

// import path for the time package from the standard library
import "time"

// AddGigasecond returns the input date after one gigasecond.
func AddGigasecond(t time.Time) time.Time {
	gigasecond := int64(1e9)
	
	return t.Add(time.Second * time.Duration(gigasecond))
}
