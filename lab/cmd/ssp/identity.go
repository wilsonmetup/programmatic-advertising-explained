// Cookie syncing: ogni SSP riconosce il lettore con un suo id; il buyeruid della DSP c'è solo se la sincronizzazione è riuscita.
package main

import (
	"fmt"
	"hash/fnv"
	"strings"
)

func digest(parts ...string) uint32 {
	h := fnv.New32a()
	h.Write([]byte(strings.Join(parts, "|")))
	return h.Sum32()
}

func localUserID(ssp, uid string) string {
	if uid == "" {
		return ""
	}
	return fmt.Sprintf("%s-%08x", strings.TrimPrefix(ssp, "ssp-"), digest(ssp, uid))
}

func synced(ssp, uid string, rate int) bool {
	return uid != "" && int(digest("sync", ssp, uid)%100) < rate
}
