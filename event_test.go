package dashboard_test

import (
	"testing"
	"time"

	dashboard "family-dashboard"
)

func stockholm() *time.Location {
	loc, err := time.LoadLocation("Europe/Stockholm")
	if err != nil {
		panic(err)
	}
	return loc
}

func todayEventsFixtures(loc *time.Location) (sameDay, previousDay, nextDay, midnightBoundary dashboard.Event) {
	sameDay = dashboard.Event{
		Summary: "same day",
		Start:   time.Date(2026, 9, 17, 9, 0, 0, 0, loc),
		End:     time.Date(2026, 9, 17, 10, 0, 0, 0, loc),
	}
	previousDay = dashboard.Event{
		Summary: "previous day",
		Start:   time.Date(2026, 9, 16, 23, 0, 0, 0, loc),
		End:     time.Date(2026, 9, 17, 0, 0, 0, 0, loc),
	}
	nextDay = dashboard.Event{
		Summary: "next day",
		Start:   time.Date(2026, 9, 18, 0, 0, 0, 0, loc),
		End:     time.Date(2026, 9, 18, 1, 0, 0, 0, loc),
	}
	midnightBoundary = dashboard.Event{
		Summary: "midnight boundary",
		Start:   time.Date(2026, 9, 17, 0, 0, 0, 0, loc),
		End:     time.Date(2026, 9, 17, 1, 0, 0, 0, loc),
	}
	return sameDay, previousDay, nextDay, midnightBoundary
}

func assertTodayEvents(t *testing.T, got, want []dashboard.Event) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("TodayEvents() = %v, want %v", got, want)
	}
	for i := range got {
		if got[i].Summary != want[i].Summary {
			t.Errorf("TodayEvents()[%d] = %q, want %q", i, got[i].Summary, want[i].Summary)
		}
	}
}

func TestTodayEvents(t *testing.T) {
	loc := stockholm()
	now := time.Date(2026, 9, 17, 12, 0, 0, 0, loc)
	sameDay, previousDay, nextDay, midnightBoundary := todayEventsFixtures(loc)

	tests := []struct {
		name   string
		events []dashboard.Event
		want   []dashboard.Event
	}{
		{
			name:   "event on same day is included",
			events: []dashboard.Event{sameDay},
			want:   []dashboard.Event{sameDay},
		},
		{
			name:   "event on previous day is excluded",
			events: []dashboard.Event{previousDay},
			want:   nil,
		},
		{
			name:   "event on next day is excluded",
			events: []dashboard.Event{nextDay},
			want:   nil,
		},
		{
			name:   "empty input returns empty slice",
			events: []dashboard.Event{},
			want:   nil,
		},
		{
			name:   "event starting at midnight boundary is included",
			events: []dashboard.Event{midnightBoundary},
			want:   []dashboard.Event{midnightBoundary},
		},
		{
			name:   "mixed events filters to only today",
			events: []dashboard.Event{previousDay, sameDay, nextDay, midnightBoundary},
			want:   []dashboard.Event{sameDay, midnightBoundary},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertTodayEvents(t, dashboard.TodayEvents(tt.events, now), tt.want)
		})
	}
}

func homeworkEventsFixtures(loc *time.Location) (dayZero, daySix, daySeven, sportsAllDay, provEvent dashboard.Event) {
	dayZero = dashboard.Event{
		Summary: "Läxa matte",
		Start:   time.Date(2026, 9, 17, 9, 0, 0, 0, loc),
		End:     time.Date(2026, 9, 17, 10, 0, 0, 0, loc),
	}
	daySix = dashboard.Event{
		Summary: "Läxa engelska",
		Start:   time.Date(2026, 9, 23, 9, 0, 0, 0, loc),
		End:     time.Date(2026, 9, 23, 10, 0, 0, 0, loc),
	}
	daySeven = dashboard.Event{
		Summary: "Läxa svenska",
		Start:   time.Date(2026, 9, 24, 9, 0, 0, 0, loc),
		End:     time.Date(2026, 9, 24, 10, 0, 0, 0, loc),
	}
	sportsAllDay = dashboard.Event{
		Summary: "Fotbollsträning",
		AllDay:  true,
		Start:   time.Date(2026, 9, 18, 0, 0, 0, 0, loc),
		End:     time.Date(2026, 9, 19, 0, 0, 0, 0, loc),
	}
	provEvent = dashboard.Event{
		Summary:     "Matteprov åk 5",
		Description: "Skriftligt prov i matematik",
		Start:       time.Date(2026, 9, 18, 9, 0, 0, 0, loc),
		End:         time.Date(2026, 9, 18, 10, 0, 0, 0, loc),
	}
	return dayZero, daySix, daySeven, sportsAllDay, provEvent
}

