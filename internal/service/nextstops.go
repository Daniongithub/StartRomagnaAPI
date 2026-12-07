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
	nextstops.Delay = nextstops.Stops[0].DelayMin

	return nextstops
}
