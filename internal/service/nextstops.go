package service

import (
	"startromagnaapi/internal/model"
	"startromagnaapi/internal/repository/realtime"
	"startromagnaapi/internal/utils"
)

func ProcessNextstops(tripId string) model.NextStops {
	nextstops := realtime.GetNextStops(tripId)

	for idx := range nextstops.Stops {
		val := &nextstops.Stops[idx]
		val.ArrivalTimePlannStr = val.ArrivalTime.Format("15:04:05")
	}
	utils.FixStopWDel(nextstops.Stops)
	//If no arrivals are detected (vehicle GPS problem) don't try to append delay
	if len(nextstops.Stops) != 0 {
		nextstops.Delay = &nextstops.Stops[0].DelayMin
	}

	return nextstops
}
