package service

import (
	"encoding/json"
	"net/http"
	"startromagnaapi/internal/model"
	"startromagnaapi/internal/notify"
	"startromagnaapi/internal/utils"
	"time"
)

func GetCorseSopp(url, basin string, date time.Time) []model.CorsaSopp {
	var dateParam string
	if date.Equal(utils.GetTodayDate()) {
		dateParam = "today"
	} else {
		dateParam = "tomorrow"
	}
	basinMap := make(map[string]string)
	basinMap["RA"] = "Ravenna"
	basinMap["FC"] = "Forli-Cesena"
	basinMap["RN"] = "Rimini"

	request, err := http.Get(url + "?day=" + dateParam + "&basin=" + basinMap[basin])
	if err != nil {
		notify.ReportError("Unable to open corsesopp endpoint", err)
	}

	var parsed model.CorseSoppResponse
	json.NewDecoder(request.Body).Decode(&parsed)
	var response []model.CorsaSopp
	for _, val := range parsed.Corse {
		response = append(response, val.ToDomain())
	}

	return response
}
