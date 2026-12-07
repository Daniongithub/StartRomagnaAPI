package service

import (
	"startromagnaapi/internal/model"
	"startromagnaapi/internal/repository/realtime"
	"startromagnaapi/internal/utils"
)

func ProcessNextstops(tripId string) model.NextStops {
	nextstops := realtime.GetNextStops(tripId)

	utils.FixStopWDel(nextstops.Stops)
	nextstops.Delay = nextstops.Stops[0].DelayMin

	return nextstops
}
