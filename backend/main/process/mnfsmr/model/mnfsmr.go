// Package mdlMnfsmr = bentuk dokumen summary manifest (mnfest_*).
//
// mnfest_mnfsmr: satu dokumen per flight (tanggal + airline + flight +
// depart), dibangun dari psglst_psgdtl. prmkey sama dengan psglst_psgsmr
// (airlfl+flnbfl+depart+datefl), jadi bisa digabung. Nama field gaya
// legacy 6 huruf. Angka 0 dan daftar kosong tidak disimpan (omitempty).
package mdlMnfsmr

// Hitungan per kunci (mis. status kupon, kode IR, alasan NOT CLEAR).
// Disimpan sebagai array supaya kunci bebas karakter (titik, $) aman.
type MdlMnfsmrKeycnt struct {
	Keystr string `json:"keystr" bson:"keystr"`
	Totcnt int64  `json:"totcnt" bson:"totcnt"`
}

// Satu kupon Suspect (kasus surcharge yang diperiksa admin & station,
// status di mnfest_mnfchk): berat bagasi penumpang > koli x 32 kg.
// Kolom mengikuti sheet pemeriksaan surcharge.
type MdlMnfsmrSuspct struct {
	Cpnkey string `json:"cpnkey" bson:"cpnkey"` // kunci kupon: tiket/kupon (lihat CouponKey)
	Tktnvc string `json:"tktnvc,omitempty" bson:"tktnvc,omitempty"`
	Cpnbvc int32  `json:"cpnbvc,omitempty" bson:"cpnbvc,omitempty"`
	Clssvc string `json:"clssvc,omitempty" bson:"clssvc,omitempty"`
	Pnrcde string `json:"pnrcde,omitempty" bson:"pnrcde,omitempty"`
	Pnritl string `json:"pnritl,omitempty" bson:"pnritl,omitempty"`
	Nmelst string `json:"nmelst,omitempty" bson:"nmelst,omitempty"`
	Nmefst string `json:"nmefst,omitempty" bson:"nmefst,omitempty"`
	Groupc string `json:"groupc,omitempty" bson:"groupc,omitempty"`
	Totpax int32  `json:"totpax,omitempty" bson:"totpax,omitempty"`
	Seatpx string `json:"seatpx,omitempty" bson:"seatpx,omitempty"`
	Arrivl string `json:"arrivl,omitempty" bson:"arrivl,omitempty"`
	Qtotbt int32  `json:"qtotbt,omitempty" bson:"qtotbt,omitempty"` // koli total (PCS)
	Wtotbt int32  `json:"wtotbt,omitempty" bson:"wtotbt,omitempty"` // berat total (WEIGHT)
	Qntybt int32  `json:"qntybt,omitempty" bson:"qntybt,omitempty"` // koli penumpang (aturan)
	Wghtbt int32  `json:"wghtbt,omitempty" bson:"wghtbt,omitempty"` // berat penumpang (aturan)
	Timeis int64  `json:"timeis,omitempty" bson:"timeis,omitempty"` // tiket diterbitkan (DOI)
}

