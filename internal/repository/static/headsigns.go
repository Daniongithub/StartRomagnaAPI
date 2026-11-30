package static

import (
	"startromagnaapi/internal/model"
	"startromagnaapi/internal/notify"
	"startromagnaapi/internal/repository"
)

func GetHeadsignsByID(basin, shapeId string) *model.Headsign {
	var results []model.Headsign
	err := repository.DB_STATIC.Select(&results, "SELECT * FROM headsigns WHERE shape_id = ? AND basin = ?", shapeId, basin)
	if err != nil {
		notify.ReportError("Failed to read headsigns by ID", err)
	}
	if len(results) == 0 {
		return nil
	}

	return &results[0]
}

func GetHeadsignsByRouteID(basin, routeid string) []model.ShapeIDWInfo {
	var results []model.ShapeIDWInfo
	err := repository.DB_STATIC.Select(&results, `
		SELECT DISTINCT
		h.shape_id,
		CASE
			WHEN h.disp_linea IS NOT NULL THEN h.disp_linea
			WHEN r.disp_linea IS NOT NULL THEN r.disp_linea
			WHEN r.basin = 'RA' THEN r.route_short_name
			WHEN r.route_long_name IS NOT NULL AND r.route_long_name <> '' THEN r.route_long_name
			ELSE r.route_short_name
		END AS disp_linea,
		COALESCE(h.disp_dest, terminal.stop_name) AS disp_dest
		FROM headsigns AS h
		INNER JOIN trips AS t
		ON h.shape_id = t.shape_id AND h.basin = t.basin
		INNER JOIN routes AS r
		ON r.route_id = t.route_id AND r.basin = t.basin
		LEFT JOIN (
			SELECT
				last_trip.basin,
				last_trip.shape_id,
				MIN(s.stop_name) AS stop_name
			FROM (
				SELECT
					tr.basin,
					tr.trip_id,
					tr.shape_id,
					MAX(st.stop_sequence) AS last_sequence
					FROM trips AS tr
					INNER JOIN stop_times AS st
						ON st.basin = tr.basin AND st.trip_id = tr.trip_id
					WHERE tr.basin = ? AND tr.route_id = ?
					GROUP BY tr.basin, tr.trip_id, tr.shape_id
				) AS last_trip
				INNER JOIN stop_times AS st
					ON st.basin = last_trip.basin
					AND st.trip_id = last_trip.trip_id
					AND st.stop_sequence = last_trip.last_sequence
				INNER JOIN stops AS s
					ON s.basin = st.basin AND s.stop_id = st.stop_id
				GROUP BY last_trip.basin, last_trip.shape_id
			) AS terminal
		ON terminal.basin = h.basin AND terminal.shape_id = h.shape_id
		WHERE h.basin = ? AND t.route_id = ? AND h.still_exists = 1
		ORDER BY h.shape_id
	`, basin, routeid, basin, routeid)
	if err != nil {
		notify.ReportError("Failed to read a route's shapes", err)
	}

	return results
}
