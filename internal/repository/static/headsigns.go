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
	// Select each shape once and look up terminal stops only for missing destinations.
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
			COALESCE(h.disp_dest, (
				SELECT MIN(s.stop_name)
				FROM trips AS t
				INNER JOIN stop_times AS st
					ON st.basin = t.basin AND st.trip_id = t.trip_id
					AND st.stop_sequence = (
						SELECT last_stop.stop_sequence
						FROM stop_times AS last_stop
						WHERE last_stop.basin = t.basin AND last_stop.trip_id = t.trip_id
						ORDER BY last_stop.stop_sequence DESC
						LIMIT 1
					)
				INNER JOIN stops AS s
					ON s.basin = st.basin AND s.stop_id = st.stop_id
				WHERE t.basin = route_shapes.basin
					AND t.route_id = route_shapes.route_id
					AND t.shape_id = route_shapes.shape_id
			)) AS disp_dest
		FROM (
			SELECT DISTINCT basin, route_id, shape_id
			FROM trips
			WHERE basin = ? AND route_id = ?
		) AS route_shapes
		INNER JOIN headsigns AS h
			ON h.basin = route_shapes.basin AND h.shape_id = route_shapes.shape_id
		INNER JOIN routes AS r
			ON r.basin = route_shapes.basin AND r.route_id = route_shapes.route_id
		WHERE h.still_exists = 1
		ORDER BY h.shape_id
	`, basin, routeid)
	if err != nil {
		notify.ReportError("Failed to read a route's shapes", err)
	}

	return results
}
