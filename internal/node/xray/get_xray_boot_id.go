package xray

import "strconv"

// GetXrayBootID returns a stable identity for an Xray process lifetime.
func GetXrayBootID(pid int, starttime uint64) string {
	return strconv.Itoa(pid) + ":" + strconv.FormatUint(starttime, 10)
}
