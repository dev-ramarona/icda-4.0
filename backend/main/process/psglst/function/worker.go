package fncPsglst

import (
	fncApndix "backend/main/process/apndix/function"
	mdlApndix "backend/main/process/apndix/model"
	mdlPsglst "backend/main/process/psglst/model"
	fncSbrapi "backend/main/process/sbrapi/function"
	mdlSbrapi "backend/main/process/sbrapi/model"
	"fmt"
	"log"
	"math"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

// Running process psglst
func FncPsglstPrcessWorker(
	nowObjtkn mdlSbrapi.MdlSbrapiMsghdrParams,
	sycWgroup *sync.WaitGroup,
	jobFllist <-chan mdlApndix.MdlApndixFllistDtbase,
	mapClslvl map[string]mdlApndix.MdlApndixClsslvDtbase,
	slcHfbalv []mdlApndix.MdlApndixHfbalvDtbase,
	mapCostph map[string]int64, mapBlockt map[string]int32,
	sycDstrct, sycFlhour, sycFrbase, sycFrtaxs, sycErrlog, sycFlnbfl,
	sycChrter, sycCurrcv, sycPnrcde, sycMilege, sycProvnc,
	sycFljoin, sycAlltxs,
	idcFlhour, idcFrbase, idcFrtaxs, idcViehst, idcFlnbfl *sync.Map,
	strTimenw string, errErignr, errPrmkey *string, reqPrmkey string, prog *progress) {

	// Declare global variable
	defer sycWgroup.Done()
	var mgoFllist, mgoFlhour []mongo.WriteModel
	var mgoFrbase, mgoFrtaxs []mongo.WriteModel
	var mgoMilege, mgoFlnbfl []mongo.WriteModel
	var mgoPsgsmr, mgoPsgdtl []mongo.WriteModel
	var mgoProvnc, mgoCurrcv []mongo.WriteModel
	var mgoDstrct, mgoViehst []mongo.WriteModel

	// Get currency
	mapCurrcv := map[string]mdlApndix.MdlApndixCurrcvDtbase{}
	if getCurrcv, ist := sycCurrcv.Load("currcv"); ist {
		if mtcCurrcv, mtc := getCurrcv.(map[string]mdlApndix.MdlApndixCurrcvDtbase); mtc {
			mapCurrcv = mtcCurrcv
		}
	} else {
		var getCurrcv, err = fncSbrapi.FncSbrapiCurrcvMainob(nowObjtkn)
		if err == nil {
			mapCurrcv = getCurrcv
			sycCurrcv.Store("currcv", getCurrcv)
			for key, val := range getCurrcv {
				intTimenw, _ := strconv.Atoi(strTimenw[0:6])
				val.Datend = int32(intTimenw)
				mgoCurrcv = append(mgoCurrcv, mongo.NewUpdateOneModel().
					SetFilter(bson.M{"crcode": key}).
					SetUpdate(bson.M{"$set": val}).
					SetUpsert(true))
			}
		}
	}

	// iterate jobs
	cntdta := 0
	for slcFllist := range jobFllist {
		cntdta++

		// Satu flight dibungkus recover: panic di satu flight dulu mematikan
		// seluruh server (K-1); sekarang flight itu dilewati dan dicatat.
		func() {
			defer func() {
				if r := recover(); r != nil {
					log.Printf("psglst: panic flight %s%s %s %d: %v\n%s", slcFllist.Airlfl, slcFllist.Flnbfl,
						slcFllist.Routfl, slcFllist.Datefl, r, debug.Stack())
					prog.flightFailed(fmt.Sprintf("%s%s %s", slcFllist.Airlfl, slcFllist.Flnbfl, slcFllist.Routfl))
				}
			}()

			// prepare locals
			var nowStartm = time.Now()
			var intDatefl = slcFllist.Datefl
			var dbsFlnbfl, dbsDepart, dbsArrivl = slcFllist.Flnbfl, slcFllist.Depart, slcFllist.Arrivl
			var dbsRoutfl, dbsAirlfl = slcFllist.Routfl, slcFllist.Airlfl
			var objParams = mdlSbrapi.MdlSbrapiMsghdrApndix{
				Airlfl: dbsAirlfl, Datefl: intDatefl, Depart: dbsDepart,
				Arrivl: dbsArrivl, Flnbfl: dbsFlnbfl, Routfl: dbsRoutfl}

			// Conver String and int date
			rawNdayfl, _ := time.Parse("060102", strconv.Itoa(int(intDatefl)))
			strNdayfl := rawNdayfl.Format("Mon")
			objParams.Ndayfl = strNdayfl
			strMnthfl := rawNdayfl.Format("0601")
			intMnthfl, _ := strconv.Atoi(strMnthfl)
			objParams.Mnthfl = int32(intMnthfl)
			intDatenw, _ := strconv.Atoi(strTimenw[0:6])
			objParams.Dateup = int32(intDatenw)
			intTimenw, _ := strconv.Atoi(strTimenw)
			objParams.Timeup = int64(intTimenw)

			// Get vie history
			keyViehst := strconv.Itoa(int(intDatefl)) + dbsAirlfl + dbsFlnbfl
			if _, ist := idcViehst.Load(keyViehst); !ist {
				nowMgohst, err := fncSbrapi.FncSbrapiViehstMainob(nowObjtkn, objParams)
				if err == nil {
					mgoViehst = append(mgoViehst, nowMgohst...)
					idcViehst.Store(keyViehst, true)
				}
			}
			if len(mgoViehst) > 0 {
				fncApndix.FncApndixBulkdbBatchs(map[string]*[]mongo.WriteModel{
					"viehst_rwdata": &mgoViehst,
				}, 200)
			}

			// Get flight detail
			func() {
				err := fncSbrapi.FncSbrapiFldtilMainob(nowObjtkn, objParams, &slcFllist)
				if slcFllist.Flstat == "PDC" {
					FncPsglstErrlogManage(mdlPsglst.MdlPsglstErrlogDtbase{
						Erpart: "fldtil", Ersrce: "sbrapi", Erdvsn: "SLSRPT",
						Dateup: int32(intDatenw), Timeup: int64(intTimenw),
						Datefl: int32(intDatefl), Airlfl: dbsAirlfl,
						Flnbfl: dbsFlnbfl, Routfl: dbsRoutfl, Worker: 1,
					}, err != nil || slcFllist.Routmx == "", sycErrlog, errErignr, errPrmkey)
				}
			}()

			// Get flight hour
			keyFlhour := dbsAirlfl + dbsFlnbfl + dbsRoutfl
			nulFlhour, istFlhour := true, true
			if _, ist := idcFlhour.Load(keyFlhour); !ist {
				idcFlhour.Store(keyFlhour, true)
				rspFlhour, err := fncSbrapi.FncSbrapiFlhourMainob(nowObjtkn, sycFlhour, objParams)
				if err == nil && len(rspFlhour) > 0 {

					// Looping all flight hour
					for _, flhour := range rspFlhour {
						if flhour.Flhour == 0 {
							continue
						}

						// Push new data flight to database
						sycFlhour.Store(flhour.Prmkey, flhour)
						mgoFlhour = append(mgoFlhour, mongo.NewUpdateOneModel().
							SetFilter(bson.M{"prmkey": flhour.Prmkey}).
							SetUpdate(bson.M{"$set": flhour}).
							SetUpsert(true))

						// Push data flight hour if isset
						if flhour.Routfl[:3] == dbsDepart {
							slcFllist.Flhour = flhour.Flhour
							slcFllist.Floath = flhour.Floath
							nulFlhour = false
						}
					}
				}
			}

			// Get from syc flight hour if empty
			if nulFlhour {
				if getFlhour, ist := sycFlhour.Load(keyFlhour); ist {
					istFlhour = false

					// Get from SK first
					keyBlockt := dbsRoutfl + "-" + slcFllist.Plntyp
					if getBlockt, istBlockt := mapBlockt[keyBlockt]; istBlockt {
						fltBlockt := (float64(getBlockt) / 60)
						fltFlhour := math.Round(fltBlockt*100) / 100
						fltFloath := math.Round(fltBlockt*1e9) / 1e9
						slcFllist.Flhour = fltFlhour
						slcFllist.Floath = fltFloath
						nulFlhour = false
					} else if mtcFlhour, mtc := getFlhour.(mdlApndix.MdlApndixFlhourDtbase); mtc {
						slcFllist.Flhour = mtcFlhour.Flhour
						slcFllist.Floath = mtcFlhour.Floath
						if mtcFlhour.Flhour != 0 {
							nulFlhour = false
						}
					}
				}
			}

			// Push to appendix if null flhour
			if istFlhour {
				varFlhour := mdlApndix.MdlApndixFlhourDtbase{
					Prmkey: keyFlhour,
					Airlfl: dbsAirlfl,
					Routfl: dbsRoutfl,
					Flnbfl: dbsFlnbfl,
					Flhour: 0,
					Timefl: slcFllist.Timefl,
					Timerv: slcFllist.Timerv,
					Timeup: slcFllist.Timeup,
					Dateup: objParams.Dateup,
					Datend: objParams.Dateup,
					Airtyp: slcFllist.Airtyp,
					Airmls: 0,
					Hstory: "",
					Updtby: ""}
				sycFlhour.Store(keyFlhour, varFlhour)
				mgoFlhour = append(mgoFlhour, mongo.NewUpdateOneModel().
					SetFilter(bson.M{"prmkey": keyFlhour}).
					SetUpdate(bson.M{"$set": varFlhour}).SetUpsert(true))
			}

			// If doesn't get flight hour API
			if slcFllist.Flstat == "PDC" {
				FncPsglstErrlogManage(mdlPsglst.MdlPsglstErrlogDtbase{
					Erpart: "flhour", Ersrce: "sbrapi", Erdvsn: "SLSRPT",
					Dateup: int32(intDatenw), Timeup: int64(intTimenw),
					Datefl: int32(intDatefl), Airlfl: dbsAirlfl,
					Flnbfl: dbsFlnbfl, Routfl: dbsRoutfl, Worker: 1,
				}, nulFlhour, sycErrlog, errErignr, errPrmkey)

				// If flight hour different from blocktime flight hour API
				if !nulFlhour && dbsAirlfl != "OD" && dbsAirlfl != "SL" {
					keyBlockt := dbsRoutfl + "-" + slcFllist.Plntyp
					if getBlockt, istBlockt := mapBlockt[keyBlockt]; !istBlockt {
						FncPsglstErrlogManage(mdlPsglst.MdlPsglstErrlogDtbase{
							Erpart: "blockt", Ersrce: "dtbase", Erdvsn: "SLSRPT",
							Dateup: int32(intDatenw), Timeup: int64(intTimenw),
							Datefl: int32(intDatefl), Plntyp: slcFllist.Plntyp,
							Routfl: dbsRoutfl, Worker: 1,
						}, true, sycErrlog, errErignr, errPrmkey)
					} else {

						// Check if different block time and flight hour
						fltBlockt := (float64(getBlockt) / 60)
						fltBlockt = math.Round(fltBlockt*1e9) / 1e9

						fltFlhour := slcFllist.Floath
						mtcFlhour := math.Round(fltBlockt*100) != math.Round(fltFlhour*100)
						FncPsglstErrlogManage(mdlPsglst.MdlPsglstErrlogDtbase{
							Erpart: "blockc", Ersrce: "flhour", Erdvsn: "SLSRPT",
							Dateup: int32(intDatenw), Timeup: int64(intTimenw),
							Datefl: int32(intDatefl), Airlfl: dbsAirlfl, Blockt: fltBlockt,
							Flhour: fltFlhour,
							Flnbfl: dbsFlnbfl, Routfl: dbsRoutfl, Worker: 1,
						}, mtcFlhour, sycErrlog, errErignr, errPrmkey)

						// Update clear
						FncPsglstErrlogManage(mdlPsglst.MdlPsglstErrlogDtbase{
							Erpart: "blockt", Ersrce: "dtbase", Erdvsn: "SLSRPT",
							Dateup: int32(intDatenw), Timeup: int64(intTimenw),
							Datefl: int32(intDatefl), Plntyp: slcFllist.Plntyp,
							Routfl: dbsRoutfl, Worker: 1,
						}, false, sycErrlog, errErignr, errPrmkey)

					}
				}
			}

			// Get fare component
			func() {

				// Make combination all route
				slcRoutfl := []string{dbsRoutfl}
				slcRoutmx := strings.Split(slcFllist.Routmx, "-")
				lenRoutmx := len(slcRoutmx)
				for i := 0; i < lenRoutmx-1; i++ {
					for e := i + 1; e < lenRoutmx; e++ {
						mowRoutfl := slcRoutmx[i] + "-" + slcRoutmx[e]
						if !slices.Contains(slcRoutfl, mowRoutfl) {
							slcRoutfl = append(slcRoutfl, mowRoutfl)
						}
					}
				}

				// Looping all route combination
				for _, routfl := range slcRoutfl {
					keyFrball := dbsAirlfl + routfl
					nowObjprm := objParams
					nowObjprm.Depart = routfl[:3]
					nowObjprm.Arrivl = routfl[4:]
					nowObjprm.Routfl = routfl

					// Get farebase
					if _, ist := idcFrbase.Load(keyFrball); !ist {
						nowmgo, err := fncSbrapi.FncSbrapiFrbaseMainob(nowObjtkn, nowObjprm, sycFrbase, mapClslvl)
						if err == nil {
							mgoFrbase = append(mgoFrbase, nowmgo...)
							idcFrbase.Store(keyFrball, true)
						}
					}

					// Get faretaxes
					if _, ist := idcFrtaxs.Load(keyFrball); !ist {

						// Declare looping economy and bisnis
						// Key daftar pajak = airline+rute+kabin (Y/C); dulu dihapus tanpa
						// kabin sehingga tidak pernah cocok dan semua rute di-refresh ulang
						sycAlltxs.Delete(keyFrball + "Y")
						sycAlltxs.Delete(keyFrball + "C")
						slcClscbn := []string{"Y"}
						if slcFllist.Autrzc != 0 {
							slcClscbn = []string{"Y", "C"}
						}
						for _, clscbn := range slcClscbn {
							nowmgo, err := fncSbrapi.FncSbrapiFrtaxsMainob(nowObjtkn, nowObjprm, sycFrtaxs, clscbn)
							if err == nil {
								mgoFrtaxs = append(mgoFrtaxs, nowmgo...)
								idcFrtaxs.Store(keyFrball, true)
							}
						}
					}
				}
			}()

			// Check data offload and Update psgdtl
			if reqPrmkey == fmt.Sprintf("fllist%v%v%v%v", dbsAirlfl, dbsFlnbfl, dbsRoutfl, intDatefl) {
				updPsgdtl := []mongo.WriteModel{
					mongo.NewUpdateManyModel().
						SetFilter(bson.M{
							"flnbfl": dbsFlnbfl,
							"depart": dbsDepart,
							"datefl": intDatefl,
							"airlfl": dbsAirlfl}).
						SetUpdate(bson.M{"$set": bson.M{"isitof": "OFL"}})}
				fncApndix.FncApndixBulkdbBatchs(map[string]*[]mongo.WriteModel{
					"psglst_psgdtl": &updPsgdtl}, 0)
			}

			// Push final flight list
			mgoFllist = append(mgoFllist, mongo.NewUpdateOneModel().
				SetFilter(bson.M{"prmkey": slcFllist.Prmkey}).
				SetUpdate(bson.M{"$set": slcFllist}).
				SetUpsert(true))
			FncPsglstErrlogManage(mdlPsglst.MdlPsglstErrlogDtbase{
				Erpart: "fllist", Ersrce: "sbrapi", Erdvsn: "MNFEST",
				Dateup: int32(intDatenw), Timeup: int64(intTimenw),
				Datefl: int32(intDatefl), Airlfl: dbsAirlfl, Worker: 1,
				Depart: dbsDepart, Flnbfl: dbsFlnbfl, Routfl: dbsRoutfl, Flstat: slcFllist.Flstat,
			}, slcFllist.Flstat != "PDC" && slcFllist.Flstat != "CANCEL", sycErrlog, errErignr, errPrmkey)

			// Push final flightnumber
			var prmkey = dbsAirlfl + dbsFlnbfl
			if _, ist := idcFlnbfl.Load(prmkey); !ist {
				tmpFlnbfl := fncApndix.FncApndixFlnbflPrcess(sycFlnbfl, objParams, prmkey, slcFllist.Routmx)
				mgoFlnbfl = append(mgoFlnbfl, tmpFlnbfl...)
				idcFlnbfl.Store(prmkey, true)
			}

			// Get passangger list
			rspPsglst, err := fncSbrapi.FncSbrapiPsglstMainob(nowObjtkn, objParams, mapCurrcv, slcFllist, mapClslvl, reqPrmkey)
			FncPsglstErrlogManage(mdlPsglst.MdlPsglstErrlogDtbase{
				Erpart: "psglst", Ersrce: "dtbase", Erdvsn: "MNFEST",
				Dateup: int32(intDatenw), Timeup: int64(intTimenw),
				Datefl: int32(intDatefl), Airlfl: dbsAirlfl, Flstat: slcFllist.Flstat,
				Flnbfl: dbsFlnbfl, Routfl: dbsRoutfl, Worker: 1,
			}, err != nil || (len(rspPsglst) == 0 && slcFllist.Flstat == "PDC"), sycErrlog, errErignr, errPrmkey)
			tmpPsgdtl, tmpPsgsmr, tmpFrbase, tmpFrtaxs, tmpFlhour, tmpMilege, tmpProvnc, tmpDstrct :=
				FncPsglstPsglstPrcess(rspPsglst, slcFllist,
					nowObjtkn, objParams,
					sycPnrcde, sycChrter, sycFrbase, sycFrtaxs, sycFlhour,
					sycMilege, sycErrlog, sycProvnc, sycFljoin, sycDstrct, sycAlltxs,
					idcFrbase, idcFrtaxs,
					slcHfbalv, mapCostph,
					mapCurrcv, mapClslvl, errErignr, errPrmkey)
			mgoPsgsmr = append(mgoPsgsmr, tmpPsgsmr...)
			mgoPsgdtl = append(mgoPsgdtl, tmpPsgdtl...)
			mgoMilege = append(mgoMilege, tmpMilege...)
			mgoFlhour = append(mgoFlhour, tmpFlhour...)
			mgoFrbase = append(mgoFrbase, tmpFrbase...)
			mgoFrtaxs = append(mgoFrtaxs, tmpFrtaxs...)
			mgoProvnc = append(mgoProvnc, tmpProvnc...)
			mgoDstrct = append(mgoDstrct, tmpDstrct...)
			fncApndix.FncApndixBulkdbBatchs(map[string]*[]mongo.WriteModel{
				"psglst_psgsmr": &mgoPsgsmr,
				"psglst_psgdtl": &mgoPsgdtl,
				"apndix_milege": &mgoMilege,
				"apndix_flhour": &mgoFlhour,
				"apndix_frbase": &mgoFrbase,
				"apndix_frtaxs": &mgoFrtaxs,
				"apndix_provnc": &mgoProvnc,
			}, 200)

			// Indicator end process
			nowEnddtm := time.Now()
			nowDifftm := nowEnddtm.Sub(nowStartm)
			fmtDifftm := fmt.Sprintf("%02d:%02d:%02d", int(nowDifftm.Hours()),
				int(nowDifftm.Minutes())%60, int(nowDifftm.Seconds())%60)
			fmt.Println("End", slcFllist.Depart+slcFllist.Airlfl+slcFllist.Flnbfl, cntdta, "-",
				dbsAirlfl, dbsFlnbfl, intDatefl, dbsRoutfl, fmtDifftm)

			// Percentage all done data progress
			prog.flightDone()
		}()
	}

	// Push if ist data
	fncApndix.FncApndixBulkdbBatchs(map[string]*[]mongo.WriteModel{
		"apndix_currcv": &mgoCurrcv,
		"apndix_fllist": &mgoFllist,
		"apndix_flnbls": &mgoFlnbfl,
		"psglst_psgsmr": &mgoPsgsmr,
		"psglst_psgdtl": &mgoPsgdtl,
		"apndix_milege": &mgoMilege,
		"apndix_flhour": &mgoFlhour,
		"apndix_frbase": &mgoFrbase,
		"apndix_frtaxs": &mgoFrtaxs,
		"apndix_provnc": &mgoProvnc,
		"apndix_dstrct": &mgoDstrct,
		"viehst_rwdata": &mgoViehst,
	}, 0)
}