func homeworkKeywordFixtures(loc *time.Location) (lasLaxa, upperLaxa, engelskLaxa, numberedLaxa, laxhjalp, lasning dashboard.Event) {
	start := time.Date(2026, 9, 19, 9, 0, 0, 0, loc)
	end := time.Date(2026, 9, 19, 10, 0, 0, 0, loc)
	lasLaxa = dashboard.Event{Summary: "Läsläxa, Svenska, Åk 5", Start: start, End: end}
	upperLaxa = dashboard.Event{Summary: "LÄXA matte", Start: start, End: end}
	engelskLaxa = dashboard.Event{Summary: "Engelskläxa", Start: start, End: end}
	numberedLaxa = dashboard.Event{Summary: "Läxa 9, Matematik, Åk 5", Start: start, End: end}
	laxhjalp = dashboard.Event{Summary: "Läxhjälp", Start: start, End: end}
	lasning = dashboard.Event{Summary: "Läsning", Start: start, End: end}
	return lasLaxa, upperLaxa, engelskLaxa, numberedLaxa, laxhjalp, lasning
}

func TestHomeworkEvents(t *testing.T) {
	loc := stockholm()
	now := time.Date(2026, 9, 17, 12, 0, 0, 0, loc)
	dayZero, daySix, daySeven, sportsAllDay, provEvent := homeworkEventsFixtures(loc)
	lasLaxa, upperLaxa, engelskLaxa, numberedLaxa, laxhjalp, lasning := homeworkKeywordFixtures(loc)

	tests := []struct {
		name   string
		events []dashboard.Event
		want   []dashboard.Event
	}{
		{
			name:   "homework event today is included",
			events: []dashboard.Event{dayZero},
			want:   []dashboard.Event{dayZero},
		},
		{
			name:   "homework event on day 6 boundary is included",
			events: []dashboard.Event{daySix},
			want:   []dashboard.Event{daySix},
		},
		{
			name:   "homework event on day 7 is excluded",
			events: []dashboard.Event{daySeven},
			want:   nil,
		},
		{
			name:   "non-homework event within window is excluded",
			events: []dashboard.Event{sportsAllDay},
			want:   nil,
		},
		{
			name:   "event matched by prov in description is included",
			events: []dashboard.Event{provEvent},
			want:   []dashboard.Event{provEvent},
		},
		{
			name:   "läxa inside a compound word is included",
			events: []dashboard.Event{lasLaxa},
			want:   []dashboard.Event{lasLaxa},
		},
		{
			name:   "upper-case LÄXA is included",
			events: []dashboard.Event{upperLaxa},
			want:   []dashboard.Event{upperLaxa},
		},
		{
			name:   "läxa as a word suffix is included",
			events: []dashboard.Event{engelskLaxa},
			want:   []dashboard.Event{engelskLaxa},
		},
		{
			name:   "numbered Läxa prefix is included",
			events: []dashboard.Event{numberedLaxa},
			want:   []dashboard.Event{numberedLaxa},
		},
		{
			name:   "Läxhjälp without läxa is excluded",
			events: []dashboard.Event{laxhjalp},
			want:   nil,
		},
		{
			name:   "Läsning without läxa is excluded",
			events: []dashboard.Event{lasning},
			want:   nil,
		},
		{
			name:   "empty input returns nil",
			events: []dashboard.Event{},
			want:   nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertTodayEvents(t, dashboard.HomeworkEvents(tt.events, now), tt.want)
		})
	}
}

