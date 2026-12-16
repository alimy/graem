package i18n

import "time"

var (
	weekdaysEN = [...]string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}
	weekdaysZH = [...]string{"周日", "周一", "周二", "周三", "周四", "周五", "周六"}
)

func DateLabel(t, now time.Time) string {
	if t.IsZero() {
		return ""
	}
	if sameDay(t, now) {
		return T("date.today")
	}
	y, m, d := now.Date()
	yesterday := time.Date(y, m, d, 0, 0, 0, 0, now.Location()).AddDate(0, 0, -1)
	if sameDay(t, yesterday) {
		return T("date.yesterday")
	}
	if current == ZH {
		if t.Year() == now.Year() {
			return t.Format("1月2日")
		}
		return t.Format("2006年1月2日")
	}
	if t.Year() == now.Year() {
		return t.Format("2 January")
	}
	return t.Format("2 January 2006")
}

func TimeLabel(t, now time.Time) string {
	if t.IsZero() {
		return ""
	}
	if sameDay(t, now) {
		return t.Format("15:04")
	}
	y, m, d := now.Date()
	yesterday := time.Date(y, m, d, 0, 0, 0, 0, now.Location()).AddDate(0, 0, -1)
	if sameDay(t, yesterday) {
		return T("date.yesterday")
	}
	if now.Sub(t) < 7*24*time.Hour {
		if current == ZH {
			return weekdaysZH[int(t.Weekday())]
		}
		return weekdaysEN[int(t.Weekday())]
	}
	if t.Year() == now.Year() {
		if current == ZH {
			return t.Format("1月2日")
		}
		return t.Format("2 Jan")
	}
	return t.Format("02.01.06")
}

func ClockLabel(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("15:04")
}

func sameDay(a, b time.Time) bool {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	return ay == by && am == bm && ad == bd
}
