package booking

import "time"
import "fmt"

// Schedule returns a time.Time from a string containing a date.
func Schedule(date string) time.Time {
	t, _ := time.Parse("1/2/2006 15:04:05", date)

	return t
}

// HasPassed returns whether a date has passed.
func HasPassed(date string) bool {
	schedule, _ := time.Parse("January 1, 2006 15:04:05", date)
	
	now := time.Now()

	return now.After(schedule)
}

// IsAfternoonAppointment returns whether a time is in the afternoon.
func IsAfternoonAppointment(date string) bool {
	schedule, _ := time.Parse("Monday, January 1, 2006 15:04:05", date)
	
	hour := schedule.Hour()

	return hour >= 12 && hour < 18
}

// Description returns a formatted string of the appointment time.
func Description(date string) string {
	schedule := Schedule(date)
	dateString := schedule.Format("Monday, January 2, 2006, at 15:04")

	return "You have an appointment on " + dateString + "."
}

// AnniversaryDate returns a Time with this year's anniversary.
func AnniversaryDate() time.Time {
	now := time.Now()
	dateString := fmt.Sprintf("%d-09-15", now.Year())

	anniversary, _ := time.Parse("2006-01-02", dateString)

	return anniversary
}
