package main

import (
	handlerFlight "backend/main/flight_data/handlers"
	handlerMaster "backend/main/master/handlers"
	handlerProcess "backend/main/process/handlers"
	fncMnfsmr "backend/main/process/mnfsmr/function"
	handleUser "backend/main/user/handlers"
	utlUsrconf "backend/main/user/utils"
	handlerPublic "backend/public/handlers"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {

	// Initial env file
	if err := godotenv.Load(); err != nil {
		fmt.Println("Info: file .env tidak ditemukan, pakai env var sistem")
	}
	handlerPublic.GetAllenv()
	handlerPublic.ConnectDB()

	// Mode perintah: backend.exe mnfsmr -from YYMMDD -to YYMMDD
	// = bangun summary manifest (backfill), lalu keluar tanpa start server.
	if len(os.Args) > 1 && os.Args[1] == "mnfsmr" {
		runMnfsmr(os.Args[2:])
		return
	}
	go handlerFlight.EnsureCargoIndexes() // koleksi baru, tidak menunda start server
	go handlerPublic.EnsureLogIndexes()
	go handlerFlight.EnsureManifestIndexes() // index kasus manifest di psglst_psgdtl
	go handlerMaster.EnsureIndexes()         // index prmkey psglst_psgsmr (sinkron Join Flight)
	handlerProcess.Setup()
	r := gin.Default()
	vOne := r.Group("/icda/v1")
	vOne.Use(handlerPublic.InternalOnly())

	// User handler management (permit format icda_7)
	const (
		pmtAccountView = "PMT:USER:ACCOUNT:DATA:VIEW"
		pmtRoleView    = "PMT:USER:ROLE:DATA:VIEW"
		pmtFormatView  = "PMT:USER:FORMAT:DATA:VIEW"
		pmtPermitView  = "PMT:USER:PERMIT:DATA:VIEW"
		pmtLogView     = "PMT:USER:LOG:DATA:VIEW"
	)
	// Activity log (user_log): audit dipasang sebelum cek permit supaya
	// akses yang ditolak ikut tercatat. Request pendukung (options, key,
	// summary, info, refresh) tidak dicatat.
	audit := handlerPublic.Audit
	user := vOne.Group("/user")
	user.POST("/login", utlUsrconf.RateLimitLogin(), handleUser.Login)
	user.POST("/refresh", handleUser.Refresh)
	user.Use(handlerPublic.JWTAuth())
	{
		user.GET("/info", handleUser.Info)
		// Ganti password sendiri. Satu-satunya route untuk token akun passive
		// (lihat handlerPublic.PasswordPath).
		user.POST("/password", audit("PASSWORD", "USER", "ACCOUNT", "DATA"), utlUsrconf.RateLimitLogin(), handleUser.ChangePassword)
		// Ringkasan kartu KPI: tiap bagian dicek permit view-nya di handler
		user.GET("/summary", handlerPublic.RequireAnyPermit(pmtAccountView, pmtRoleView, pmtFormatView, pmtPermitView, pmtLogView), handleUser.Summary)
		user.GET("/accounts", audit("VIEW", "USER", "ACCOUNT", "DATA"), handlerPublic.RequirePermit(pmtAccountView), handleUser.Accounts)
		user.GET("/roles", audit("VIEW", "USER", "ROLE", "DATA"), handlerPublic.RequirePermit(pmtRoleView), handleUser.Roles)
		user.GET("/formats", audit("VIEW", "USER", "FORMAT", "DATA"), handlerPublic.RequirePermit(pmtFormatView), handleUser.Formats)
		user.GET("/permits", audit("VIEW", "USER", "PERMIT", "DATA"), handlerPublic.RequirePermit(pmtPermitView), handleUser.Permits)
		user.GET("/logs", audit("VIEW", "USER", "LOG", "DATA"), handlerPublic.RequirePermit(pmtLogView), handleUser.Logs)
		// Daftar key dipakai sebagai pilihan di form, jadi cukup punya akses
		// lihat data tsb atau akses membuat/mengubah data yang memakainya.
		user.GET("/keyroles", handlerPublic.RequireAnyPermit(pmtRoleView,
			"PMT:USER:ACCOUNT:DATA:CREATE", "PMT:USER:ACCOUNT:DATA:UPDATE"), handleUser.KeyRoles)
		user.GET("/keyformats", handlerPublic.RequireAnyPermit(pmtFormatView,
			"PMT:USER:ROLE:DATA:CREATE", "PMT:USER:ROLE:DATA:UPDATE"), handleUser.KeyFormats)
		user.GET("/keypermits", handlerPublic.RequireAnyPermit(pmtPermitView,
			"PMT:USER:ROLE:DATA:CREATE", "PMT:USER:ROLE:DATA:UPDATE"), handleUser.KeyPermits)
		user.GET("/menus", handlerPublic.RequireAnyPermit(pmtPermitView, pmtFormatView), handleUser.Menus)
		user.POST("/create/:db", audit("CREATE", "USER", ":db", "DATA"), handlerPublic.RequirePermitParam("PMT:USER:%s:DATA:CREATE", "db"), handleUser.Create)
		user.PATCH("/update/:db", audit("UPDATE", "USER", ":db", "DATA"), handlerPublic.RequirePermitParam("PMT:USER:%s:DATA:UPDATE", "db"), handleUser.Update)
		user.GET("/download/:db", audit("DOWNLOAD", "USER", ":db", "DATA"), handlerPublic.RequirePermitParam("PMT:USER:%s:DATA:DOWNLOAD", "db"), handleUser.Download)
	}

	// Flight data: sub REVENUE (+ detail penumpang REVENUE/MANIFEST)
	flight := vOne.Group("/flight")
	flight.Use(handlerPublic.JWTAuth())
	{
		// Revenue (spesifikasi docs/flight): filter options, insight 1 hari, aggregates
		pmtRevInsight := "PMT:FLIGHT:REVENUE:INSIGHT:VIEW"
		pmtRevAggregates := "PMT:FLIGHT:REVENUE:AGGREGATES:VIEW"
		flight.GET("/revenue-options", handlerPublic.RequireAnyPermit(pmtRevInsight, pmtRevAggregates), handlerFlight.RevenueOptions)
		flight.GET("/revenue-insight", audit("VIEW", "FLIGHT", "REVENUE", "INSIGHT"), handlerPublic.RequirePermit(pmtRevInsight), handlerFlight.RevenueInsight)
		flight.GET("/revenue-trend", handlerPublic.RequirePermit(pmtRevInsight), handlerFlight.RevenueTrend)
		flight.GET("/revenue-aggregates", audit("VIEW", "FLIGHT", "REVENUE", "AGGREGATES"), handlerPublic.RequirePermit(pmtRevAggregates), handlerFlight.RevenueAggregates)
		flight.GET("/revenue-aggregates/download", audit("DOWNLOAD", "FLIGHT", "REVENUE", "AGGREGATES"), handlerPublic.RequirePermit("PMT:FLIGHT:REVENUE:AGGREGATES:DOWNLOAD"), handlerFlight.RevenueAggregatesDownload)
		// Detail penumpang: sub (REVENUE/MANIFEST) dicek lagi per format di handler
		detailView := handlerPublic.RequireAnyPermit("PMT:FLIGHT:REVENUE:DETAIL:VIEW", "PMT:FLIGHT:MANIFEST:DETAIL:VIEW")
		flight.GET("/detail-formats", detailView, handlerFlight.DetailFormats)
		flight.GET("/detail-format-counts", detailView, handlerFlight.DetailFormatCounts)
		// Sub log (REVENUE/MANIFEST) diisi handler dari format yang dipakai
		flight.GET("/details", audit("VIEW", "FLIGHT", "", "DETAIL"), detailView, handlerFlight.Details)
		// Download: permit per sub format (REVENUE/MANIFEST) dicek lagi di handler
		// Upload perbaikan format Revenue Error / Manifest Error (permit UPLOAD dicek handler)
		// Data issues untuk penanggung jawab error (divisi dicek handler)
		flight.GET("/issues/summary", handlerFlight.IssueSummary)
		flight.POST("/issues/run", audit("CREATE", "PROCESS", "PSGLST", "DATA"), handlerFlight.IssueRun)
		// Perbaikan beberapa error sekaligus: retry / flight hour Sabre / cek database / ignore
		flight.POST("/issues/fix", audit("CREATE", "PROCESS", "PSGLST", "DATA"), handlerFlight.IssueFix)
		flight.POST("/details/upload", audit("UPDATE", "FLIGHT", "", "DETAIL"), handlerFlight.DetailsUpload)
		flight.GET("/details/download", audit("DOWNLOAD", "FLIGHT", "", "DETAIL"), handlerPublic.RequireAnyPermit("PMT:FLIGHT:REVENUE:DETAIL:DOWNLOAD", "PMT:FLIGHT:MANIFEST:DETAIL:DOWNLOAD"), handlerFlight.DetailsDownload)
		// Manifest: insight per kasus (docs/flight/07-manifest-cases.md). Tab
		// ditentukan format manifest role; akses = boleh lihat detail manifest.
		pmtManifestView := handlerPublic.RequirePermit("PMT:FLIGHT:MANIFEST:DETAIL:VIEW")
		flight.GET("/manifest-options", pmtManifestView, handlerFlight.ManifestOptions)
		flight.GET("/manifest-tab-counts", pmtManifestView, handlerFlight.ManifestTabCounts)
		flight.GET("/manifest-insight", audit("VIEW", "FLIGHT", "MANIFEST", "INSIGHT"), pmtManifestView, handlerFlight.ManifestInsight)
		// Penumpang satu flight untuk kasus tab (klik baris daftar kasus)
		flight.GET("/manifest-flight", audit("VIEW", "FLIGHT", "MANIFEST", "DETAIL"), pmtManifestView, handlerFlight.ManifestFlight)
		flight.GET("/manifest-cases/download", audit("DOWNLOAD", "FLIGHT", "MANIFEST", "INSIGHT"),
			handlerPublic.RequirePermit("PMT:FLIGHT:MANIFEST:DETAIL:DOWNLOAD"), handlerFlight.ManifestCasesDownload)
		// Pemeriksaan kasus per kupon (tab Surcharge, kasus Suspect,
		// docs/flight/09-manifest-check.md). REVIEW = admin manifest, SUBMIT =
		// staff station. Akses per station dicek di handler.
		pmtCheckReview := handlerPublic.RequirePermit(handlerFlight.PmtCheckReview)
		pmtCheckAny := handlerPublic.RequireAnyPermit(handlerFlight.PmtCheckReview, handlerFlight.PmtCheckSubmit)
		flight.GET("/manifest-check/cases", audit("VIEW", "FLIGHT", "MANIFEST", "CHECK"), pmtCheckAny, handlerFlight.ManifestCheckCases)
		flight.GET("/manifest-check/case", pmtCheckAny, handlerFlight.ManifestCheckCase)
		flight.GET("/manifest-check/file/:id", audit("DOWNLOAD", "FLIGHT", "MANIFEST", "CHECK"), pmtCheckAny, handlerFlight.ManifestCheckFile)
		flight.POST("/manifest-check/submit", audit("UPDATE", "FLIGHT", "MANIFEST", "CHECK"),
			handlerPublic.RequirePermit(handlerFlight.PmtCheckSubmit), handlerFlight.ManifestCheckSubmit)
		flight.POST("/manifest-check/file-delete", audit("DELETE", "FLIGHT", "MANIFEST", "CHECK"), pmtCheckAny, handlerFlight.ManifestCheckFileDelete)
		flight.POST("/manifest-check", audit("UPDATE", "FLIGHT", "MANIFEST", "CHECK"), pmtCheckReview, handlerFlight.ManifestCheckSave)
		flight.GET("/manifest-check/template", audit("DOWNLOAD", "FLIGHT", "MANIFEST", "CHECK"), pmtCheckReview, handlerFlight.ManifestCheckTemplate)
		flight.POST("/manifest-check/upload", audit("UPDATE", "FLIGHT", "MANIFEST", "CHECK"), pmtCheckReview, handlerFlight.ManifestCheckUpload)
		// Cargo (halaman sendiri, docs/flight/06-cargo.md). Kargo juga tetap
		// tampil sebagai referensi di revenue insight & aggregates.
		pmtCargoInsight := "PMT:FLIGHT:CARGO:INSIGHT:VIEW"
		pmtCargoAggregates := "PMT:FLIGHT:CARGO:AGGREGATES:VIEW"
		flight.GET("/cargo-options", handlerPublic.RequireAnyPermit(pmtCargoInsight, pmtCargoAggregates), handlerFlight.CargoOptions)
		flight.GET("/cargo-insight", audit("VIEW", "FLIGHT", "CARGO", "INSIGHT"), handlerPublic.RequirePermit(pmtCargoInsight), handlerFlight.CargoInsight)
		flight.GET("/cargo-trend", handlerPublic.RequirePermit(pmtCargoInsight), handlerFlight.CargoTrend)
		flight.GET("/cargo-aggregates", audit("VIEW", "FLIGHT", "CARGO", "AGGREGATES"), handlerPublic.RequirePermit(pmtCargoAggregates), handlerFlight.CargoAggregates)
		flight.GET("/cargo-aggregates/download", audit("DOWNLOAD", "FLIGHT", "CARGO", "AGGREGATES"), handlerPublic.RequirePermit("PMT:FLIGHT:CARGO:AGGREGATES:DOWNLOAD"), handlerFlight.CargoAggregatesDownload)
	}

	// Master data (collection apndix_* lama). Sub dicek dari URL,
	// daftar tabel difilter per permit di handler.
	master := vOne.Group("/master")
	master.Use(handlerPublic.JWTAuth())
	{
		master.GET("/tables", handlerMaster.Tables)
		master.GET("/data/:sub", audit("VIEW", "MASTER", ":sub", "DATA"), handlerPublic.RequirePermitParam("PMT:MASTER:%s:DATA:VIEW", "sub"), handlerMaster.Data)
		master.GET("/missing/:sub", handlerPublic.RequirePermitParam("PMT:MASTER:%s:DATA:VIEW", "sub"), handlerMaster.Missing)
		master.POST("/create/:sub", audit("CREATE", "MASTER", ":sub", "DATA"), handlerPublic.RequirePermitParam("PMT:MASTER:%s:DATA:CREATE", "sub"), handlerMaster.Create)
		master.PATCH("/update/:sub", audit("UPDATE", "MASTER", ":sub", "DATA"), handlerPublic.RequirePermitParam("PMT:MASTER:%s:DATA:UPDATE", "sub"), handlerMaster.Update)
		master.GET("/download/:sub", audit("DOWNLOAD", "MASTER", ":sub", "DATA"), handlerPublic.RequirePermitParam("PMT:MASTER:%s:DATA:DOWNLOAD", "sub"), handlerMaster.Download)
		// Upload CSV (Charter, Join Flight): permit CREATE di sini, UPDATE dicek handler
		master.GET("/template/:sub", handlerPublic.RequirePermitParam("PMT:MASTER:%s:DATA:CREATE", "sub"), handlerMaster.Template)
		// Hapus record (Charter, Join Flight): permit UPDATE, data penumpang dikembalikan dulu
		master.POST("/delete/:sub", audit("DELETE", "MASTER", ":sub", "DATA"), handlerPublic.RequirePermitParam("PMT:MASTER:%s:DATA:UPDATE", "sub"), handlerMaster.Delete)
		master.POST("/upload/:sub", audit("CREATE", "MASTER", ":sub", "DATA"), handlerPublic.RequirePermitParam("PMT:MASTER:%s:DATA:CREATE", "sub"), handlerMaster.Upload)
	}

	// Proses batch (port dari web lama). Saat ini psglst saja.
	process := vOne.Group("/process")
	process.Use(handlerPublic.JWTAuth())
	{
		pmtPsglstView := "PMT:PROCESS:PSGLST:DATA:VIEW"
		pmtPsglstRun := "PMT:PROCESS:PSGLST:DATA:CREATE"
		process.GET("/psglst/config", handlerPublic.RequireAnyPermit(pmtPsglstView, pmtPsglstRun), handlerProcess.PsglstConfig)
		process.GET("/psglst/status", handlerPublic.RequireAnyPermit(pmtPsglstView, pmtPsglstRun), handlerProcess.PsglstStatus)
		process.GET("/psglst/errlog", audit("VIEW", "PROCESS", "PSGLST", "DATA"), handlerPublic.RequireAnyPermit(pmtPsglstView, pmtPsglstRun), handlerProcess.PsglstErrlog)
		process.GET("/psglst/errlog/download", audit("DOWNLOAD", "PROCESS", "PSGLST", "DATA"), handlerPublic.RequireAnyPermit(pmtPsglstView, pmtPsglstRun), handlerProcess.PsglstErrlogDownload)
		process.GET("/psglst/actlog", handlerPublic.RequireAnyPermit(pmtPsglstView, pmtPsglstRun), handlerProcess.PsglstActlog)
		process.POST("/psglst/run", audit("CREATE", "PROCESS", "PSGLST", "DATA"), handlerPublic.RequirePermit(pmtPsglstRun), handlerProcess.PsglstRun)
		// Summary manifest (mnfest_mnfsmr): status & rebuild manual
		process.GET("/mnfsmr/status", handlerPublic.RequireAnyPermit(pmtPsglstView, pmtPsglstRun), handlerProcess.MnfsmrStatus)
		process.POST("/mnfsmr/run", audit("CREATE", "PROCESS", "MNFSMR", "DATA"), handlerPublic.RequirePermit(pmtPsglstRun), handlerProcess.MnfsmrRun)
	}

	// Run server
	r.Run("0.0.0.0:" + handlerPublic.PortActive)
}

// runMnfsmr: backfill summary manifest dari command line
func runMnfsmr(args []string) {
	fs := flag.NewFlagSet("mnfsmr", flag.ExitOnError)
	from := fs.Int("from", 0, "tanggal awal YYMMDD, mis. 250101")
	to := fs.Int("to", 0, "tanggal akhir YYMMDD (default = from)")
	fs.Parse(args)
	if *from == 0 {
		fmt.Println("pakai: backend mnfsmr -from YYMMDD [-to YYMMDD]")
		os.Exit(2)
	}
	if *to == 0 {
		*to = *from
	}
	// Koneksi fungsi apndix: pemeriksaan angka tidak wajar sebelum summary
	handlerProcess.Setup()
	// Index prmkey wajib ada sebelum upsert (tanpa index = scan per flight)
	fncMnfsmr.EnsureIndexes()
	if err := fncMnfsmr.Backfill(int32(*from), int32(*to), "CLI"); err != nil {
		log.Fatalf("mnfsmr gagal: %v", err)
	}
	log.Printf("mnfsmr selesai")
}
