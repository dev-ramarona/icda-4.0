package handlerFlight

// ============================================================
// Manifest check: settlement + file bukti dari station (GridFS bucket
// mnfest_mnffle). Station mengirim SETTLEMENT + file untuk satu atau
// beberapa kupon di flight yang sama -> status P. File disimpan selamanya,
// jadi ukurannya dibatasi (foto dikecilkan di browser sebelum dikirim).
// Jenis file dicek dari isinya, bukan hanya ekstensi. File hanya bisa
// dibuka lewat backend oleh user yang boleh melihat kasusnya.
// ============================================================

import (
	fncMnfsmr "backend/main/process/mnfsmr/function"
	mdlMnfsmr "backend/main/process/mnfsmr/model"
	handlerPublic "backend/public/handlers"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const (
	checkFileBytes  = 2 << 20 // per file
	checkFilesSend  = 5       // per kiriman
	checkFilesCase  = 10      // per kupon
	checkSubmitMax  = 200     // kupon per kiriman
	checkFileTimout = 2 * time.Minute
)

// Jenis file yang diterima: content type saat dibuka + inline / download
var checkFileKinds = map[string]struct {
	mime   string
	inline bool
}{
	"jpg": {"image/jpeg", true},
	"png": {"image/png", true},
	"pdf": {"application/pdf", true},
	"txt": {"text/plain; charset=utf-8", true},
	"eml": {"text/plain; charset=utf-8", true}, // email ditampilkan sebagai teks
	"msg": {"application/vnd.ms-outlook", false},
}

// fileKind: jenis file dari ekstensi + isi (magic bytes)
func fileKind(name string, head []byte) (string, bool) {
	ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(name)), ".")
	switch ext {
	case "jpg", "jpeg":
		return "jpg", bytes.HasPrefix(head, []byte{0xFF, 0xD8, 0xFF})
	case "png":
		return "png", bytes.HasPrefix(head, []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1A, '\n'})
	case "pdf":
		return "pdf", bytes.HasPrefix(head, []byte("%PDF-"))
	case "msg":
		return "msg", bytes.HasPrefix(head, []byte{0xD0, 0xCF, 0x11, 0xE0, 0xA1, 0xB1, 0x1A, 0xE1})
	case "txt", "eml":
		// Teks: tanpa byte NUL, dan UTF-8 / Latin-1 yang bisa dibaca
		if bytes.IndexByte(head, 0) >= 0 {
			return ext, false
		}
		return ext, utf8.Valid(head) || !bytes.ContainsAny(head, "\x01\x02\x03\x04\x05\x06\x07\x08")
	}
	return ext, false
}

var unsafeFileName = regexp.MustCompile(`[^A-Za-z0-9._ -]+`)

// Nama file aman untuk disimpan & header download
func safeFileName(name, kind string) string {
	base := strings.TrimSuffix(filepath.Base(name), filepath.Ext(name))
	base = strings.TrimSpace(unsafeFileName.ReplaceAllString(base, "_"))
	if base == "" {
		base = "file"
	}
	if len(base) > 80 {
		base = base[:80]
	}
	return base + "." + kind
}

func fileBucket() *mongo.GridFSBucket {
	return handlerPublic.Client.Database(handlerPublic.MongoDBName).
		GridFSBucket(options.GridFSBucket().SetName(fncMnfsmr.FileBucket))
}

type checkUpFile struct {
	name, kind string
	data       []byte
}

// readUpFiles membaca & memeriksa file kiriman (belum disimpan)
func readUpFiles(files []*multipart.FileHeader) ([]checkUpFile, error) {
	if len(files) > checkFilesSend {
		return nil, fmt.Errorf("up to %d files at once", checkFilesSend)
	}
	out := []checkUpFile{}
	for _, fh := range files {
		if fh.Size > checkFileBytes {
			return nil, fmt.Errorf("%s is larger than 2 MB. Compress it first", fh.Filename)
		}
		f, err := fh.Open()
		if err != nil {
			return nil, fmt.Errorf("%s cannot be read", fh.Filename)
		}
		data, err := io.ReadAll(io.LimitReader(f, checkFileBytes+1))
		f.Close()
		if err != nil {
			return nil, fmt.Errorf("%s cannot be read", fh.Filename)
		}
		if len(data) == 0 {
			return nil, fmt.Errorf("%s is empty", fh.Filename)
		}
		if len(data) > checkFileBytes {
			return nil, fmt.Errorf("%s is larger than 2 MB. Compress it first", fh.Filename)
		}
		head := data[:min(len(data), 8192)]
		kind, ok := fileKind(fh.Filename, head)
		if _, known := checkFileKinds[kind]; !known {
			return nil, fmt.Errorf("%s: only JPG, PNG, PDF, TXT, MSG and EML files are accepted", fh.Filename)
		}
		if !ok {
			return nil, fmt.Errorf("%s: the content is not a real %s file", fh.Filename, strings.ToUpper(kind))
		}
		out = append(out, checkUpFile{name: safeFileName(fh.Filename, kind), kind: kind, data: data})
	}
	return out, nil
}

