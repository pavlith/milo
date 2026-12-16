package protocol

import (
	"encoding/hex"
	"strings"
)

func ValidIndexEpoch(epoch string) bool {
	if len(epoch) != 32 || strings.ToLower(epoch) != epoch {
		return false
	}
	_, err := hex.DecodeString(epoch)
	return err == nil
}

func (r IndexChangesRequest) Valid() bool {
	return r.After >= 0 && (ValidIndexEpoch(r.Epoch) || (r.Epoch == "" && r.After == 0))
}

func (p IndexChangesPage) ValidFor(owner string, req IndexChangesRequest) bool {
	if !req.Valid() || !ValidIndexEpoch(p.Epoch) || p.Items == nil || len(p.Items) > MaxIndexChanges {
		return false
	}
	var last int64
	if p.Epoch == req.Epoch {
		last = req.After
	}
	seen := map[ResourceRef]bool{}
	for _, item := range p.Items {
		if item.Sequence <= last || !item.Ref.Valid() || item.Ref.Owner != owner || seen[item.Ref] {
			return false
		}
		seen[item.Ref] = true
		last = item.Sequence
	}
	return true
}