func upcomingEventsFixtures(loc *time.Location) (tomorrow, dayPlusSix, today, dayPlusSeven, homeworkEvent, provEvent, trainingEvent, cupEvent dashboard.Event) {
	tomorrow = dashboard.Event{
		Summary: "Bortamatch",
		Start:   time.Date(2026, 9, 18, 10, 0, 0, 0, loc),
		End:     time.Date(2026, 9, 18, 11, 0, 0, 0, loc),
	}
	dayPlusSix = dashboard.Event{
		Summary: "Innebandyturnering",
		Start:   time.Date(2026, 9, 23, 9, 0, 0, 0, loc),
		End:     time.Date(2026, 9, 23, 10, 0, 0, 0, loc),
	}
	today = dashboard.Event{
		Summary: "Simskola",
		Start:   time.Date(2026, 9, 17, 9, 0, 0, 0, loc),
		End:     time.Date(2026, 9, 17, 10, 0, 0, 0, loc),
	}
	dayPlusSeven = dashboard.Event{
		Summary: "Filmkväll",
		Start:   time.Date(2026, 9, 24, 9, 0, 0, 0, loc),
		End:     time.Date(2026, 9, 24, 10, 0, 0, 0, loc),
	}
	homeworkEvent = dashboard.Event{
		Summary: "Läxa matte",
		Start:   time.Date(2026, 9, 19, 9, 0, 0, 0, loc),
		End:     time.Date(2026, 9, 19, 10, 0, 0, 0, loc),
	}
	provEvent = dashboard.Event{
		Summary:     "Matteprov åk 5",
		Description: "Skriftligt prov i matematik",
		Start:       time.Date(2026, 9, 19, 9, 0, 0, 0, loc),
		End:         time.Date(2026, 9, 19, 10, 0, 0, 0, loc),
	}
	trainingEvent = dashboard.Event{
		Summary: "Träning - F2015 Vit",
		Start:   time.Date(2026, 9, 19, 18, 0, 0, 0, loc),
		End:     time.Date(2026, 9, 19, 19, 0, 0, 0, loc),
	}
	cupEvent = dashboard.Event{
		Summary: "Cup, mer info kommer senare! - F2015 Vit",
		Start:   time.Date(2026, 9, 19, 9, 0, 0, 0, loc),
		End:     time.Date(2026, 9, 19, 10, 0, 0, 0, loc),
	}
	return tomorrow, dayPlusSix, today, dayPlusSeven, homeworkEvent, provEvent, trainingEvent, cupEvent
}

func TestUpcomingEvents(t *testing.T) {
	loc := stockholm()
	now := time.Date(2026, 9, 17, 12, 0, 0, 0, loc)
	tomorrow, dayPlusSix, today, dayPlusSeven, homeworkEvent, provEvent, trainingEvent, cupEvent := upcomingEventsFixtures(loc)
	lasLaxa, _, _, _, laxhjalp, _ := homeworkKeywordFixtures(loc)

	tests := []struct {
		name   string
		events []dashboard.Event
		want   []dashboard.Event
	}{
		{
			name:   "event tomorrow is included",
			events: []dashboard.Event{tomorrow},
			want:   []dashboard.Event{tomorrow},
		},
		{
			name:   "event on day+6 boundary is included",
			events: []dashboard.Event{dayPlusSix},
			want:   []dashboard.Event{dayPlusSix},
		},
		{
			name:   "event today is excluded",
			events: []dashboard.Event{today},
			want:   nil,
		},
		{
			name:   "event on day+7 is excluded",
			events: []dashboard.Event{dayPlusSeven},
			want:   nil,
		},
		{
			name:   "homework event in window is excluded",
			events: []dashboard.Event{homeworkEvent},
			want:   nil,
		},
		{
			name:   "prov event in window is excluded",
			events: []dashboard.Event{provEvent},
			want:   nil,
		},
		{
			name:   "training event in window is excluded",
			events: []dashboard.Event{trainingEvent},
			want:   nil,
		},
		{
			name:   "cup event in window is included",
			events: []dashboard.Event{cupEvent},
			want:   []dashboard.Event{cupEvent},
		},
		{
			name:   "läxa inside a compound word in window is excluded",
			events: []dashboard.Event{lasLaxa},
			want:   nil,
		},
		{
			name:   "Läxhjälp in window is included",
			events: []dashboard.Event{laxhjalp},
			want:   []dashboard.Event{laxhjalp},
		},
		{
			name:   "empty input returns nil",
			events: []dashboard.Event{},
			want:   nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertTodayEvents(t, dashboard.UpcomingEvents(tt.events, now), tt.want)
		})
	}
}

func assertOwners(t *testing.T, got []dashboard.Event, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("WithOwner() = %v, want %d events", got, len(want))
	}
	for i := range got {
		if got[i].Owner != want[i] {
			t.Errorf("WithOwner()[%d].Owner = %q, want %q", i, got[i].Owner, want[i])
		}
	}
}

func TestWithOwner(t *testing.T) {
	tests := []struct {
		name   string
		events []dashboard.Event
		owner  string
		want   []string
	}{
		{
			name: "non-empty slice gets owner set on all elements",
			events: []dashboard.Event{
				{Summary: "first"},
				{Summary: "second"},
			},
			owner: "alice",
			want:  []string{"alice", "alice"},
		},
		{
			name:   "empty slice returns nil",
			events: []dashboard.Event{},
			owner:  "alice",
			want:   nil,
		},
		{
			name: "existing owner is overwritten",
			events: []dashboard.Event{
				{Summary: "first", Owner: "bob"},
			},
			owner: "alice",
			want:  []string{"alice"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertOwners(t, dashboard.WithOwner(tt.events, tt.owner), tt.want)
		})
	}
}
