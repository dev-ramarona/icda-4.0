package modelFlight

// FlightReportRow satu baris report insight: gabungan semua penerbangan
// dengan airline + flight number yang sama (flight number join, kalau
// kosong flight number biasa). Kargo ikut digabung lewat primary_key.
type FlightReportRow struct {
	Airline      string   `json:"airline"`
	FlightNumber string   `json:"flight_number"`
	Joined       bool     `json:"joined"`    // ada penerbangan hasil join
	Marketing    []string `json:"marketing"` // flight number asli yang digabung (kalau beda)
	Routes       []string `json:"routes"`
	Regions      []string `json:"regions"`
	Flight       int32    `json:"flight"`
	Days         int32    `json:"days"`
	Seat         int64    `json:"seat"`
	Pax          int64    `json:"pax"`
	Lf           float64  `json:"lf"` // persen
	Flh          float64  `json:"flh"`
	Rev          float64  `json:"rev"` // revenue penumpang
	Cost         float64  `json:"cost"`
	Profit       float64  `json:"profit"` // revenue penumpang - cost
	Rph          float64  `json:"rph"`
	Cph          float64  `json:"cph"`
	Rpp          float64  `json:"rpp"`
	ProfitFlight int32    `json:"profit_flight"`
	ProfitPrstnc float64  `json:"profit_prstnc"` // persen
	CargoFlight  int32    `json:"cargo_flight"`
	CargoAwb     int64    `json:"cargo_awb"`
	CargoCw      float64  `json:"cargo_cw"`
	CargoRev     float64  `json:"cargo_rev"`
	CargoYield   float64  `json:"cargo_yield"`
	TotalRev     float64  `json:"total_rev"` // revenue penumpang + kargo
}

// FlightReport response GET /flight/report
type FlightReport struct {
	Period string            `json:"period"`
	Start  int32             `json:"start"` // yymmdd
	End    int32             `json:"end"`   // yymmdd
	Cargo  bool              `json:"cargo"` // user boleh melihat kargo
	Total  FlightReportRow   `json:"total"`
	Rows   []FlightReportRow `json:"rows"`
}
