//go:build !windows

package shell

import "errors"

func RegisterClassic(string) error {
	return errors.New("Windows shell registration is only supported on Windows")
}

func UnregisterClassic() error {
	return errors.New("Windows shell registration is only supported on Windows")
}
