package main

import (
	handlerFlight "backend/main/flight_data/handlers"
	handlerMaster "backend/main/master/handlers"
	handleUser "backend/main/user/handlers"
	utlUsrconf "backend/main/user/utils"
	handlerPublic "backend/public/handlers"
	"fmt"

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
	go handlerFlight.EnsureCargoIndexes() // koleksi baru, tidak menunda start server
	r := gin.Default()
	vOne := r.Group("/icda/v1")
	vOne.Use(handlerPublic.InternalOnly())

	// User handler management (permit format icda_7)
	const (
		pmtAccountView = "PMT_USER_GET_ACCOUNT_DATA_VIEW"
		pmtRoleView    = "PMT_USER_GET_ROLE_DATA_VIEW"
		pmtFormatView  = "PMT_USER_GET_FORMAT_DATA_VIEW"
		pmtPermitView  = "PMT_USER_GET_PERMIT_DATA_VIEW"
	)
	user := vOne.Group("/user")
	user.POST("/login", utlUsrconf.RateLimitLogin(), handleUser.Login)
	user.POST("/refresh", handleUser.Refresh)
	user.Use(handlerPublic.JWTAuth())
	{
		user.GET("/info", handleUser.Info)
		user.GET("/accounts", handlerPublic.RequirePermit(pmtAccountView), handleUser.Accounts)
		user.GET("/roles", handlerPublic.RequirePermit(pmtRoleView), handleUser.Roles)
		user.GET("/formats", handlerPublic.RequirePermit(pmtFormatView), handleUser.Formats)
		user.GET("/permits", handlerPublic.RequirePermit(pmtPermitView), handleUser.Permits)
		// Daftar key dipakai sebagai pilihan di form, jadi cukup punya akses
		// lihat data tsb atau akses membuat/mengubah data yang memakainya.
		user.GET("/keyroles", handlerPublic.RequireAnyPermit(pmtRoleView,
			"PMT_USER_POST_ACCOUNT_DATA_CREATE", "PMT_USER_PATCH_ACCOUNT_DATA_UPDATE"), handleUser.KeyRoles)
		user.GET("/keyformats", handlerPublic.RequireAnyPermit(pmtFormatView,
			"PMT_USER_POST_ROLE_DATA_CREATE", "PMT_USER_PATCH_ROLE_DATA_UPDATE"), handleUser.KeyFormats)
		user.GET("/keypermits", handlerPublic.RequireAnyPermit(pmtPermitView,
			"PMT_USER_POST_ROLE_DATA_CREATE", "PMT_USER_PATCH_ROLE_DATA_UPDATE"), handleUser.KeyPermits)
		user.GET("/menus", handlerPublic.RequireAnyPermit(pmtPermitView, pmtFormatView), handleUser.Menus)
		user.POST("/create/:db", handlerPublic.RequirePermitParam("PMT_USER_POST_%s_DATA_CREATE", "db"), handleUser.Create)
		user.PATCH("/update/:db", handlerPublic.RequirePermitParam("PMT_USER_PATCH_%s_DATA_UPDATE", "db"), handleUser.Update)
		user.GET("/download/:db", handlerPublic.RequirePermitParam("PMT_USER_GET_%s_DATA_DOWNLOAD", "db"), handleUser.Download)
	}

	// User flight data (saat ini hanya sub REVENUE)
	flight := vOne.Group("/flight")
	flight.Use(handlerPublic.JWTAuth())
	{
		flight.GET("/initials", handlerPublic.RequireAnyPermit("PMT_FLIGHT_GET_REVENUE_INSIGHT_VIEW", "PMT_FLIGHT_GET_REVENUE_AGGREGATES_VIEW"), handlerFlight.Initials)
		flight.GET("/insight", handlerPublic.RequirePermit("PMT_FLIGHT_GET_REVENUE_INSIGHT_VIEW"), handlerFlight.Insight)
		// Report insight per flight number (kargo ikut kalau punya akses kargo)
		flight.GET("/report", handlerPublic.RequirePermit("PMT_FLIGHT_GET_REVENUE_INSIGHT_VIEW"), handlerFlight.Report)
		flight.GET("/report/download", handlerPublic.RequirePermit("PMT_FLIGHT_GET_REVENUE_AGGREGATES_DOWNLOAD"), handlerFlight.ReportDownload)
		flight.GET("/agregates", handlerPublic.RequirePermit("PMT_FLIGHT_GET_REVENUE_AGGREGATES_VIEW"), handlerFlight.Agregates)
		flight.GET("/agregates/download", handlerPublic.RequirePermit("PMT_FLIGHT_GET_REVENUE_AGGREGATES_DOWNLOAD"), handlerFlight.AgregatesDownload)
		// Detail penumpang: sub (REVENUE/MANIFEST) dicek lagi per format di handler
		detailView := handlerPublic.RequireAnyPermit("PMT_FLIGHT_GET_REVENUE_DETAIL_VIEW", "PMT_FLIGHT_GET_MANIFEST_DETAIL_VIEW")
		flight.GET("/detail-formats", detailView, handlerFlight.DetailFormats)
		flight.GET("/details", detailView, handlerFlight.Details)
		// Download: permit per sub format (REVENUE/MANIFEST) dicek lagi di handler
		flight.GET("/details/download", handlerPublic.RequireAnyPermit("PMT_FLIGHT_GET_REVENUE_DETAIL_DOWNLOAD", "PMT_FLIGHT_GET_MANIFEST_DETAIL_DOWNLOAD"), handlerFlight.DetailsDownload)

		// Sub CARGO (koleksi cargo_crgsmr)
		flight.GET("/cargo/initials", handlerPublic.RequireAnyPermit("PMT_FLIGHT_GET_CARGO_INSIGHT_VIEW", "PMT_FLIGHT_GET_CARGO_AGGREGATES_VIEW"), handlerFlight.CargoInitials)
		flight.GET("/cargo/insight", handlerPublic.RequirePermit("PMT_FLIGHT_GET_CARGO_INSIGHT_VIEW"), handlerFlight.CargoInsight)
		flight.GET("/cargo/agregates", handlerPublic.RequirePermit("PMT_FLIGHT_GET_CARGO_AGGREGATES_VIEW"), handlerFlight.CargoAgregates)
		flight.GET("/cargo/agregates/download", handlerPublic.RequirePermit("PMT_FLIGHT_GET_CARGO_AGGREGATES_DOWNLOAD"), handlerFlight.CargoAgregatesDownload)
	}

	// Master data (collection apndix_* lama). Sub dicek dari URL,
	// daftar tabel difilter per permit di handler.
	master := vOne.Group("/master")
	master.Use(handlerPublic.JWTAuth())
	{
		master.GET("/tables", handlerMaster.Tables)
		master.GET("/data/:sub", handlerPublic.RequirePermitParam("PMT_MASTER_GET_%s_DATA_VIEW", "sub"), handlerMaster.Data)
		master.POST("/create/:sub", handlerPublic.RequirePermitParam("PMT_MASTER_POST_%s_DATA_CREATE", "sub"), handlerMaster.Create)
		master.PATCH("/update/:sub", handlerPublic.RequirePermitParam("PMT_MASTER_PATCH_%s_DATA_UPDATE", "sub"), handlerMaster.Update)
		master.GET("/download/:sub", handlerPublic.RequirePermitParam("PMT_MASTER_GET_%s_DATA_DOWNLOAD", "sub"), handlerMaster.Download)
	}

	// Run server
	r.Run("0.0.0.0:" + handlerPublic.PortActive)
}
