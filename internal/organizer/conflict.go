package organizer

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type conflictResolver struct {
	reserved map[string]struct{}
}

func newConflictResolver() *conflictResolver {
	return &conflictResolver{}
}

func (r *conflictResolver) resolve(destinationDir, fileName string, dryRun bool) (string, error) {
	if fileName == "" || fileName == "." || fileName == ".." || filepath.Base(fileName) != fileName {
		return "", fmt.Errorf("invalid destination file name %q", fileName)
	}

	extension := filepath.Ext(fileName)
	baseName := strings.TrimSuffix(fileName, extension)

	for suffix := 0; ; suffix++ {
		candidateName := fileName
		if suffix > 0 {
			candidateName = fmt.Sprintf("%s_%d%s", baseName, suffix, extension)
		}

		candidatePath := filepath.Join(destinationDir, candidateName)
		key := filepath.Clean(candidatePath)
		if _, exists := r.reserved[key]; exists {
			continue
		}

		_, err := os.Lstat(candidatePath)
		switch {
		case err == nil:
			continue
		case errors.Is(err, os.ErrNotExist):
			if dryRun {
				if r.reserved == nil {
					r.reserved = make(map[string]struct{})
				}
				r.reserved[key] = struct{}{}
			}
			return candidatePath, nil
		default:
			return "", fmt.Errorf("check destination %q: %w", candidatePath, err)
		}
	}
}