type MdlMnfsmrDtbase struct {
	// Kunci flight (nama & isi sama dengan psglst_psgsmr / psgdtl)
	Prmkey string `json:"prmkey" bson:"prmkey"`
	Airlfl string `json:"airlfl,omitempty" bson:"airlfl,omitempty"`
	Airtyp string `json:"airtyp,omitempty" bson:"airtyp,omitempty"`
	Depart string `json:"depart,omitempty" bson:"depart,omitempty"`
	Flnbfl string `json:"flnbfl,omitempty" bson:"flnbfl,omitempty"`
	Ndayfl string `json:"ndayfl,omitempty" bson:"ndayfl,omitempty"`
	Datefl int32  `json:"datefl,omitempty" bson:"datefl,omitempty"`
	Mnthfl int32  `json:"mnthfl,omitempty" bson:"mnthfl,omitempty"`
	Timefl int64  `json:"timefl,omitempty" bson:"timefl,omitempty"`
	Provnc string `json:"provnc,omitempty" bson:"provnc,omitempty"`
	Routfl string `json:"routfl,omitempty" bson:"routfl,omitempty"`
	Seatcn string `json:"seatcn,omitempty" bson:"seatcn,omitempty"`

	// Penumpang. Semua kasus di bawah dihitung dari penumpang flown
	// (isitfl=F), kecuali Data check (semua baris).
	Totpsg int64 `json:"totpsg,omitempty" bson:"totpsg,omitempty"` // semua baris
	Totfln int64 `json:"totfln,omitempty" bson:"totfln,omitempty"` // flown
	Totnfl int64 `json:"totnfl,omitempty" bson:"totnfl,omitempty"` // tidak flown
	Bookdc int64 `json:"bookdc,omitempty" bson:"bookdc,omitempty"` // booked bisnis (C)
	Bookdy int64 `json:"bookdy,omitempty" bson:"bookdy,omitempty"` // booked ekonomi (Y)

	// Infant (isitif=INF)
	Totinf int64             `json:"totinf,omitempty" bson:"totinf,omitempty"`
	Infage int64             `json:"infage,omitempty" bson:"infage,omitempty"` // umur >= 2 saat terbang
	Infntk int64             `json:"infntk,omitempty" bson:"infntk,omitempty"` // tanpa tiket infant
	Infflg int64             `json:"infflg,omitempty" bson:"infflg,omitempty"` // infant yang perlu dicek
	Infstt []MdlMnfsmrKeycnt `json:"infstt,omitempty" bson:"infstt,omitempty"` // status tiket infant

	// Paper ticket (codels berisi TKT)
	Totppr int64             `json:"totppr,omitempty" bson:"totppr,omitempty"`
	Pprofc []MdlMnfsmrKeycnt `json:"pprofc,omitempty" bson:"pprofc,omitempty"` // kantor penerbit
	Pptagt []MdlMnfsmrKeycnt `json:"pptagt,omitempty" bson:"pptagt,omitempty"` // agen penerbit

	// Bagasi per PNR (total bagasi lama diulang di tiap penumpang PNR)
	Totbpn int64   `json:"totbpn,omitempty" bson:"totbpn,omitempty"` // PNR dengan bagasi
	Bagpax int64   `json:"bagpax,omitempty" bson:"bagpax,omitempty"` // penumpang di PNR tsb
	Totbqt int64   `json:"totbqt,omitempty" bson:"totbqt,omitempty"` // koli
	Totbwt float64 `json:"totbwt,omitempty" bson:"totbwt,omitempty"` // berat
	Totfwt float64 `json:"totfwt,omitempty" bson:"totfwt,omitempty"` // jatah gratis
	Totpwt float64 `json:"totpwt,omitempty" bson:"totpwt,omitempty"` // bagasi dibayar
	Excpnr int64   `json:"excpnr,omitempty" bson:"excpnr,omitempty"` // PNR di atas jatah gratis
	Excwgt float64 `json:"excwgt,omitempty" bson:"excwgt,omitempty"` // kg di atas jatah gratis
	Unppnr int64   `json:"unppnr,omitempty" bson:"unppnr,omitempty"` // PNR lebih, belum bayar
	Unpwgt float64 `json:"unpwgt,omitempty" bson:"unpwgt,omitempty"` // kg lebih, belum bayar
	Totebt int64   `json:"totebt,omitempty" bson:"totebt,omitempty"` // EMD bagasi (gpcdae=BG)
	Ebtwgt float64 `json:"ebtwgt,omitempty" bson:"ebtwgt,omitempty"` // kg EBT
	// Suspect: berat bagasi penumpang > koli x 32 kg (per kupon, urut PNR)
	Totsus int64             `json:"totsus,omitempty" bson:"totsus,omitempty"`
	Suslst []MdlMnfsmrSuspct `json:"suslst,omitempty" bson:"suslst,omitempty"`

	// Wheelchair (isitwc=WCHR)
	Totwch int64             `json:"totwch,omitempty" bson:"totwch,omitempty"`
	Wcharv []MdlMnfsmrKeycnt `json:"wcharv,omitempty" bson:"wcharv,omitempty"` // per tujuan

	// Irregularity (isitir=IR)
	Totirr int64             `json:"totirr,omitempty" bson:"totirr,omitempty"`
	Codeir []MdlMnfsmrKeycnt `json:"codeir,omitempty" bson:"codeir,omitempty"`

	// Staff / non-revenue (isitnr)
	Totstf int64 `json:"totstf,omitempty" bson:"totstf,omitempty"`
	Totnrv int64 `json:"totnrv,omitempty" bson:"totnrv,omitempty"`

	// Data check (mnfest=NOT CLEAR, semua baris)
	Totntc int64             `json:"totntc,omitempty" bson:"totntc,omitempty"`
	Notrsn []MdlMnfsmrKeycnt `json:"notrsn,omitempty" bson:"notrsn,omitempty"` // alasan (noterr)

	// Ticket (kupon VCR)
	Vcrnil int64             `json:"vcrnil,omitempty" bson:"vcrnil,omitempty"` // flown tanpa tiket
	Vcrunu int64             `json:"vcrunu,omitempty" bson:"vcrunu,omitempty"` // flown, kupon bukan USED
	Totinv int64             `json:"totinv,omitempty" bson:"totinv,omitempty"` // isitiv=INVL
	Totexc int64             `json:"totexc,omitempty" bson:"totexc,omitempty"` // isitiv=EXCH
	Tottrx int64             `json:"tottrx,omitempty" bson:"tottrx,omitempty"` // transit (isittx=TX)
	Vcrstt []MdlMnfsmrKeycnt `json:"vcrstt,omitempty" bson:"vcrstt,omitempty"` // status kupon

	// Seat assignment (aturan sama dengan kolom status_sa di detail)
	Sasclr int64             `json:"sasclr,omitempty" bson:"sasclr,omitempty"`
	Sasunc int64             `json:"sasunc,omitempty" bson:"sasunc,omitempty"`
	Sasnte []MdlMnfsmrKeycnt `json:"sasnte,omitempty" bson:"sasnte,omitempty"`

	// Jeddah (routvf berisi JED)
	Totjed int64             `json:"totjed,omitempty" bson:"totjed,omitempty"`
	Jedntr int64             `json:"jedntr,omitempty" bson:"jedntr,omitempty"` // tanpa tour code
	Jedinf int64             `json:"jedinf,omitempty" bson:"jedinf,omitempty"`
	Jedtur []MdlMnfsmrKeycnt `json:"jedtur,omitempty" bson:"jedtur,omitempty"`

	// Proses
	Srcrow int64 `json:"srcrow,omitempty" bson:"srcrow,omitempty"` // baris psgdtl yang dibaca
	Updtme int64 `json:"updtme,omitempty" bson:"updtme,omitempty"` // YYMMDDHHmm rebuild
}

// mnfest_mnflog: satu dokumen per tanggal yang summary-nya sudah dibangun
type MdlMnfsmrLogdte struct {
	Datefl int32  `json:"datefl" bson:"datefl"`
	Totflt int64  `json:"totflt" bson:"totflt"` // flight di summary tanggal itu
	Srcrow int64  `json:"srcrow" bson:"srcrow"` // baris psgdtl tanggal itu
	Updtme int64  `json:"updtme" bson:"updtme"`
	Updtby string `json:"updtby" bson:"updtby"`
	// Angka tidak wajar tanggal ini sudah diperiksa (fncApndix.OutlierClean)
	Olrchk bool `json:"olrchk" bson:"olrchk"`
}
