//go:build !darwin && !linux

package consult

import "os"

// birthTime reports no birth time on systems where parle cannot read one, so
// cleanup keeps a recorded folder that it cannot tell from a replacement.
func birthTime(*os.File) int64 { return 0 }
