package static

import (
	"database/sql"
	"time"

	"startromagnaapi/internal/notify"
	"startromagnaapi/internal/repository"
)

type CalendarEndDate struct {
	Basin    string    `db:"basin"`
	LastDate time.Time `db:"last_date"`
}

func GetExpiredCalendarDates(today string) ([]CalendarEndDate, error) {
	var dates []CalendarEndDate
	err := repository.DB_STATIC.Select(&dates, `SELECT basin, MAX(date) AS last_date FROM calendar_dates WHERE basin IN ('RA', 'FC', 'RN') GROUP BY basin HAVING MAX(date) <= ? ORDER BY basin`, today)
	return dates, err
}

func GetCalDatesRange(basin string) (string, string) {
	var min, max sql.NullTime

	err := repository.DB_STATIC.QueryRow("SELECT MIN(date), MAX(date) FROM calendar_dates WHERE basin = ?", basin).Scan(&min, &max)

	if err != nil {
		notify.ReportError("Failed to read a basin's calendar range", err)
		return "", ""
	}

	if !min.Valid || !max.Valid {
		return "", ""
	}
	return min.Time.Format("2006-01-02"), max.Time.Format("2006-01-02")
}
