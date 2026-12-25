//go:build !windows

package personalize

import "errors"

func targetPath(string) (string, error) {
	return "", errors.New("permanent integration requires Windows. Use Export instead")
}
