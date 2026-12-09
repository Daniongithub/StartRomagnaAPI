package model

type CorsaSopp struct {
	Basin         string `json:"basin"`
	Line          string `json:"line"`
	StartStopName string `json:"start_stop_name"`
	EndStopName   string `json:"end_stop_name"`
	From          string `json:"from"`
	To            string `json:"to"`
}

type CorseSoppResponse struct {
	Corse []CorsaSoppRaw `json:"Corse"`
}

type CorsaSoppRaw struct {
	Basin         string `json:"Bacino"`
	Line          string `json:"Linea"`
	StartStopName string `json:"Partenza"`
	EndStopName   string `json:"Destinazione"`
	From          string `json:"Dalle"`
	To            string `json:"Alle"`
}

func (c CorsaSoppRaw) ToDomain() CorsaSopp {
	return CorsaSopp{
		Basin:         c.Basin,
		Line:          c.Line,
		StartStopName: c.StartStopName,
		EndStopName:   c.EndStopName,
		From:          c.From,
		To:            c.To,
	}
}