// POST /flight/manifest-check/submit?tab= (multipart: key, cpn (berulang),
// settlement, file (berulang)). Station: kupon -> P.
func ManifestCheckSubmit(c *gin.Context) {
	acc, ok := checkScope(c)
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, checkFilesSend*checkFileBytes+1<<20)
	form, err := c.MultipartForm()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("send up to %d files of 2 MB", checkFilesSend)})
		return
	}
	key := strings.TrimSpace(first(form.Value["key"]))
	cpns := uniqueStrings(form.Value["cpn"])
	settle := cleanText(first(form.Value["settlement"]), checkTextMax)
	if key == "" || len(cpns) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "choose the coupons to answer"})
		return
	}
	if len(cpns) > checkSubmitMax {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("up to %d coupons at once", checkSubmitMax)})
		return
	}
	if settle == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "write the settlement"})
		return
	}
	files, err := readUpFiles(form.File["file"])
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	handlerPublic.SetLogTarget(c, acc.s.tab.Key+":"+key)
	ctx, cancel := context.WithTimeout(context.Background(), checkFileTimout)
	defer cancel()
	rows, err := loadCases(ctx, &acc, caseQuery{keys: []string{key}})
	if err != nil {
		manifestFail(c, err)
		return
	}
	targets := []*checkRow{}
	for _, cpn := range cpns {
		var r *checkRow
		for i := range rows {
			if rows[i].Cpn == cpn {
				r = &rows[i]
				break
			}
		}
		switch {
		case r == nil:
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("coupon %s is not a case on this flight, or outside your access", cpn)})
			return
		case !r.CanSubmit:
			c.JSON(http.StatusForbidden, gin.H{"error": fmt.Sprintf("coupon %s cannot be answered (needs SIGN from the admin, and not Clear yet)", cpn)})
			return
		case len(files) == 0 && len(r.Files) == 0:
			c.JSON(http.StatusBadRequest, gin.H{"error": "attach at least one supporting file"})
			return
		case len(r.Files)+len(files) > checkFilesCase:
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("coupon %s: up to %d files per coupon", cpn, checkFilesCase)})
			return
		}
		targets = append(targets, r)
	}

	user, stamp := checkUser(c), fncMnfsmr.NowStamp()
	bucket := fileBucket()
	refs := []mdlMnfsmr.MdlMnfchkFileref{}
	for _, f := range files {
		id, err := bucket.UploadFromStream(ctx, f.name, bytes.NewReader(f.data), options.GridFSUpload().
			SetMetadata(bson.M{"tabnme": acc.s.tab.Key, "prmkey": key, "filtyp": f.kind, "updtby": user}))
		if err != nil {
			for _, r := range refs {
				_ = bucket.Delete(ctx, r.Fileid)
			}
			manifestFail(c, err)
			return
		}
		refs = append(refs, mdlMnfsmr.MdlMnfchkFileref{Fileid: id, Filnme: f.name, Filsze: int64(len(f.data)),
			Filtyp: f.kind, Updtby: user, Updtme: stamp})
	}

	models := []mongo.WriteModel{}
	for _, r := range targets {
		set := flightFields(r)
		set["statck"], set["settle"], set["sbmtby"], set["sbmtme"] = mdlMnfsmr.CheckProcess, settle, user, stamp
		set["updtby"], set["updtme"] = user, stamp
		push := historyPush(mdlMnfsmr.MdlMnfchkHistry{Statck: mdlMnfsmr.CheckProcess, Actnck: "SUBMIT",
			Noteck: settle, Updtby: user, Updtme: stamp})
		if len(refs) > 0 {
			push["filelst"] = bson.M{"$each": refs}
		}
		models = append(models, mongo.NewUpdateOneModel().
			SetFilter(bson.M{"tabnme": acc.s.tab.Key, "prmkey": key, "cpnkey": r.Cpn}).
			SetUpdate(bson.M{"$set": set, "$push": push}))
	}
	coll := handlerPublic.Client.Database(handlerPublic.MongoDBName).Collection(fncMnfsmr.ChkCollection)
	res, err := coll.BulkWrite(ctx, models, options.BulkWrite().SetOrdered(false))
	if err != nil {
		manifestFail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"changed": res.ModifiedCount, "files": len(refs)})
}

func first(v []string) string {
	if len(v) == 0 {
		return ""
	}
	return v[0]
}

