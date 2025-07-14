package cachekeys

import (
	"bytes"
	"encoding/gob"
	"log"

	"github.com/cespare/xxhash/v2"
)

func HashFilter(v interface{}) uint64 {
	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	err := enc.Encode(v)
	if err != nil {
		log.Fatalf("Failed to encode filter for hashing: %v", err)
	}
	return xxhash.Sum64(buf.Bytes())
}

var DefaultCost = 1
