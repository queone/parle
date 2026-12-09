package consult

import (
	"os"

	"golang.org/x/sys/unix"
)

// birthTime returns an open file's birth time in nanoseconds since the
// epoch, or 0 when the filesystem does not report one.
func birthTime(f *os.File) int64 {
	var st unix.Statx_t
	if unix.Statx(int(f.Fd()), "", unix.AT_EMPTY_PATH, unix.STATX_BTIME, &st) != nil || st.Mask&unix.STATX_BTIME == 0 {
		return 0
	}
	return st.Btime.Sec*1e9 + int64(st.Btime.Nsec)
}
