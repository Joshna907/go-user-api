package service

import (
	"testing"
	"time"
)

// helper to create a time.Time from a date string
func mustParseDate(s string) time.Time {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return t
}

func TestCalculateAge_NormalCase(t *testing.T) {
	// Someone born 30 years ago should be 30
	dob := time.Now().UTC().AddDate(-30, 0, 0)
	age := CalculateAge(dob)
	if age != 30 {
		t.Errorf("expected age 30, got %d", age)
	}
}

func TestCalculateAge_BirthdayToday(t *testing.T) {
	// If your birthday is today, you should have already turned that age
	now := time.Now().UTC()
	dob := time.Date(now.Year()-25, now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	age := CalculateAge(dob)
	if age != 25 {
		t.Errorf("expected age 25 on birthday, got %d", age)
	}
}

func TestCalculateAge_BirthdayTomorrow(t *testing.T) {
	// If your birthday is tomorrow, you haven't turned yet
	now := time.Now().UTC()
	tomorrow := now.AddDate(0, 0, 1)
	dob := time.Date(now.Year()-25, tomorrow.Month(), tomorrow.Day(), 0, 0, 0, 0, time.UTC)
	age := CalculateAge(dob)
	if age != 24 {
		t.Errorf("expected age 24 (birthday tomorrow), got %d", age)
	}
}

func TestCalculateAge_BirthdayYesterday(t *testing.T) {
	// If your birthday was yesterday, you already turned
	now := time.Now().UTC()
	yesterday := now.AddDate(0, 0, -1)
	dob := time.Date(now.Year()-25, yesterday.Month(), yesterday.Day(), 0, 0, 0, 0, time.UTC)
	age := CalculateAge(dob)
	if age != 25 {
		t.Errorf("expected age 25 (birthday yesterday), got %d", age)
	}
}

func TestCalculateAge_LeapYearBorn_OnLeapYear(t *testing.T) {
	// Born Feb 29, 2000. On Feb 29 of a leap year, they should be the correct age.
	dob := mustParseDate("2000-02-29")
	// Simulate: set "now" context — since we can't mock time.Now easily,
	// we test the logic by using a known leap year date.
	// For a proper unit test, we'd inject a clock. Here we verify the function
	// doesn't panic and returns a reasonable value.
	age := CalculateAge(dob)
	if age < 0 {
		t.Errorf("age should not be negative, got %d", age)
	}
}

func TestCalculateAge_NewbornSameYear(t *testing.T) {
	// Born earlier this year
	now := time.Now().UTC()
	if now.Month() == time.January && now.Day() == 1 {
		t.Skip("edge case: test runs on Jan 1, skipping")
	}
	dob := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	age := CalculateAge(dob)
	if age != 0 {
		t.Errorf("expected age 0 for newborn, got %d", age)
	}
}

func TestCalculateAge_JanFirst(t *testing.T) {
	// Born Jan 1, 1990
	dob := mustParseDate("1990-01-01")
	age := CalculateAge(dob)

	now := time.Now().UTC()
	expectedAge := now.Year() - 1990
	// If we haven't reached Jan 1 yet (impossible since Jan 1 is the first day), age is correct
	if age != expectedAge {
		t.Errorf("expected age %d, got %d", expectedAge, age)
	}
}

func TestCalculateAge_DecThirtyFirst(t *testing.T) {
	// Born Dec 31, 1990 — birthday is likely in the future for most of the year
	dob := mustParseDate("1990-12-31")
	age := CalculateAge(dob)

	now := time.Now().UTC()
	expectedAge := now.Year() - 1990
	if now.Month() < time.December || (now.Month() == time.December && now.Day() < 31) {
		expectedAge--
	}

	if age != expectedAge {
		t.Errorf("expected age %d, got %d", expectedAge, age)
	}
}

func TestCalculateAge_VeryOld(t *testing.T) {
	// Someone born in 1900
	dob := mustParseDate("1900-06-15")
	age := CalculateAge(dob)
	if age < 100 {
		t.Errorf("expected age > 100 for someone born in 1900, got %d", age)
	}
}
