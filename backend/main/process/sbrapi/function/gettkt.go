package fncSbrapi

import (
	fncApndix "backend/main/process/apndix/function"
	mdlApndix "backend/main/process/apndix/model"
	mdlPsglst "backend/main/process/psglst/model"
	mdlSbrapi "backend/main/process/sbrapi/model"
	"encoding/xml"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Get data Reservation PNR froms abre
func FncSbrapiGettktMainob(unqhdr mdlSbrapi.MdlSbrapiMsghdrParams,
	airlfl string, psglst *mdlPsglst.MdlPsglstPsgdtlDtbase, tktnow string,
	mapCurrcv map[string]mdlApndix.MdlApndixCurrcvDtbase) error {

	// Isi struktur data
	rspEnvpnr := mdlSbrapi.MdlSbrapiGettktRspenv{}
	bdyGettkt := mdlSbrapi.MdlSbrapiGettktReqenv{
		Xmlns: "http://schemas.xmlsoap.org/soap/envelope/",
		Header: mdlSbrapi.MdlSbrapiGettktReqhdr{
			MessageHeader: FncSbrapiMsghdrMainob(fncApndix.Pcckey, "Get Ticket Doc Details",
				"TicketingDocumentServicesRQ", unqhdr),
			Security: mdlSbrapi.MdlSbrapiGettktReqscr{
				BinarySecurityToken: mdlSbrapi.MdlSbrapiGettktReqbst{
					ValueType: "String", EncodingType: "wsse:Base64Binary", Token: unqhdr.Bsttkn,
				},
				XmlnsWsse: "http://schemas.xmlsoap.org/ws/2002/12/secext",
			},
		},
		Body: mdlSbrapi.MdlSbrapiGettktReqbdy{
			GetTicketingDocumentRQ: mdlSbrapi.MdlSbrapiGettktReqrsv{
				XmlnsNs2: "http://www.sabre.com/ns/Ticketing/DC",
				Xmlns:    "http://services.sabre.com/STL/v01",
				Version:  "3.28.3",
				POS:      struct{}{},
				SearchParameters: mdlSbrapi.MdlSbrapiGettktReqspm{
					ResultType:        "C",
					TicketingProvider: airlfl,
					DocumentNumber:    tktnow,
					CustomResponseDetails: []string{
						"ServiceCoupon",
						"FareCalculation",
						"Amounts",
						"Taxes",
						"RelatedDocument",
						"Remark",
					},
				},
			},
		},
	}

	// Treatment APO Session
	raw, err := FncSbrapiMsghdrXmldta(bdyGettkt)
	if err != nil {
		return err
	}

	// Parsing XML ke dalam struktur Go
	err = xml.Unmarshal([]byte(raw), &rspEnvpnr)
	if err != nil {
		return err
	}

	// Final return data
	mapCountr := map[string]int{}
	mapGettkt := map[string]mdlSbrapi.MdlSbrapiGettktRspsvc{}
	getTktdoc := rspEnvpnr.Body.GetTicketingDocumentRS.CustomDetails

	// Check if data isset
	if getTktdoc.Ticket.FareCalculation == "" {
		return errors.New("TICKET DATA NIL")
	}

	// Get time format
	strTimecr := getTktdoc.Ticket.Details.Reservation.CreateDate
	if fmtTimecr, err := time.Parse("2006-01-02T15:04:05", strTimecr); err == nil {
		rawTimerw, _ := strconv.Atoi(fmtTimecr.Format("0601021504"))
		if psglst.Timecr == 0 {
			psglst.Timecr = int64(rawTimerw)
		}
	}
	strTimeis := getTktdoc.Ticket.Details.LocalIssueDateTime
	if fmtTimeis, err := time.Parse("2006-01-02T15:04:05", strTimeis); err == nil {
		rawTimerw, _ := strconv.Atoi(fmtTimeis.Format("0601021504"))
		if psglst.Timeis == 0 {
			psglst.Timeis = int64(rawTimerw)
		}
	}

	// Looping and scoring per coupon
	slcSegtkt, slcRoutvf, lstArrivl := []string{}, []string{}, ""
	for _, cpn := range getTktdoc.Ticket.ServiceCoupon {
		nowDepart, nowArrivl := cpn.StartLocation, cpn.EndLocation
		keyGettkt := nowDepart + nowArrivl + cpn.MarketingFlightNumber
		mapCountr[keyGettkt] += 1
		mapGettkt[keyGettkt] = cpn
		flwDepart, flwArrivl := cpn.FlownCoupon.DepartureCity, cpn.FlownCoupon.ArrivalCity
		if nowArrivl != psglst.Depart && nowDepart != psglst.Arrivl {

			// Compare to flown data
			if nowDepart == psglst.Depart || nowArrivl == psglst.Arrivl {
				mapCountr[keyGettkt] += 5
				if nowDepart == psglst.Depart && nowArrivl == psglst.Arrivl {
					mapCountr[keyGettkt] += 15
				}
			}

			// Compare to route vcr
			if len(psglst.Routvc) >= 7 {
				if nowDepart == psglst.Routvc[:3] || nowArrivl == psglst.Routvc[4:] {
					mapCountr[keyGettkt] += 5
					if nowDepart == psglst.Routvc[:3] && nowArrivl == psglst.Routvc[4:] {
						mapCountr[keyGettkt] += 15
					}
				}
				if flwDepart == psglst.Routvc[:3] || flwArrivl == psglst.Routvc[4:] {
					mapCountr[keyGettkt] += 5
					if flwDepart == psglst.Routvc[:3] && flwArrivl == psglst.Routvc[4:] {
						mapCountr[keyGettkt] += 15
					}
				}
			}
		}

		// Get time flown
		rawTimefl := cpn.StartDateTime
		fmtTimefl, _ := time.Parse("2006-01-02T15:04:05", rawTimefl)
		strTimefl := fmtTimefl.Format("0601021504")
		rawTimend := cpn.EndDateTime
		fmtTimend, _ := time.Parse("2006-01-02T15:04:05", rawTimend)
		strTimend := fmtTimend.Format("0601021504")

		// Coupon segment
		rawDepart := cpn.StartLocation
		rawArrivl := cpn.EndLocation
		rawActncd := cpn.CurrentStatus
		mktAirlfl := cpn.MarketingProvider
		mktFlnbfl := cpn.MarketingFlightNumber
		mktClssfl := cpn.ClassOfService
		fmtSegtkt := fmt.Sprintf("%s:%s-%s-%s-%s-%s-%s-%s",
			strTimefl, strTimend, rawDepart, rawArrivl,
			rawActncd, mktAirlfl, mktFlnbfl, mktClssfl)
		lstArrivl = rawArrivl
		slcSegtkt = append(slcSegtkt, fmtSegtkt)
		slcRoutvf = append(slcRoutvf, rawDepart)
	}

	// Get related document
	if getTktdoc.Ticket.RelatedDocument.Original.Number != "" {
		slcTktnxc := []string{}
		for _, tktnxc := range getTktdoc.Ticket.RelatedDocument.Exchange {
			strDateis := fncApndix.FncApndixFormatDatein(tktnxc.IssueDate)
			slcTktnxc = append(slcTktnxc, fmt.Sprintf("%v:%v-%v",
				tktnxc.Number, strDateis, tktnxc.IssueCity))
		}
		strTktnvc := strings.Join(slcTktnxc, "|")
		objTktnor := getTktdoc.Ticket.RelatedDocument.Original
		if !strings.Contains(strTktnvc, objTktnor.Number) {
			strDateis := fncApndix.FncApndixFormatDatein(objTktnor.IssueDate)
			strTktnor := fmt.Sprintf("%v-%v-%v",
				objTktnor.Number, strDateis, objTktnor.IssueCity)
			slcTktnxc = append([]string{strTktnor}, slcTktnxc...)
		}
		psglst.Tktnxc = strings.Join(slcTktnxc, "|")
	}

	// Get remark and invol indicator
	psglst.Rmkvcr = getTktdoc.Ticket.Remark.Manual
	psglst.Rmkend = getTktdoc.Ticket.Remark.Endorsements
	if getTktdoc.Ticket.Remark.Endorsements == "INVOL" {
		psglst.Isitiv = "INVL"
	} else if psglst.Tktnxc != "" {
		psglst.Isitiv = "EXCH"
		if getTktdoc.Ticket.Amounts.Base.Value == "0" {
			psglst.Isitiv = "INVL"
		} else {
			psglst.Isitiv = "EXCH"
		}
	}

	// Get taxes
	getTaxyqf, getTaxyrf, getAptxvc := 0.0, 0.0, 0.0
	mapAptxvc := map[string]float64{}
	rawTaxstr := []string{}
	getTaxcur := getTktdoc.Ticket.Taxes.TotalTax.CurrencyCode
	if getTaxcur == "" {
		getTaxcur = getTktdoc.Ticket.Taxes.Total.Amount.CurrencyCode
	}
	for _, segtax := range getTktdoc.Ticket.Taxes.Tax {
		rawTaxval, _ := strconv.ParseFloat(segtax.Amount.Value, 64)
		strTaxcde := strings.TrimSpace(segtax.Code)
		if strTaxcde == "YQ" || strTaxcde == "YR" || strTaxcde == "YQF" || strTaxcde == "YRI" {
			if strTaxcde == "YQ" || strTaxcde == "YQF" {
				getTaxyqf = rawTaxval
			}
			if strTaxcde == "YR" || strTaxcde == "YRI" {
				getTaxyrf = rawTaxval
			}
			if segtax.Amount.CurrencyCode != "" {
				getTaxcur = segtax.Amount.CurrencyCode
			}
		}
		if slices.Contains([]string{"WY", "ZY", "ZO", "QW", "QX", "RD", "RA", "QZ", "D5",
			"MJ", "SW", "RB", "NC", "LI", "YP", "RJ", "ZA", "TJ", "TS", "UB"}, strTaxcde) {
			if _, istAptxvc := mapAptxvc[strTaxcde]; !istAptxvc {
				mapAptxvc[strTaxcde] = rawTaxval
			}
		}

		// Get other taxes if not get
		if strings.TrimSpace(strTaxcde) != "" {
			nowTaxcur := segtax.Amount.CurrencyCode
			if nowTaxcur == "" {
				nowTaxcur = getTaxcur
			}
			nowTaxstr := fmt.Sprintf("%v:%v:%.2f", nowTaxcur, strTaxcde, rawTaxval)
			rawTaxstr = append(rawTaxstr, nowTaxstr)
		}
		if segtax.Amount.CurrencyCode != "" && getTaxcur == "" {
			getTaxcur = segtax.Amount.CurrencyCode
		}
	}

	// Push raw taxes
	psglst.Rwtxvc = strings.Join(rawTaxstr, "|")

	// Convert YQ if not IDR and push
	if getTaxyqf != 0 || getTaxyrf != 0 {
		if len(slcSegtkt) == 1 && psglst.Isitiv == "" && psglst.Routfx == "" {
			psglst.Taxcrr = "IDR"
			psglst.Taxcrt = 1
			psglst.Yqtxvc = getTaxyqf
			psglst.Yrtxvc = getTaxyrf
			if getTaxcur != "" && getTaxcur != "IDR" {
				if valmap, istmap := mapCurrcv[getTaxcur]; istmap {
					psglst.Taxcrr = getTaxcur
					psglst.Taxcrt = valmap.Crrate

					// Conver yq and yr
					if getTaxyqf != 0 {
						psglst.Yqtxvc = (getTaxyqf / valmap.Crrate)
					}
					if getTaxyrf != 0 {
						psglst.Yrtxvc = (getTaxyrf / valmap.Crrate)
					}
				}
			}
			psglst.Srcyqf = "GETTKT"
		}
	}

	// Get airport tax VCR
	if len(mapAptxvc) != 0 {
		if psglst.Taxcrr == "" {
			psglst.Taxcrr = "IDR"
			psglst.Taxcrt = 1
		}
		for _, aptxvc := range mapAptxvc {
			getAptxvc += aptxvc
		}
		psglst.Aptxvc = getAptxvc
		if getTaxcur != "" && getTaxcur != "IDR" {
			if valmap, istmap := mapCurrcv[getTaxcur]; istmap {
				psglst.Aptxvc = (getAptxvc / valmap.Crrate)
				if psglst.Taxcrr == "" || psglst.Taxcrr == "IDR" {
					psglst.Taxcrr = getTaxcur
					psglst.Taxcrt = valmap.Crrate
				}
			}
		}
	}

	// Push other data
	slcRoutvf = append(slcRoutvf, lstArrivl)
	psglst.Routvf = strings.Join(slcRoutvf, "-")
	psglst.Segtkt = strings.Join(slcSegtkt, "|")
	psglst.Agtdie = getTktdoc.Agent.Duty + getTktdoc.Agent.Sine
	psglst.Frcalc = getTktdoc.Ticket.FareCalculation
	psglst.Ntacrr = getTktdoc.Ticket.Amounts.Base.CurrencyCode
	psglst.Staloc = getTktdoc.Agent.StationLocation
	psglst.Stanbr = getTktdoc.Agent.StationNumber
	psglst.Wrkloc = getTktdoc.Agent.WorkLocation
	psglst.Hmeloc = getTktdoc.Agent.HomeLocation
	psglst.Lniata = getTktdoc.Agent.Lniata
	psglst.Emplid = getTktdoc.Agent.EmployeeNumber

	// Push details
	psglst.Tourcd = getTktdoc.Ticket.Details.TourNumber
	psglst.Exctgr = getTktdoc.Ticket.Details.ExchCategory
	psglst.Frccmi = getTktdoc.Ticket.Details.FareCalculationMode
	psglst.Tktmod = getTktdoc.Ticket.Details.TicketingMode
	psglst.Prcdgt = getTktdoc.Ticket.Details.PriceCheckDigit
	psglst.Cpntxt = getTktdoc.Ticket.Details.CouponText
	psglst.Exctyp = getTktdoc.Ticket.Details.ExceptionType
	psglst.Frccpi = getTktdoc.Ticket.Details.FareCalculationPricing

	// Get data vcr
	hghest := struct {
		key string
		val int
	}{}
	for keyseg, valint := range mapCountr {
		if hghest.val == 0 || hghest.val < valint {
			hghest.key = keyseg
			hghest.val = valint
		}
	}
	if getFlsgmn, ist := mapGettkt[hghest.key]; ist {
		psglst.Flnbvc = getFlsgmn.MarketingFlightNumber
		psglst.Airlvc = getFlsgmn.MarketingProvider
		psglst.Frbcde = getFlsgmn.FareBasis
		psglst.Statvc = getFlsgmn.CurrentControllingProvider.CurrentStatus
		if psglst.Statvc == "" {
			psglst.Statvc = getFlsgmn.CurrentStatus
		}
		psglst.Datevc = fncApndix.FncApndixFormatDatein(getFlsgmn.StartDateTime)
		regmnb := regexp.MustCompile(`\d+`)
		if strfba := getFlsgmn.BagAllowance; strfba != "" {
			if rslmmb := regmnb.FindAllString(strfba, -1); len(rslmmb) > 0 {
				intVfbabt, _ := strconv.Atoi(rslmmb[0])
				psglst.Fbavbt = int32(intVfbabt)
				if strings.Contains(strfba, "PC") {
					psglst.Fbavbt = int32(intVfbabt) * 23
				}
			}
		}
		if psglst.Frbcde == "HB" ||
			psglst.Tourcd == "ITHB" ||
			psglst.Tourcd == "ITHBLOCK" ||
			psglst.Tourcd == "ITITHBLOCK" ||
			psglst.Frbcde == "HRBLOCK" {
			psglst.Isitct = "HB"
		}
		if psglst.Frbcde == "CHARTER" ||
			psglst.Tourcd == "ITCHARTER" ||
			psglst.Tourcd == "ITITCHARTER" {
			psglst.Isitct = "CT"
		}
		if psglst.Frbcde == "LOA" {
			psglst.Isitnr = "STAFF"
		}
		if psglst.Frbcde == "FOC" {
			psglst.Isitnr = "NONREV"
		}
		if len(getFlsgmn.StartLocation) == 3 && len(getFlsgmn.EndLocation) == 3 {
			psglst.Routvc = getFlsgmn.StartLocation + "-" + getFlsgmn.EndLocation
		}
		psglst.Cpnbvc = int32(getFlsgmn.Coupon)
	}
	return nil

}
