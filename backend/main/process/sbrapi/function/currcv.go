package fncSbrapi

import (
	fncApndix "backend/main/process/apndix/function"
	mdlApndix "backend/main/process/apndix/model"
	mdlSbrapi "backend/main/process/sbrapi/model"
	"encoding/xml"
)

// Comamand macro Sabre API Sreen
func FncSbrapiCurrcvMainob(unqhdr mdlSbrapi.MdlSbrapiMsghdrParams,
) (map[string]mdlApndix.MdlApndixCurrcvDtbase, error) {

	// Isi struktur data
	fnlCurrcv := map[string]mdlApndix.MdlApndixCurrcvDtbase{}
	bdyCurrcv := mdlSbrapi.MdlSbrapiCurrcvReqenv{
		Xmlns: "http://schemas.xmlsoap.org/soap/envelope/",
		Header: mdlSbrapi.MdlSbrapiCurrcvReqhdr{
			MessageHeader: FncSbrapiMsghdrMainob(fncApndix.Pcckey,
				"Get Currency Conversion", "DisplayCurrencyLLSRQ", unqhdr),
			Security: mdlSbrapi.MdlSbrapiCurrcvReqscr{
				BinarySecurityToken: mdlSbrapi.MdlSbrapiCurrcvReqbst{
					ValueType: "String", EncodingType: "wsse:Base64Binary", Token: unqhdr.Bsttkn,
				},
				XmlnsWsse: "http://schemas.xmlsoap.org/ws/2002/12/secext",
			},
		},
		Body: mdlSbrapi.MdlSbrapiCurrcvReqbdy{
			DisplayCurrencyRQ: mdlSbrapi.MdlSbrapiCurrcvReqafl{
				Xmlns:        "http://webservices.sabre.com/sabreXML/2011/10",
				Version:      "2.1.0",
				CountryCode:  "ID",
				CurrencyCode: "CUR",
			},
		},
	}

	// Treatment APO Session
	raw, err := FncSbrapiMsghdrXmldta(bdyCurrcv)
	if err != nil {
		return fnlCurrcv, err
	}

	// Parsing XML ke dalam struktur Go
	rspCurrcv := mdlSbrapi.MdlSbrapiCurrcvRspenv{}
	err = xml.Unmarshal([]byte(raw), &rspCurrcv)
	if err != nil {
		return fnlCurrcv, err
	}

	// Return String
	rawCurrcv := rspCurrcv.Body.DisplayCurrencyRS
	fnlCurrcv = FncSbrapiCurrcvTrtmnt(rawCurrcv)
	return fnlCurrcv, nil
}

// Treatment data raw flight list
func FncSbrapiCurrcvTrtmnt(rawxml mdlSbrapi.MdlSbrapiCurrcvRspdsp,
) map[string]mdlApndix.MdlApndixCurrcvDtbase {
	fnlCurrcv := map[string]mdlApndix.MdlApndixCurrcvDtbase{}

	// Looping all flight list
	for _, currcv := range rawxml.Country {
		fnlCurrcv[currcv.CurrencyCode] = mdlApndix.MdlApndixCurrcvDtbase{
			Crctry: currcv.Name,
			Crcode: currcv.CurrencyCode,
			Crname: currcv.CurrencyName,
			Crrate: currcv.Rate,
		}
	}

	// Final return
	return fnlCurrcv

}
