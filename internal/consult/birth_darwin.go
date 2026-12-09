package consult

import (
	"os"

	"golang.org/x/sys/unix"
)

// birthTime returns an open file's birth time in nanoseconds since the
// epoch, or 0 when the system cannot report it.
func birthTime(f *os.File) int64 {
	var st unix.Stat_t
	if unix.Fstat(int(f.Fd()), &st) != nil {
		return 0
	}
	return st.Btim.Nano()
}
