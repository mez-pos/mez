package diskspace

import (
	"fmt"
	"strings"

	"golang.org/x/sys/windows"
)

func of(path string) (Space, error) {
	// A share's root must end in a backslash (\\server\share\), and one on
	// any folder does no harm.
	if !strings.HasSuffix(path, `\`) {
		path += `\`
	}
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return Space{}, fmt.Errorf("diskspace: %q: %w", path, err)
	}
	// The first is what this user may write, quotas counted; the last, free
	// for anyone, is not what mez can use.
	var free, total, totalFree uint64
	if err := windows.GetDiskFreeSpaceEx(p, &free, &total, &totalFree); err != nil {
		return Space{}, fmt.Errorf("diskspace: reading the disk under %q: %w", path, err)
	}
	return Space{Free: free, Total: total}, nil
}
