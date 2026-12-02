package modelFlight

// ============================================================
// Kargo (koleksi cargo_crgsmr): 1 dokumen per penerbangan per
// route segmen. Dibuat dari ekspor CSV kargo, bukan dari ICDA lama.
// Nama field sudah nama aplikasi (bukan nama legacy), sehingga
// filter role (mis. region) berlaku langsung.
// ============================================================

// Satu baris tabel cargo aggregates
type CargoAgregates struct {
	CargoKey              string  `bson:"cargo_key" json:"cargo_key"`
	PrimaryKey            string  `bson:"primary_key" json:"primary_key"`
	DateOperating         int32   `bson:"date_operating" json:"date_operating"`
	DayOperating          string  `bson:"day_operating" json:"day_operating"`
	TimeOperating         int64   `bson:"time_operating" json:"time_operating"`
	TimeBucketOperating   string  `bson:"time_bucket_operating" json:"time_bucket_operating"`
	AirlineOperating      string  `bson:"airline_operating" json:"airline_operating"`
	FlightNumberOperating string  `bson:"flight_number_operating" json:"flight_number_operating"`
	Departure             string  `bson:"departure" json:"departure"`
	Arrival               string  `bson:"arrival" json:"arrival"`
	RouteOperating        string  `bson:"route_operating" json:"route_operating"`
	Region                string  `bson:"region" json:"region"`
	AircraftType          string  `bson:"aircraft_type" json:"aircraft_type"`
	Registration          string  `bson:"registration" json:"registration"`
	TotalAwb              int64   `bson:"total_awb" json:"total_awb"`
	TotalPieces           float64 `bson:"total_pieces" json:"total_pieces"`
	TotalGrossWeight      float64 `bson:"total_gross_weight" json:"total_gross_weight"`
	TotalChargeableWeight float64 `bson:"total_chargeable_weight" json:"total_chargeable_weight"`
	TotalRevenue          float64 `bson:"total_revenue" json:"total_revenue"`
	RevenuePerkg          float64 `bson:"revenue_perkg" json:"revenue_perkg"`
}

// Angka ringkas kargo satu periode
type CargoMetric struct {
	Flight float64 `bson:"flight" json:"flight"` // jumlah penerbangan (prmkey unik)
	Awb    float64 `bson:"awb" json:"awb"`
	Cw     float64 `bson:"cw" json:"cw"`   // chargeable weight (kg)
	Rev    float64 `bson:"rev" json:"rev"` // revenue IDR
	Yield  float64 `bson:"yield" json:"yield"`
}

// KPI hari laporan + rata-rata harian 30 hari sebelumnya
type CargoKpi struct {
	Date int32       `json:"date"` // tanggal data yang dipakai (yymmdd)
	Now  CargoMetric `json:"now"`
	Prev CargoMetric `json:"prev"`
	Days int         `json:"days"` // jumlah hari pembanding
}

// Satu titik tren (hari / minggu / bulan)
type CargoTrend struct {
	Label string `json:"label"`
	Date  int32  `json:"date"` // tanggal awal periode
	CargoMetric
}

// Baris ranking route / slot waktu
type CargoGroup struct {
	Key         string `bson:"_id" json:"key"`
	CargoMetric `bson:",inline"`
}