func uniqueStrings(v []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, s := range v {
		s = strings.TrimSpace(s)
		if s != "" && !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

// fileCase: kasus yang memakai file ini dan boleh dilihat user
func fileCase(ctx context.Context, acc *checkAccess, id bson.ObjectID) (*checkRow, *mdlMnfsmr.MdlMnfchkFileref, error) {
	checks, err := findChecks(ctx, bson.M{"tabnme": acc.s.tab.Key, "filelst.fileid": id}, false)
	if err != nil {
		return nil, nil, err
	}
	for _, ck := range checks {
		r, err := findCase(ctx, acc, ck.Prmkey, ck.Cpnkey)
		if errors.Is(err, errCaseHidden) {
			continue
		}
		if err != nil {
			return nil, nil, err
		}
		for i := range ck.Filelst {
			if ck.Filelst[i].Fileid == id {
				return &r, &ck.Filelst[i], nil
			}
		}
	}
	return nil, nil, errCaseHidden
}

// GET /flight/manifest-check/file/:id?tab=: buka file bukti
func ManifestCheckFile(c *gin.Context) {
	acc, ok := checkScope(c)
	if !ok {
		return
	}
	id, err := bson.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "file not found"})
		return
	}
	handlerPublic.SetLogTarget(c, acc.s.tab.Key+":"+id.Hex())
	ctx, cancel := context.WithTimeout(context.Background(), checkFileTimout)
	defer cancel()
	_, ref, err := fileCase(ctx, &acc, id)
	if err != nil {
		if errors.Is(err, errCaseHidden) {
			c.JSON(http.StatusNotFound, gin.H{"error": "file not found or outside your access"})
			return
		}
		manifestFail(c, err)
		return
	}
	stream, err := fileBucket().OpenDownloadStream(ctx, id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "file not found"})
		return
	}
	defer stream.Close()
	kind := checkFileKinds[ref.Filtyp]
	if kind.mime == "" {
		kind.mime, kind.inline = "application/octet-stream", false
	}
	disp := "attachment"
	if kind.inline {
		disp = "inline"
	}
	c.Header("Content-Type", kind.mime)
	c.Header("Content-Disposition", fmt.Sprintf(`%s; filename="%s"`, disp, safeFileName(ref.Filnme, ref.Filtyp)))
	c.Header("Content-Length", fmt.Sprint(stream.GetFile().Length))
	c.Header("Cache-Control", "private, no-store")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Content-Security-Policy", "sandbox; default-src 'none'; img-src 'self'; style-src 'unsafe-inline'")
	c.Status(http.StatusOK)
	if _, err := io.Copy(c.Writer, stream); err != nil {
		log.Printf("manifest file %s terputus: %v", id.Hex(), err)
	}
}

// POST /flight/manifest-check/file-delete?tab= body {key, cpn, id}
// Station (saat masih NC/P) atau admin melepas file dari kupon. File
// dihapus dari GridFS kalau tidak dipakai kupon lain.
func ManifestCheckFileDelete(c *gin.Context) {
	acc, ok := checkScope(c)
	if !ok {
		return
	}
	var body struct {
		Key string `json:"key"`
		Cpn string `json:"cpn"`
		ID  string `json:"id"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "nothing to delete"})
		return
	}
	id, err := bson.ObjectIDFromHex(body.ID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file not found"})
		return
	}
	handlerPublic.SetLogTarget(c, acc.s.tab.Key+":"+body.Key+":"+id.Hex())
	ctx, cancel := context.WithTimeout(context.Background(), checkFileTimout)
	defer cancel()
	r, err := findCase(ctx, &acc, body.Key, body.Cpn)
	if err != nil {
		caseFail(c, err)
		return
	}
	if !r.CanEdit && !r.CanSubmit {
		c.JSON(http.StatusForbidden, gin.H{"error": "files of a Clear case cannot be removed"})
		return
	}
	var name string
	for _, f := range r.Files {
		if f.ID == id.Hex() {
			name = f.Name
		}
	}
	if name == "" {
		c.JSON(http.StatusNotFound, gin.H{"error": "file not found on this coupon"})
		return
	}
	user, stamp := checkUser(c), fncMnfsmr.NowStamp()
	coll := handlerPublic.Client.Database(handlerPublic.MongoDBName).Collection(fncMnfsmr.ChkCollection)
	if _, err := coll.UpdateOne(ctx, bson.M{"tabnme": acc.s.tab.Key, "prmkey": body.Key, "cpnkey": body.Cpn},
		bson.M{"$pull": bson.M{"filelst": bson.M{"fileid": id}},
			"$set": bson.M{"updtby": user, "updtme": stamp},
			"$push": historyPush(mdlMnfsmr.MdlMnfchkHistry{Statck: r.Status, Actnck: "FILE",
				Noteck: "Removed file " + name, Updtby: user, Updtme: stamp})}); err != nil {
		manifestFail(c, err)
		return
	}
	if n, err := coll.CountDocuments(ctx, bson.M{"filelst.fileid": id}); err == nil && n == 0 {
		if err := fileBucket().Delete(ctx, id); err != nil {
			log.Printf("manifest file %s gagal dihapus: %v", id.Hex(), err)
		}
	}
	c.JSON(http.StatusOK, gin.H{"removed": name})
}
