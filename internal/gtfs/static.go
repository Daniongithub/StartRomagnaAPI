package gtfs

import (
	"errors"
	"fmt"
	"io"
	"log"
	"strings"
	"time"

	"startromagnaapi/config"
	"startromagnaapi/internal/repository"
	"startromagnaapi/internal/repository/static"
	"startromagnaapi/internal/service"
	"startromagnaapi/internal/utils"

	gtfsparserwr "github.com/Leocraft1/gtfsparser-with-reader"
	"github.com/jmoiron/sqlx"
)

var errInvalidStaticFeed = errors.New("Invalid static GTFS feed")

// StaticImportError retains detailed errors for logs and a summary safe for notifications.
type StaticImportError struct {
	cause   error
	summary string
}

func (e *StaticImportError) Error() string   { return e.cause.Error() }
func (e *StaticImportError) Unwrap() error   { return e.cause }
func (e *StaticImportError) Summary() string { return e.summary }

func UpdateStatic() error {
	return repository.WithAdvisoryLock(repository.DB_STATIC, "startromagnaapi:update-static-gtfs", updateStatic)
}

// RunStaticUpdate reports the outcome of the shared scheduled and manual import.
func RunStaticUpdate(reportFailure func(string, error, string)) error {
	err := UpdateStatic()
	switch {
	case err == nil:
		log.Println("Updated all static GTFS feeds")
	case errors.Is(err, repository.ErrAdvisoryLockBusy):
		log.Printf("Skipped static GTFS update: %v", err)
		return err
	default:
		const operation = "Static GTFS update reported errors"
		summary := operation
		if importErr, ok := errors.AsType[*StaticImportError](err); ok {
			summary += "\n" + importErr.Summary()
		}
		reportFailure(operation, err, summary)
	}
	if repository.DB_STATIC != nil {
		reportStaticCalendarStatus(reportFailure)
	}
	return err
}

func reportStaticCalendarStatus(reportFailure func(string, error, string)) {
	today := utils.RomeNow().Format(time.DateOnly)
	dates, err := static.GetExpiredCalendarDates(today)
	if err != nil {
		const operation = "Static GTFS calendar check failed"
		reportFailure(operation, err, operation)
		return
	}
	if len(dates) == 0 {
		return
	}

	const operation = "Static GTFS calendars expire today or have expired"
	details := make([]string, 0, len(dates))
	for _, date := range dates {
		details = append(details, fmt.Sprintf("%s: last calendar date %s", date.Basin, date.LastDate.Format(time.DateOnly)))
	}
	summary := operation + " (" + today + ", Europe/Rome)\n" + strings.Join(details, "\n")
	reportFailure(operation, errors.New(strings.Join(details, ", ")), summary)
}

func updateStatic() error {
	// start := time.Now() // Uncomment to measure import duration.
	log.Println("Started static GTFS update.")
	var failures []error
	var summaries []string
	for _, source := range []struct {
		basin, file    string
		skipValidation bool
	}{
		{"RA", "GTFSStatic_Ravenna.zip", true}, {"FC", "GTFSStatic_FOCE.zip", false}, {"RN", "GTFSStatic_Rimini.zip", false},
	} {
		feed, err := getStatic("/start/gtfs/AVM/"+source.file, source.skipValidation)
		stage := "Download failed"
		if err == nil {
			stage = "Database import failed"
			err = static.SaveSnapshot(source.basin, feed)
		} else if errors.Is(err, errInvalidStaticFeed) {
			stage = "Feed parsing or validation failed"
		}
		if err != nil {
			failures = append(failures, fmt.Errorf("Static %s: %w", source.basin, err))
			summaries = append(summaries, source.basin+": "+stage)
			continue
		}
		log.Printf("Updated static GTFS for %s", source.basin)
	}
	if err := errors.Join(failures...); err != nil {
		return &StaticImportError{cause: err, summary: strings.Join(summaries, "\n")}
	}
	// log.Printf("Static GTFS updated in %s", time.Since(start))
	return nil
}

func UpdateRouteInfos() error {
	raw, err := service.ScrapeRouteInfo(config.ROUTE_INFO_URL)
	if err != nil {
		return err
	}
	infos := service.ProcessRouteInfo(*raw)
	if len(infos) == 0 {
		return fmt.Errorf("Route info: no recognized routes, preserving existing data")
	}
	return repository.InTransaction(repository.DB_STATIC, func(tx *sqlx.Tx) error {
		if _, err := tx.Exec("DELETE FROM route_infos"); err != nil {
			return err
		}
		return static.SaveRouteInfos(tx, infos)
	})
}

func getStatic(feedPath string, skipValidation bool) (*gtfsparserwr.Feed, error) {
	feed := gtfsparserwr.NewFeed()
	// Skip stop-time validation for feeds with known data issues.
	if skipValidation {
		feed.Opts.SkipStopTimeValidation = true
	}
	err := readFTPFeed(feedPath, func(body io.Reader) error {
		if err := parseStaticFeed(feed, body); err != nil {
			return fmt.Errorf("%w: %w", errInvalidStaticFeed, err)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", feedPath, err)
	}
	return feed, nil
}

func parseStaticFeed(feed *gtfsparserwr.Feed, body io.Reader) (err error) {
	// The parser can panic while reading a malformed CSV header.
	defer func() {
		if failure := recover(); failure != nil {
			err = fmt.Errorf("Static GTFS parser panic: %v", failure)
		}
	}()
	return feed.ParseReader(body)
}
