package service

import (
	"testing"
	"time"
)

func TestCalculateAge(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		dob  time.Time
		now  time.Time
		want int
	}{
		{
			name: "birthday already occurred",
			dob:  date(1990, time.May, 10),
			now:  date(2025, time.June, 1),
			want: 35,
		},
		{
			name: "birthday is today",
			dob:  date(1990, time.May, 10),
			now:  date(2025, time.May, 10),
			want: 35,
		},
		{
			name: "birthday has not occurred",
			dob:  date(1990, time.December, 10),
			now:  date(2025, time.June, 1),
			want: 34,
		},
		{
			name: "newborn",
			dob:  date(2025, time.June, 1),
			now:  date(2025, time.June, 1),
			want: 0,
		},
		{
			name: "leap day before march",
			dob:  date(2000, time.February, 29),
			now:  date(2025, time.February, 28),
			want: 24,
		},
		{
			name: "leap day after february",
			dob:  date(2000, time.February, 29),
			now:  date(2025, time.March, 1),
			want: 25,
		},
	}

	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			if got := CalculateAge(test.dob, test.now); got != test.want {
				t.Fatalf("CalculateAge() = %d, want %d", got, test.want)
			}
		})
	}
}

func date(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}
