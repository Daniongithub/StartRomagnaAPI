package gtfs

import (
	"errors"
	"fmt"
	"io"
	"log"
	"strings"
	"sync"

	"startromagnaapi/internal/repository"
	"startromagnaapi/internal/repository/realtime"

	"github.com/MobilityData/gtfs-realtime-bindings/golang/gtfs"
	"github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"
)

const (
	serviceAlerts    string = "service-alerts"
	tripUpdates      string = "trip-updates"
	vehiclePositions string = "vehicle-positions"
)

var basins []string = []string{"RA", "FC", "RN"}

// RealtimeImportError carries the log details and a summary safe for notifications.
type RealtimeImportError struct {
	cause   error
	summary string
}

func (e *RealtimeImportError) Error() string   { return e.cause.Error() }
func (e *RealtimeImportError) Unwrap() error   { return e.cause }
func (e *RealtimeImportError) Summary() string { return e.summary }

// Fetch every basin before touching the DB: a failed download preserves the snapshot.
func fetchRT(kind string) (map[string]*gtfs.FeedMessage, error) {
	type result struct {
		feed *gtfs.FeedMessage
		err  error
	}
	results := make([]result, len(basins))
	var wg sync.WaitGroup
	for i, basin := range basins {
		wg.Go(func() { results[i].feed, results[i].err = getRT(rtURL(basin, kind)) })
	}
	wg.Wait()
	feeds := make(map[string]*gtfs.FeedMessage, len(basins))
	var failures []error
	var summaries []string
	for i, basin := range basins {
		if results[i].err != nil {
			//Tries again if read has once failed
			log.Println(fmt.Errorf("Fetch %s feed for %s: %w, trying again...", kind, basin, results[i].err))
			if strings.Contains(results[i].err.Error(), "(FTP status 550)") {
				wg.Go(func() { results[i].feed, results[i].err = getRT(rtURL(basin, kind)) })
				wg.Wait()
			} else {
				return nil, fmt.Errorf("Fetch %s feed for %s: %w", kind, basin, results[i].err)
			}
		}
		feeds[basin] = results[i].feed
	}
	if err := errors.Join(failures...); err != nil {
		return nil, &RealtimeImportError{cause: err, summary: strings.Join(summaries, "\n")}
	}
	return feeds, nil
}

func UpdateAlerts() error {
	feeds, err := fetchRT(serviceAlerts)
	if err != nil {
		return err
	}
	return realtimeDatabaseError(realtime.SaveAlerts(feeds))
}

func UpdateTripUpdates() error {
	feeds, err := fetchRT(tripUpdates)
	if err != nil {
		return err
	}
	err = repository.InTransaction(repository.DB_RT, func(tx *sqlx.Tx) error {
		if _, err := tx.Exec("DELETE FROM stop_time_updates"); err != nil {
			return fmt.Errorf("Clear stop_time_updates: %w", err)
		}
		if _, err := tx.Exec("DELETE FROM trip_updates"); err != nil {
			return fmt.Errorf("Clear trip_updates: %w", err)
		}
		if err := realtime.SaveTripUpdates(tx, feeds); err != nil {
			return err
		}
		return realtime.SaveStopTimeUpd(tx, feeds)
	})
	return realtimeDatabaseError(err)
}

func UpdateVehiclePositions() error {
	feeds, err := fetchRT(vehiclePositions)
	if err != nil {
		return err
	}
	err = repository.InTransaction(repository.DB_RT, func(tx *sqlx.Tx) error {
		if _, err := tx.Exec("DELETE FROM vehicle_positions"); err != nil {
			return fmt.Errorf("Clear vehicle_positions: %w", err)
		}
		return realtime.SaveVehiclePositions(tx, feeds)
	})
	return realtimeDatabaseError(err)
}

func realtimeDatabaseError(err error) error {
	if err == nil {
		return nil
	}
	summary := "Database update failed"
	if dbErr, ok := errors.AsType[*mysql.MySQLError](err); ok {
		summary += fmt.Sprintf(" (database error %d)", dbErr.Number)
	}
	return &RealtimeImportError{cause: fmt.Errorf("%s: %w", summary, err), summary: summary}
}

func rtURL(basin, ft string) string {
	return "/start/gtfs-rt/start-gtfs-rt-" + ft + "-" + strings.ToLower(basin) + ".pb"
}

func getRT(path string) (*gtfs.FeedMessage, error) {
	var body []byte
	err := readFTPFeed(path, func(reader io.Reader) error {
		var err error
		body, err = io.ReadAll(reader)
		if err != nil {
			return &ftpFeedError{stage: "FTP payload read failed", cause: err}
		}
		return nil
	})
	if err != nil {
		summary := "FTP download failed"
		if ftpErr, ok := errors.AsType[*ftpFeedError](err); ok {
			summary = ftpErr.summary()
		}
		return nil, realtimeFeedFailure(path, len(body), summary, err)
	}
	if len(body) == 0 {
		const stage = "Empty FTP payload"
		return nil, realtimeFeedFailure(path, 0, stage, errors.New(stage))
	}

	var feed gtfs.FeedMessage

	if err := proto.Unmarshal(body, &feed); err != nil {
		stage := "Invalid protobuf payload"
		if hasTruncatedWireField(body) {
			stage = "Truncated protobuf payload"
		}
		return nil, realtimeFeedFailure(path, len(body), stage, fmt.Errorf("%s: %w", stage, err))
	}

	if feed.Header == nil {
		const stage = "Missing GTFS realtime header"
		return nil, realtimeFeedFailure(path, len(body), stage, errors.New(stage))
	}
	if feed.GetHeader().GetIncrementality() != gtfs.FeedHeader_FULL_DATASET {
		stage := fmt.Sprintf("Unsupported GTFS realtime incrementality %s", feed.GetHeader().GetIncrementality())
		return nil, realtimeFeedFailure(path, len(body), stage, errors.New(stage))
	}
	return &feed, nil
}

func realtimeFeedFailure(path string, size int, summary string, err error) error {
	received := fmt.Sprintf("bytes_received=%d", size)
	return &RealtimeImportError{
		cause:   fmt.Errorf("%s (%s): %w", path, received, err),
		summary: fmt.Sprintf("%s (%s)", summary, received),
	}
}

// Inspect the top-level wire framing only after protobuf decoding fails.
func hasTruncatedWireField(data []byte) bool {
	for len(data) > 0 {
		_, _, size := protowire.ConsumeField(data)
		if size < 0 {
			return errors.Is(protowire.ParseError(size), io.ErrUnexpectedEOF)
		}
		data = data[size:]
	}
	return false
}
