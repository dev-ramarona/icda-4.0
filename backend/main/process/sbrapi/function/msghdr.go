package fncSbrapi

import (
	fncApndix "backend/main/process/apndix/function"
	mdlSbrapi "backend/main/process/sbrapi/model"
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"sync"
	"time"
)

// MessageHeader
func FncSbrapiMsghdrMainob(pcc, srv, act string, hdr mdlSbrapi.MdlSbrapiMsghdrParams,
) mdlSbrapi.MdlSbrapiMsghdrMainob {
	return mdlSbrapi.MdlSbrapiMsghdrMainob{
		From:           mdlSbrapi.MdlSbrapiMsghdrPartyx{PartyId: "LionAir"},
		To:             mdlSbrapi.MdlSbrapiMsghdrPartyx{PartyId: "Sabre"},
		CPAId:          pcc,
		ConversationId: hdr.Convid,
		Service:        mdlSbrapi.MdlSbrapiMsghdrSrvice{Type: "sabreXML", Name: srv},
		Action:         act,
		MessageData: mdlSbrapi.MdlSbrapiMsghdrMsgdta{
			MessageId: hdr.Mssgid,
			Timestamp: hdr.Timefm,
		},
		XmlnsEb:        "http://www.ebxml.org/namespaces/messageHeader",
		MustUnderstand: "1",
		Version:        "1.0",
	}
}

// sessionLimit = request paralel maksimal pada satu session (token) Sabre.
// Kode lama tidak membatasi sama sekali (temuan S-2); di sini dibatasi
// supaya satu session tidak dibanjiri ratusan request sekaligus.
const sessionLimit = 8

var tokenSem sync.Map // token -> chan struct{}
var reToken = regexp.MustCompile(`<wsse:BinarySecurityToken[^>]*>([^<]+)<`)

// ReleaseToken membuang semaphore token yang session-nya sudah ditutup
func ReleaseToken(token string) { tokenSem.Delete(token) }

func acquireToken(xmlBody []byte) func() {
	m := reToken.FindSubmatch(xmlBody)
	if m == nil {
		return func() {}
	}
	v, _ := tokenSem.LoadOrStore(string(m[1]), make(chan struct{}, sessionLimit))
	ch := v.(chan struct{})
	ch <- struct{}{}
	return func() { <-ch }
}

var httpClient = &http.Client{}

// Function Treatment XML data hit API. Tiap request punya timeout
// (SABRE_TIMEOUT_SEC) dan dicoba ulang sekali untuk error jaringan, supaya
// proses tidak menggantung selamanya saat Sabre tidak merespons (K-2).
func FncSbrapiMsghdrXmldta(bdyxml interface{}) ([]byte, error) {

	// Convert structure to XML
	xmlAlldta, err := xml.MarshalIndent(bdyxml, "", "  ")
	if err != nil {
		return []byte{}, err
	}
	xmlAlldta = append([]byte(xml.Header), xmlAlldta...)
	release := acquireToken(xmlAlldta)
	defer release()

	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		if attempt > 0 {
			time.Sleep(2 * time.Second)
		}
		body, err := postOnce(xmlAlldta)
		if err == nil {
			return body, nil
		}
		lastErr = err
	}
	return []byte{}, lastErr
}

func postOnce(xmlAlldta []byte) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), fncApndix.Sbrtmo)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, fncApndix.Sbrurl, bytes.NewReader(xmlAlldta))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "text/xml")
	rspAlldta, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer rspAlldta.Body.Close()
	fnlAlldta, err := io.ReadAll(rspAlldta.Body)
	if err != nil {
		return nil, err
	}
	if rspAlldta.StatusCode >= 500 && len(fnlAlldta) == 0 {
		return nil, fmt.Errorf("sabre http %d", rspAlldta.StatusCode)
	}
	return fnlAlldta, nil
}

// Ambil pesan SOAP Fault dari respons (kosong kalau tidak ada)
var reFault = regexp.MustCompile(`(?s)<faultstring>(.*?)</faultstring>`)

func soapFault(raw []byte) string {
	if m := reFault.FindSubmatch(raw); m != nil {
		return string(m[1])
	}
	return ""
}
