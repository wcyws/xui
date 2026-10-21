package trafficpolicy

import (
	"errors"
	"time"
)

// calendarDay, daysInMonth and the next-month candidate selection are adapted
// from MHSanaei/3x-ui internal/web/service/calendar_renew.go at
// 2730e4d071ae7d05225d44930463fccfa89b630e, under GPL-3.0 (LICENSE.3x-ui).
// Modified 2026-10-21: explicit UTC anchor, original day and full time including
// nanoseconds replace midnight/default location/day. Bounded LatestDue is XUI's
// adaptation; the reference job/writer/renewal and reenable flows are not copied.

func calendarDay(year int, month time.Month, anchor time.Time) time.Time {
	day := anchor.Day()
	last := daysInMonth(year, month)
	if day > last {
		day = last
	}
	return time.Date(year, month, day, anchor.Hour(), anchor.Minute(), anchor.Second(), anchor.Nanosecond(), time.UTC)
}

func daysInMonth(year int, month time.Month) int {
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

func (p FixedResetPolicy) nextCalendar(from time.Time) (time.Time, error) {
	if from.Before(p.FirstResetAt) {
		return p.FirstResetAt.UTC(), nil
	}
	var candidate time.Time
	switch p.Kind {
	case "monthly":
		candidate = calendarDay(from.Year(), from.Month(), p.FirstResetAt)
		if !candidate.After(from) {
			year, month := from.Year(), from.Month()+1
			if month > time.December {
				year, month = year+1, time.January
			}
			candidate = calendarDay(year, month, p.FirstResetAt)
		}
	case "daily", "weekly":
		due, _ := p.latestCalendarDue(from)
		days := 1
		if p.Kind == "weekly" {
			days = 7
		}
		candidate = due.AddDate(0, 0, days)
	default:
		return time.Time{}, errors.New("invalid reset kind")
	}
	if candidate.Year() > 9999 {
		return time.Time{}, errors.New("next reset exceeds representable UTC time")
	}
	return candidate, nil
}

// At most the current and previous month are inspected; daily/weekly use an
// integer phase calculation, without scanning missed boundaries or durations
// that overflow over the supported UTC year range.
func (p FixedResetPolicy) latestCalendarDue(now time.Time) (time.Time, bool) {
	if now.Before(p.FirstResetAt) {
		return time.Time{}, false
	}
	if p.Kind == "monthly" {
		candidate := calendarDay(now.Year(), now.Month(), p.FirstResetAt)
		if candidate.After(now) {
			candidate = calendarDay(now.Year(), now.Month()-1, p.FirstResetAt)
		}
		return candidate, !candidate.Before(p.FirstResetAt)
	}
	seconds := now.Unix() - p.FirstResetAt.Unix()
	if now.Nanosecond() < p.FirstResetAt.Nanosecond() {
		seconds--
	}
	days := int64(1)
	if p.Kind == "weekly" {
		days = 7
	}
	steps := seconds / (days * 86400)
	return p.FirstResetAt.UTC().AddDate(0, 0, int(steps*days)), true
}
