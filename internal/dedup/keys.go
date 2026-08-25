package dedup

import (
	"strconv"
	"strings"

	"github.com/cespare/xxhash/v2"
)

func Fingerprint(parts ...string) uint64 {
	joined := strings.Join(parts, "\x1f")
	return xxhash.Sum64String(joined)
}

func TaskKey(container, bay, slot string) uint64 {
	return Fingerprint(container, bay, slot)
}

func TaskKeyText(container, bay, slot string) string {
	return strings.Join([]string{container, bay, slot}, "|")
}

func ParseTaskKeyText(value string) (container, bay, slot string) {
	parts := strings.Split(value, "|")
	if len(parts) != 3 {
		return "", "", ""
	}
	return parts[0], parts[1], parts[2]
}

func SeqKey(seq int64) uint64 {
	return Fingerprint("seq", strconv.FormatInt(seq, 10))
}
