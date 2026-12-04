package handlerUser

import (
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// Filter "perlu perhatian" selalu mengabaikan data inactive dan memakai referensi aktif
func TestIssueFind(t *testing.T) {
	refs := accessRefs{
		activeRoles: []string{"RLE:A"},
		usedRoles:   []string{"RLE:A"},
		usedPermits: []string{"PMT:X:X:X:X"},
		usedFormats: []string{"FMT_Y"},
	}
	for sub, field := range map[string]string{"ACCOUNT": "role", "FORMAT": "key", "PERMIT": "key"} {
		f := issueFind(sub, refs)
		if f["status"] == nil {
			t.Errorf("%s: status filter missing", sub)
		}
		if _, ok := f[field].(bson.M)["$nin"]; !ok {
			t.Errorf("%s: want $nin on %s, got %v", sub, field, f)
		}
	}
	role := issueFind("ROLE", refs)
	if or, ok := role["$or"].(bson.A); !ok || len(or) != 2 {
		t.Errorf("ROLE: want 2 conditions (unused, no permits), got %v", role)
	}
	if len(issueFind("OTHER", refs)) != 0 {
		t.Errorf("unknown sub must give empty filter")
	}
}
