package fncPsglst

import (
	fncApndix "backend/main/process/apndix/function"
	mdlApndix "backend/main/process/apndix/model"
	mdlPsglst "backend/main/process/psglst/model"
	fncSbrapi "backend/main/process/sbrapi/function"
	mdlSbrapi "backend/main/process/sbrapi/model"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func FncPsglstPsglstPrcess(rspPsglst []mdlPsglst.MdlPsglstPsgdtlDtbase, fllist mdlApndix.MdlApndixFllistDtbase,
	nowObjtkn mdlSbrapi.MdlSbrapiMsghdrParams, objParams mdlSbrapi.MdlSbrapiMsghdrApndix,
	sycPnrcde, sycChrter, sycFrbase, sycFrtaxs, sycFlhour,
	sycMilege, sycErrlog, sycProvnc, sycFljoin, sycDstrct, sycAlltxs,
	idcFrbase, idcFrtaxs *sync.Map,
	slcHfbalv []mdlApndix.MdlApndixHfbalvDtbase, mapCostph map[string]int64,
	mapCurrcv map[string]mdlApndix.MdlApndixCurrcvDtbase,
	mapClslvl map[string]mdlApndix.MdlApndixClsslvDtbase, errErignr, errPrmkey *string) (
	[]mongo.WriteModel, []mongo.WriteModel, []mongo.WriteModel, []mongo.WriteModel,
	[]mongo.WriteModel, []mongo.WriteModel, []mongo.WriteModel, []mongo.WriteModel) {
	sycWgroup, sycClrpsg, sycNulpsg := &sync.WaitGroup{}, &sync.Map{}, &sync.Map{}
	totPsgdtl := len(rspPsglst)
	fstPrvpsg := map[string]bool{}
	for _, psglst := range rspPsglst {

		// Get null data
		if (psglst.Tktnvc == "" || psglst.Pnrcde == "") && psglst.Isitfl == "F" {
			err := fncSbrapi.FncSbrapiPsgdtaMainob(nowObjtkn, mapClslvl, &psglst)
			if err != nil || psglst.Tktnvc == "" || psglst.Pnrcde == "" {
				fncApndix.FncApndixUpdateSlcstr(&psglst.Noterr, "PSGDATA NIL")
			} else {
				fncApndix.FncApndixUpdateSlcstr(&psglst.Noteup, "PSGDATA GET")
			}
		}

		// Running concurency every psglst
		fstPrvpsg[psglst.Airlfl+psglst.Pnrcde] = true
		sycWgroup.Add(1)
		go FncPslgstRsvpnrMainpg(psglst,
			sycClrpsg, sycNulpsg, sycPnrcde, sycChrter, sycMilege,
			mapCurrcv,
			sycWgroup, nowObjtkn,
			psglst.Airlfl, psglst.Pnrcde, "")
	}

	// Looping null and wait all goroutine finish
	scdPrvpsg := map[string]map[string]mdlPsglst.MdlPsglstPsgdtlDtbase{}
	sycWgroup.Wait()
	sycNulpsg.Range(func(key, val any) bool {
		if mtcPsglst, mtc := val.(mdlPsglst.MdlPsglstPsgdtlDtbase); mtc {
			if _, ist := sycClrpsg.Load(key); !ist {
				slcPntitl := strings.Split(mtcPsglst.Pnritl, "|")
				for _, pntitl := range slcPntitl {
					if pntitl == "" {
						continue
					}
					arrPnritl := strings.Split(pntitl, "*")
					if len(arrPnritl) < 2 {
						continue
					}
					nowAirlfl := arrPnritl[0]
					nowPnrcde := arrPnritl[1]
					if scdPrvpsg[nowAirlfl] == nil {
						scdPrvpsg[nowAirlfl] = make(map[string]mdlPsglst.MdlPsglstPsgdtlDtbase)
					}
					if slices.Contains(fncApndix.Grpair, nowAirlfl) {
						scdPrvpsg[nowAirlfl][nowPnrcde+"|"+mtcPsglst.Prmkey] = mtcPsglst
					} else {
						sycClrpsg.Store(mtcPsglst.Prmkey, mtcPsglst)
					}
				}
			}
		}
		return true
	})

	// Looping exist data
	for airlfl, fstprv := range scdPrvpsg {
		newObjtkn, er1 := fncSbrapi.FncSbrapiCrtssnMainob(airlfl)
		tmpSycwgp := &sync.WaitGroup{}
		if er1 != nil {
			for range 3 {
				getObjtkn, er3 := fncSbrapi.FncSbrapiCrtssnMainob(airlfl)
				if er3 == nil && getObjtkn.Bsttkn != "" {
					newObjtkn = getObjtkn
					break
				}
				time.Sleep(500 * time.Millisecond)
			}
		}
		for rawkey, scdprv := range fstprv {
			slckey := strings.Split(rawkey, "|")
			pnrcde, prmkey := slckey[0], slckey[1]
			if _, ist := sycClrpsg.Load(prmkey); !ist {
				tmpSycwgp.Add(1)
				go FncPslgstRsvpnrMainpg(scdprv,
					sycClrpsg, sycNulpsg, sycPnrcde, sycChrter, sycMilege,
					mapCurrcv,
					tmpSycwgp, newObjtkn,
					airlfl, pnrcde, "fst")
			}
		}
		tmpSycwgp.Wait()
		fncSbrapi.FncSbrapiClsssnMainob(newObjtkn)
	}

	// Looping null and wait all goroutine finish
	trdPrvpsg := map[string]map[string]mdlPsglst.MdlPsglstPsgdtlDtbase{}
	sycWgroup.Wait()
	sycNulpsg.Range(func(key, val any) bool {
		if mtcPsglst, mtc := val.(mdlPsglst.MdlPsglstPsgdtlDtbase); mtc {
			if _, ist := sycClrpsg.Load(key); !ist {
				slcPntitl := strings.Split(mtcPsglst.Pnritl, "|")
				cekStored := true
				for _, pntitl := range slcPntitl {
					if pntitl == "" {
						continue
					}
					arrPnritl := strings.Split(pntitl, "*")
					if len(arrPnritl) < 2 {
						continue
					}
					nowAirlfl := arrPnritl[0]
					nowPnrcde := arrPnritl[1]
					if trdPrvpsg[nowAirlfl] == nil {
						trdPrvpsg[nowAirlfl] = make(map[string]mdlPsglst.MdlPsglstPsgdtlDtbase)
					}
					if slices.Contains(fncApndix.Grpair, nowAirlfl) {
						if _, istfst := fstPrvpsg[nowAirlfl+nowPnrcde]; !istfst {
							if _, istscd := scdPrvpsg[nowAirlfl][nowPnrcde+"|"+mtcPsglst.Prmkey]; !istscd {
								trdPrvpsg[nowAirlfl][nowPnrcde+"|"+mtcPsglst.Prmkey] = mtcPsglst
								cekStored = false
							}
						}
					}
				}
				if cekStored {
					sycClrpsg.Store(mtcPsglst.Prmkey, mtcPsglst)
				}
			}
		}
		return true
	})

	// Looping exist data
	for airlfl, fstprv := range trdPrvpsg {
		newObjtkn, er1 := fncSbrapi.FncSbrapiCrtssnMainob(airlfl)
		tmpSycwgp := &sync.WaitGroup{}
		if er1 != nil {
			for range 3 {
				getObjtkn, er3 := fncSbrapi.FncSbrapiCrtssnMainob(airlfl)
				if er3 == nil && getObjtkn.Bsttkn != "" {
					newObjtkn = getObjtkn
					break
				}
				time.Sleep(500 * time.Millisecond)
			}
		}
		for rawkey, scdprv := range fstprv {
			slckey := strings.Split(rawkey, "|")
			pnrcde, prmkey := slckey[0], slckey[1]
			if _, ist := sycClrpsg.Load(prmkey); !ist {
				tmpSycwgp.Add(1)
				go FncPslgstRsvpnrMainpg(scdprv,
					sycClrpsg, sycNulpsg, sycPnrcde, sycChrter, sycMilege,
					mapCurrcv,
					tmpSycwgp, newObjtkn,
					airlfl, pnrcde, "scd")
			}
		}
		tmpSycwgp.Wait()
		fncSbrapi.FncSbrapiClsssnMainob(newObjtkn)
	}

	// Declare empty variable final
	totClrpsg := 0
	mgoFrbase, mgoFrtaxs := []mongo.WriteModel{}, []mongo.WriteModel{}
	mgoFlhour, mgoMilege := []mongo.WriteModel{}, []mongo.WriteModel{}
	mgoPsgdtl, mgoPsgsmr := []mongo.WriteModel{}, []mongo.WriteModel{}
	mgoProvnc, mgoDstrct := []mongo.WriteModel{}, []mongo.WriteModel{}
	fnlPsglst := []mdlPsglst.MdlPsglstPsgdtlDtbase{}
	mapPaidbt := map[string]int{}
	mapQntybt := map[string]int{}
	mapWghtbt := map[string]int{}
	mapFbavbt := map[string]int{}
	totSmmary := mdlPsglst.MdlPsglstPsgsmrDtbase{
		Prmkey: objParams.Airlfl + objParams.Flnbfl + objParams.Depart +
			strconv.Itoa(int(objParams.Datefl)),
		Airlfl: objParams.Airlfl,
		Depart: objParams.Depart,
		Flnbfl: objParams.Flnbfl,
		Ndayfl: objParams.Ndayfl,
		Datefl: objParams.Datefl,
		Mnthfl: objParams.Mnthfl,
		Flstat: fllist.Flstat,
		Seatcn: fllist.Seatcn,
		Airtyp: fllist.Airtyp,
		Flhour: fllist.Flhour,
		Timefl: fllist.Timefl,
		Costph: mapCostph[objParams.Airlfl],
	}
	// R-5: rute & provinsi summary = leg flight ini dari bandara asal. Dulu
	// diambil dari penumpang terakhir di loop (acak untuk flight multi-leg).
	totSmmary.Routfl = objParams.Routfl
	totSmmary.Provnc = provinceOf(objParams.Routfl, objParams.Airlfl, sycProvnc)

	// Semi final loop and push to final
	sycClrpsg.Range(func(key, val any) bool {
		if mtcPsglst, mtc := val.(mdlPsglst.MdlPsglstPsgdtlDtbase); mtc {

			// Get segment now. Segmen yang formatnya tidak lengkap dibuang
			// (dulu: index out of range = server mati, temuan K-1)
			sptSegtkt := []string{}
			for _, s := range strings.Split(mtcPsglst.Segtkt, "|") {
				p := strings.Split(s, "-")
				if len(p) >= 6 && len(strings.Split(p[0], ":")) >= 2 {
					sptSegtkt = append(sptSegtkt, s)
				}
			}
			if len(sptSegtkt) > 0 {
				slcSegtkt := segtktJourney(sptSegtkt, mtcPsglst.Timefl,
					mtcPsglst.Routvc, mtcPsglst.Flnbfl)

				// Get highest fba
				strSegtkt := strings.Join(slcSegtkt, "|")
				slcMaxfba := []int{int(mtcPsglst.Fbavbt)}
				bolStpsrc := true
				for _, nowSegtkt := range slcSegtkt {
					for _, hfbalv := range slcHfbalv {

						// Regex Airline
						nowAirlfl := hfbalv.Airlfl
						lgcAirlfl := nowAirlfl == "ALL" || reMatch("-("+nowAirlfl+")-", nowSegtkt)

						// Regex class flown
						nowClssfl := hfbalv.Clssfl
						lgcClssfl := nowClssfl == "ALL" || reMatch(`-(`+nowClssfl+`)$`, nowSegtkt)

						// Regex route flown
						strRoutrg := func(routfl string) string {
							fnlRoutfl, slcRoutfl := "", strings.Split(routfl, "-")
							for _, dstrct := range slcRoutfl {
								if dstrct == "ALL" {
									fnlRoutfl += "-[A-Z]{3}"
									continue
								}
								fnlRoutfl += "-(" + dstrct + ")"
							}
							if !strings.Contains(routfl, "ALL") && len(slcRoutfl) >= 2 {
								fnlRoutfl += "-|-(" + slcRoutfl[0] + ")-[A-Z]{3}-.+"
								fnlRoutfl += "-[A-Z]{3}-(" + slcRoutfl[1] + ")"
							}
							return fnlRoutfl + "-"
						}(hfbalv.Routfl)
						lgcRoutfl := reMatch(strRoutrg, strSegtkt)

						// Final result
						if lgcAirlfl && lgcClssfl && lgcRoutfl && bolStpsrc {
							slcMaxfba = append(slcMaxfba, int(hfbalv.Hfbabt))
							if hfbalv.Source == "VCR" {
								bolStpsrc = false
								slcMaxfba = []int{int(mtcPsglst.Fbavbt)}
							}
							break
						}
					}
				}
				if mtcPsglst.Hfbabt == 0 && len(slcMaxfba) > 0 {
					mtcPsglst.Hfbabt = int32(slices.Max(slcMaxfba))
				}
			}
			fnlPsglst = append(fnlPsglst, mtcPsglst)

			// Total group summary bg and ae
			if mtcPsglst.Groupc != "-" && mtcPsglst.Groupc != "" {
				mapPaidbt[mtcPsglst.Groupc] += int(mtcPsglst.Paidbt)
				mapQntybt[mtcPsglst.Groupc] += int(mtcPsglst.Qntybt)
				mapWghtbt[mtcPsglst.Groupc] += int(mtcPsglst.Wghtbt)
				mapFbavbt[mtcPsglst.Groupc] += int(mtcPsglst.Hfbabt)
			}
		}
		return true
	})

	// Looping again final
	for _, psglst := range fnlPsglst {
		if val, ist := mapPaidbt[psglst.Groupc]; ist {
			psglst.Ptotbt = int32(val)
		} else {
			psglst.Ptotbt = psglst.Paidbt
		}
		if val, ist := mapQntybt[psglst.Groupc]; ist {
			psglst.Qtotbt = int32(val)
		} else {
			psglst.Qtotbt = psglst.Qntybt
		}
		if val, ist := mapWghtbt[psglst.Groupc]; ist {
			psglst.Wtotbt = int32(val)
		} else {
			psglst.Wtotbt = psglst.Wghtbt
		}
		if val, ist := mapFbavbt[psglst.Groupc]; ist {
			psglst.Ftotbt = int32(val)
		} else {
			psglst.Ftotbt = psglst.Hfbabt

		}

		// Manage route
		fnlRoutac := psglst.Routfl
		for _, routll := range []string{psglst.Routvc, psglst.Routfr} {
			if len(routll) >= 7 {
				slcRoutmx := strings.Split(psglst.Routmx, "-")
				slcRoutac := []string{}
				varDeprfl, varDeprvc := psglst.Depart, ""
				varArvlfl, varArvlvc := psglst.Arrivl, ""
				if psglst.Isitfl == "F" && len(routll) >= 7 {
					varDeprvc = routll[:3]
					varArvlvc = routll[4:]
				}
				for _, dstrct := range slcRoutmx {
					if varDeprfl == dstrct || varDeprvc == dstrct || len(slcRoutac) != 0 {
						slcRoutac = append(slcRoutac, dstrct)
					}
					if dstrct == varArvlfl || dstrct == varArvlvc {
						break
					}
				}
				if len(fnlRoutac) >= len(strings.Join(slcRoutac, "-")) {
					continue
				}

				if len(slcRoutac) > 1 {
					fnlRoutac = strings.Join(slcRoutac, "-")
					psglst.Routac = strings.Join(slcRoutac, "-")
				} else {
					psglst.Routac = psglst.Depart + "-" + psglst.Arrivl
				}
			}
		}

		// Get route actual
		slcRoutac := strings.Split(fnlRoutac, "-")
		if slcPstion := slices.Index(slcRoutac, psglst.Depart); slcPstion != -1 {
			if slcPstion+1 < len(slcRoutac) {
				psglst.Routfl = strings.Join(slcRoutac[slcPstion:slcPstion+2], "-")
			}
		}
		if psglst.Routfl == "" {
			psglst.Routfl = psglst.Depart + "-" + psglst.Arrivl
			if psglst.Routmx != "" {
				intCountr := 0
				for slcCountr, nowDepart := range strings.Split(fllist.Routmx, "-") {
					if nowDepart == psglst.Depart {
						intCountr = slcCountr + 1
					}
					if intCountr == slcCountr {
						psglst.Routfl = fllist.Depart + "-" + nowDepart
					}
				}
			}
		}

		// Get rout from fare calc and segment
		slcRoutfr, cekRoutfr, lstRoutsg := []string{}, false, ""
		if len(psglst.Routfr) >= 7 {
			patRoutfr := regexp.QuoteMeta(psglst.Routfr[:3]) + ".+" + regexp.QuoteMeta(psglst.Routfr[4:])
			maxRoutsg := psglst.Routsg
			if len(maxRoutsg) < len(psglst.Routvf) {
				maxRoutsg = psglst.Routvf
			}
			if res := reMatch(patRoutfr, maxRoutsg); res {

				// Combine route
				slcRoutmx := strings.Split(psglst.Routmx, "-")
				nowRoutmx := slcRoutmx[0] + "-" + slcRoutmx[len(slcRoutmx)-1]
				segFullrt := maxRoutsg
				if strings.Contains(maxRoutsg, nowRoutmx) {
					segFullrt = strings.Replace(maxRoutsg, nowRoutmx, psglst.Routmx, 1)
				}

				// Looping full rout max
				for _, routsg := range strings.Split(segFullrt, "-") {
					if strings.Contains(psglst.Routfx, lstRoutsg+"-"+routsg) {
						if len(slcRoutfr) > 0 && slcRoutfr[len(slcRoutfr)-1] == lstRoutsg {
							slcRoutfr = slcRoutfr[:len(slcRoutfr)-1]
							continue
						}
					}
					if lstRoutsg+"-"+routsg == psglst.Routfr {
						slcRoutfr = []string{lstRoutsg, routsg}
						break
					}
					if psglst.Routfr[4:] == routsg && len(slcRoutfr) > 0 {
						cekRoutfr = true
						slcRoutfr = append(slcRoutfr, routsg)
						break
					}
					lstRoutsg = routsg
					if psglst.Routfr[:3] == routsg || len(slcRoutfr) > 0 {
						slcRoutfr = append(slcRoutfr, routsg)
					}
				}

				// Last push route actual from route fare
				if cekRoutfr && len(slcRoutfr) >= 2 {
					strRoutfr := strings.Join(slcRoutfr, "-")
					if len(strRoutfr) > len(fnlRoutac) {
						psglst.Routac = strRoutfr
						fnlRoutac = strRoutfr
					}
				}
			}
		}

		// Get farebase and faretaxes if flow
		if psglst.Isitfl == "F" {

			// Looping to get farebase vcr and flown
			mapRoutfb := map[string]string{"routfl": psglst.Airlfl + psglst.Routfl}
			frbRoutvc := psglst.Routvc
			if psglst.Ntafvc == 0 && psglst.Isitnr == "" && psglst.Frbcde != "HB" {
				if psglst.Routvc == "" {
					frbRoutvc = psglst.Depart + "-" + psglst.Arrivl
				}
				mapRoutfb["routvc"] = psglst.Airlfl + frbRoutvc
				if slices.Contains(fncApndix.Grpair, psglst.Airlvc) {
					mapRoutfb["routvc"] = psglst.Airlvc + frbRoutvc
				}
			}
			for keyfst, valfst := range mapRoutfb {
				if len(valfst) != 9 {
					continue
				}

				// Get Farebase from API
				if _, istfst := idcFrbase.Load(valfst); !istfst {
					objParams := mdlSbrapi.MdlSbrapiMsghdrApndix{
						Airlfl: valfst[:2], Depart: valfst[2:5], Arrivl: valfst[6:], Routfl: valfst[2:]}
					nowmgo, err := fncSbrapi.FncSbrapiFrbaseMainob(nowObjtkn, objParams, sycFrbase, mapClslvl)
					if err == nil {
						mgoFrbase = append(mgoFrbase, nowmgo...)
						idcFrbase.Store(valfst, true)
					}
				}

				// Looping
				for keyscd, valscd := range func() []string {
					slcKeytax := []string{valfst + psglst.Frbcde}
					strKeycls := valfst + psglst.Clssfl
					if strings.Contains(psglst.Frbcde, "RT") {
						strKeycls = valfst + psglst.Clssfl + "RT"
					}
					slcKeytax = append(slcKeytax, strKeycls)
					return slcKeytax
				}() {

					// Get farebase from sync
					istFrbase, ist := sycFrbase.Load(valscd)
					if mtcFrbase, mtc := istFrbase.(mdlApndix.MdlApndixFrbaseDtbase); ist && mtc {
						if keyfst == "routfl" {
							psglst.Ntaffl = mtcFrbase.Frbnta
						} else {
							psglst.Ntafvc = float64(mtcFrbase.Frbnta)
							psglst.Srcfrb = "CLSSFL"
							if keyscd == 0 {
								psglst.Srcfrb = "FRBCDE"
							}
						}
						break
					}
				}
			}

			// T-4: cek NTA flown setelah fare base diisi. Kode lama mengecek
			// int32 ini di rsvtkt.go dengan closure yang tidak mengenali
			// int32, jadi cek ini tidak pernah jalan. Penumpang non-revenue
			// (STAFF/ZEROFB) dikecualikan seperti aturan SLSRPT lama.
			if psglst.Ntaffl < 1000 && psglst.Isitnr == "" {
				fncApndix.FncApndixUpdateSlcstr(&psglst.Noterr, "NTAFFl NIL")
				psglst.Slsrpt = "NOT CLEAR"
			}

			// Looping to get faretaxes vcr and flown
			mapRoutax := map[string]string{"routfl": psglst.Airlfl + psglst.Routfl}
			if (psglst.Yqtxvc == 0 || psglst.Yrtxvc == 0) && psglst.Isitnr == "" && psglst.Frbcde != "HB" {
				taxRoutvc := psglst.Routvc
				if psglst.Routvc == "" {
					taxRoutvc = psglst.Depart + "-" + psglst.Arrivl
				}
				taxArilvc := psglst.Airlfl
				if slices.Contains(fncApndix.Grpair, psglst.Airlvc) {
					taxArilvc = psglst.Airlvc
				}
				if psglst.Ntafvc != 0 && psglst.Routfr != "" {
					taxRoutvc = psglst.Routfr
					if slices.Contains(fncApndix.Grpair, psglst.Airlfr) {
						taxArilvc = psglst.Airlfr
					}
				}
				mapRoutax["routvc"] = taxArilvc + taxRoutvc
			}
			for keyfst, valfst := range mapRoutax {
				if len(valfst) != 9 {
					continue
				}

				// Looping cabin
				slcKeytax := []string{"Y"}
				if psglst.Bookdc != 0 {
					slcKeytax = append(slcKeytax, "C")
				}

				// Get flight hour from API
				if _, ist := idcFrtaxs.Load(valfst); !ist {
					// Key daftar pajak = airline+rute+kabin (Y/C); dulu dihapus tanpa
					// kabin sehingga tidak pernah cocok dan semua rute di-refresh ulang
					sycAlltxs.Delete(valfst + "Y")
					sycAlltxs.Delete(valfst + "C")
					for _, valscd := range slcKeytax {
						objParams := mdlSbrapi.MdlSbrapiMsghdrApndix{
							Airlfl: valfst[:2], Depart: valfst[2:5], Arrivl: valfst[6:], Routfl: valfst[2:]}
						nowmgo, err := fncSbrapi.FncSbrapiFrtaxsMainob(nowObjtkn, objParams, sycFrtaxs, valscd)
						if err == nil {
							mgoFrtaxs = append(mgoFrtaxs, nowmgo...)
							idcFrtaxs.Store(valfst, true)
						}
					}
				}

				// Get primary key and time book or issued
				nowKeytax := valfst + psglst.Cbinvc
				nowClscbn := psglst.Cbinvc
				if keyfst == "routfl" || nowClscbn == "" {
					nowKeytax = valfst + psglst.Cbinfl
					nowClscbn = psglst.Cbinfl
				}
				nowDatemc := strconv.Itoa(int(psglst.Datefl))
				if len(strconv.Itoa(int(psglst.Timeis))) == 10 {
					nowDatemc = strconv.Itoa(int(psglst.Timeis))[:6]
				}
				if psglst.Isitiv == "INVL" {
					if len(strconv.Itoa(int(psglst.Timecr))) == 10 {
						nowDatemc = strconv.Itoa(int(psglst.Timecr))[:6]

						// Get from old exchange invol
						for _, tktnxc := range strings.Split(psglst.Tktnxc, "|") {
							slcTktnxc := strings.Split(tktnxc, "-")
							if len(slcTktnxc) == 3 && len(slcTktnxc[1]) == 6 {
								intDatemc, _ := strconv.Atoi(nowDatemc)
								excDateis, _ := strconv.Atoi(slcTktnxc[1])
								if intDatemc > excDateis {
									nowDatemc = slcTktnxc[1]
								}
							}
						}
					}
				}
				intDatemc, _ := strconv.Atoi(nowDatemc)

				// Get farebase from sync
				istFrtaxs, ist := sycFrtaxs.Load(nowKeytax)
				if mtcFrtaxs, mtc := istFrtaxs.(mdlApndix.MdlApndixFrtaxsDtbase); ist && mtc {
					tmpYqtxvc := 0.0
					tmpYrtxvc := 0.0
					if keyfst == "routfl" {
						psglst.Yqtxfl = mtcFrtaxs.Ftfuel
						psglst.Yrtxfl = mtcFrtaxs.Ftaxyr
					} else {
						tmpYqtxvc = float64(mtcFrtaxs.Ftfuel)
						tmpYrtxvc = float64(mtcFrtaxs.Ftaxyr)
						slcHstory := strings.Split(mtcFrtaxs.Hstory, "|")
						if mtcFrtaxs.Datend <= int32(intDatemc) {
							if psglst.Yqtxvc == 0 {
								psglst.Yqtxvc = tmpYqtxvc
							}
							if psglst.Yrtxvc == 0 {
								psglst.Yrtxvc = tmpYrtxvc
							}
							continue
						} else if len(slcHstory) > 0 && mtcFrtaxs.Hstory != "" {
							lenHstory := len(slcHstory) - 1
							for i, idxtrd := lenHstory, 0; i >= 0; i-- {
								valtrd := slcHstory[i]
								slcValtrd := strings.Split(valtrd, "@")
								intDatend, _ := strconv.Atoi(slcValtrd[0])
								if len(slcValtrd) >= 2 {
									if intDatend <= intDatemc || lenHstory == idxtrd {
										slcFrtaxs := strings.Split(slcValtrd[1], "/")
										for _, valfrt := range slcFrtaxs {
											slcValfrt := strings.Split(valfrt, ":")
											if len(slcValfrt) < 2 {
												continue
											}
											strTaxcde := slcValfrt[0]
											intFrtaxs, _ := strconv.Atoi(slcValfrt[1])
											if strTaxcde == "yq" && intFrtaxs != 0 {
												tmpYqtxvc = float64(intFrtaxs)
											}
											if strTaxcde == "yr" && intFrtaxs != 0 {
												tmpYrtxvc = float64(intFrtaxs)
											}
										}
										break
									}
								}
								idxtrd++
							}
						}
					}
					if psglst.Yqtxvc == 0 {
						psglst.Yqtxvc = tmpYqtxvc
					}
					if psglst.Yrtxvc == 0 {
						psglst.Yrtxvc = tmpYrtxvc
					}
				}
			}
		}

		// Get final price
		if fnlRoutac == "" {
			fnlRoutac = psglst.Depart + "-" + psglst.Arrivl
		}
		slcRoutac, totMilege, nowMilege := strings.Split(fnlRoutac, "-"), float64(0), float64(0)
		for i := 0; i < len(slcRoutac)-1; i++ {

			// Reuse func milege
			fncMilege := func(nowRoutac string) bool {
				istMilege, ist := sycMilege.Load(nowRoutac)
				if mtcMilege, mtc := istMilege.(mdlApndix.MdlApndixMilegeDtbase); mtc && ist {
					if slcRoutac[i] == psglst.Depart {
						nowMilege = float64(mtcMilege.Milege)
					}
					totMilege += float64(mtcMilege.Milege)
				}
				return ist
			}

			// Get new district
			if _, istDstrct := sycDstrct.Load(slcRoutac[i]); !istDstrct {
				sycDstrct.Store(slcRoutac[i], true)
				mgoDstrct = append(mgoDstrct, mongo.NewUpdateOneModel().
					SetFilter(bson.M{"depart": slcRoutac[i]}).
					SetUpdate(bson.M{"$set": bson.M{"depart": slcRoutac[i]}}).SetUpsert(true))
			}

			// Route milege hit API Sabre if null data
			nowRoutac := slcRoutac[i] + "-" + slcRoutac[i+1]
			if rspfnc := fncMilege(nowRoutac); !rspfnc {
				rspMilege, err := fncSbrapi.FncSbrapiMilegeMainob(nowObjtkn, fnlRoutac)
				if err == nil {
					for _, milege := range rspMilege {
						if _, ist := sycMilege.Load(milege.Routfl); !ist {
							sycMilege.Store(milege.Routfl, milege)
							mgoMilege = append(mgoMilege, mongo.NewUpdateOneModel().
								SetFilter(bson.M{"routfl": milege.Routfl}).
								SetUpdate(bson.M{"$set": milege}).SetUpsert(true))
						}
					}
					fncMilege(nowRoutac)
				}
			}
		}

		// Final rate and price adjustment
		// T-3: mileage kosong dulu menghasilkan NaN yang merusak semua angka
		if totMilege > 0 {
			psglst.Frrate = nowMilege / totMilege
		} else {
			psglst.Frrate = 1
			if len(slcRoutac) > 2 {
				fncApndix.FncApndixUpdateSlcstr(&psglst.Noterr, "MILEAGE NIL")
			}
		}
		valChrter := float64(1)
		if psglst.Isitct == "CT" {
			valChrter = 0
		}
		psglst.Ntaffl = int32(float64(psglst.Ntaffl) * valChrter)
		psglst.Yqtxfl = int32(float64(psglst.Yqtxfl) * valChrter)
		psglst.Ntafvc = psglst.Ntafvc * psglst.Frrate * valChrter
		psglst.Yqtxvc = psglst.Yqtxvc * psglst.Frrate * valChrter
		psglst.Yrtxvc = psglst.Yrtxvc * psglst.Frrate * valChrter

		// Push summary
		if psglst.Isitfl == "F" {
			totSmmary.Totnta += psglst.Ntafvc
			totSmmary.Tottyq += psglst.Yqtxvc
			totSmmary.Tottyr += psglst.Yrtxvc
			totSmmary.Totpax += 1
			totSmmary.Totfae += psglst.Fareae
			totSmmary.Totqfr += psglst.Qsrcvc
		}

		// Get province
		cekProvnc := true
		getProvnc, istProvnc := sycProvnc.Load(psglst.Routfl)
		if strProvnc, mtcProvnc := getProvnc.(string); istProvnc && mtcProvnc {
			psglst.Provnc = strProvnc
			if strProvnc != "" {
				cekProvnc = false
			}
		}

		// Province base on airline
		if strings.Contains(psglst.Routfl, "JED") || strings.Contains(psglst.Routfl, "MED") {
			psglst.Provnc = "REG Umroh"
			cekProvnc = false
		} else if psglst.Airlfl == "SL" || psglst.Airlfl == "OD" {
			cekProvnc = false
			if psglst.Airlfl == "SL" {
				psglst.Provnc = "REG Thai Lion"
			}
			if psglst.Airlfl == "OD" {
				psglst.Provnc = "REG Malindo"
			}
		}

		// Get flight join
		keyFljoin := psglst.Airlfl + psglst.Flnbfl + psglst.Depart + strconv.Itoa(int(psglst.Datefl))
		if getFljoin, istFljoin := sycFljoin.Load(keyFljoin); istFljoin {
			if valFljoin, mtcFljoin := getFljoin.(mdlApndix.MdlApndixFljoinDtbase); mtcFljoin {
				psglst.Flnbjn = valFljoin.Flnbjn
				if totSmmary.Flnbjn == "" {
					totSmmary.Flnbjn = valFljoin.Flnbjn
				}
			}
		}

		// Push to error log
		if psglst.Isitfl == "F" {
			FncPsglstErrlogManage(mdlPsglst.MdlPsglstErrlogDtbase{
				Erpart: "provnc", Ersrce: "dtbase", Erdvsn: "SLSRPT",
				Dateup: int32(objParams.Dateup), Timeup: int64(objParams.Timeup),
				Datefl: int32(objParams.Datefl), Airlfl: objParams.Airlfl,
				Flnbfl: objParams.Flnbfl, Routfl: psglst.Routfl, Worker: 1,
			}, cekProvnc, sycErrlog, errErignr, errPrmkey)

			// Push to database provnc blank
			if !istProvnc {
				varProvnc := mdlApndix.MdlApndixProvncDtbase{
					Routfl: psglst.Routfl, Provnc: "", Updtby: ""}
				sycProvnc.Store(psglst.Routfl, varProvnc)
				mgoProvnc = append(mgoProvnc, mongo.NewUpdateOneModel().
					SetFilter(bson.M{"routfl": psglst.Routfl}).
					SetUpdate(bson.M{"$set": varProvnc}).SetUpsert(true))
			}

			// Cek data IR
			if psglst.Isitir == "IR" {
				if len(psglst.Routvc) >= 7 && len(psglst.Routfl) >= 7 {
					if !((strings.Contains(psglst.Routac, psglst.Routvc[:3]) &&
						strings.Contains(psglst.Routac, psglst.Routvc[4:])) ||
						(strings.Contains(psglst.Routsg, psglst.Routfl[:3]) &&
							strings.Contains(psglst.Routsg, psglst.Routfl[4:]))) {
						psglst.Mnfest = "NOT CLEAR"
						fncApndix.FncApndixUpdateSlcstr(&psglst.Noterr, "CHECK COUPON")
					}
				}
			}
		}

		// Push final to database
		mgoPsgdtl = append(mgoPsgdtl, mongo.NewUpdateOneModel().
			SetFilter(psgdtlFilter(psglst)).
			SetUpdate(bson.M{"$set": psglst}).
			SetUpsert(true))
		totClrpsg++
	}

	// Push to error log
	FncPsglstErrlogManage(mdlPsglst.MdlPsglstErrlogDtbase{
		Erpart: "psgdtl", Ersrce: "sbrapi", Erdvsn: "MNFEST",
		Dateup: int32(objParams.Dateup), Timeup: int64(objParams.Timeup),
		Datefl: int32(objParams.Datefl), Airlfl: objParams.Airlfl,
		Flnbfl: objParams.Flnbfl, Routfl: objParams.Routfl, Worker: 1,
		Paxdif: fmt.Sprintf("%d/%d", totClrpsg, totPsgdtl),
	}, totClrpsg != totPsgdtl, sycErrlog, errErignr, errPrmkey)

	// Return final data
	mgoPsgsmr = append(mgoPsgsmr, mongo.NewUpdateOneModel().
		SetFilter(bson.M{"prmkey": totSmmary.Prmkey}).
		SetUpdate(bson.M{"$set": totSmmary}).
		SetUpsert(true))
	return mgoPsgdtl, mgoPsgsmr, mgoFrbase, mgoFrtaxs,
		mgoFlhour, mgoMilege, mgoProvnc, mgoDstrct
}
