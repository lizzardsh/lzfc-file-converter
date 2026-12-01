//go:build windows

package shell

import (
	"errors"
	"fmt"
	"path/filepath"
	"syscall"

	"golang.org/x/sys/windows/registry"
)

var (
	shell32        = syscall.NewLazyDLL("shell32.dll")
	shChangeNotify = shell32.NewProc("SHChangeNotify")
)

const (
	shcneAssocChanged = 0x08000000
	shcnfIdList       = 0x0000
)

// RegisterClassic registers the per-user IExplorerCommand COM handler in HKCU
// as a zero-admin fallback for Windows 10 and the "Show more options" menu.
func RegisterClassic(dllPath string) error {
	absDLL, err := filepath.Abs(dllPath)
	if err != nil {
		return fmt.Errorf("resolve DLL path: %w", err)
	}
	return registerClassicAt(registry.CURRENT_USER, `Software\Classes`, absDLL, true)
}

// UnregisterClassic removes the per-user HKCU COM and shell verb registrations.
func UnregisterClassic() error {
	return unregisterClassicAt(registry.CURRENT_USER, `Software\Classes`, true)
}

func registerClassicAt(root registry.Key, classesPrefix, dllPath string, notify bool) error {
	inprocPath := classesPrefix + `\CLSID\` + CLSID + `\InprocServer32`
	k, _, err := registry.CreateKey(root, inprocPath, registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("create HKCU InprocServer32 key: %w", err)
	}
	if err := k.SetStringValue("", dllPath); err != nil {
		_ = k.Close()
		return fmt.Errorf("set InprocServer32 path: %w", err)
	}
	if err := k.SetStringValue("ThreadingModel", "Apartment"); err != nil {
		_ = k.Close()
		return fmt.Errorf("set ThreadingModel: %w", err)
	}
	_ = k.Close()

	for _, ext := range SupportedExtensions {
		verbPath := classesPrefix + `\SystemFileAssociations\` + ext + `\shell\LZFC`
		vk, _, err := registry.CreateKey(root, verbPath, registry.SET_VALUE)
		if err != nil {
			return fmt.Errorf("create verb key for %s: %w", ext, err)
		}
		err = vk.SetStringValue("ExplorerCommandHandler", CLSID)
		_ = vk.Close()
		if err != nil {
			return fmt.Errorf("set ExplorerCommandHandler for %s: %w", ext, err)
		}
	}

	if notify {
		notifyAssocChanged()
	}
	return nil
}

func unregisterClassicAt(root registry.Key, classesPrefix string, notify bool) error {
	var errs []error
	for _, ext := range SupportedExtensions {
		verbPath := classesPrefix + `\SystemFileAssociations\` + ext + `\shell\LZFC`
		if err := registry.DeleteKey(root, verbPath); err != nil && !errors.Is(err, registry.ErrNotExist) {
			errs = append(errs, fmt.Errorf("delete %s: %w", verbPath, err))
		}
	}

	inprocPath := classesPrefix + `\CLSID\` + CLSID + `\InprocServer32`
	if err := registry.DeleteKey(root, inprocPath); err != nil && !errors.Is(err, registry.ErrNotExist) {
		errs = append(errs, fmt.Errorf("delete InprocServer32: %w", err))
	}
	clsidPath := classesPrefix + `\CLSID\` + CLSID
	if err := registry.DeleteKey(root, clsidPath); err != nil && !errors.Is(err, registry.ErrNotExist) {
		errs = append(errs, fmt.Errorf("delete CLSID: %w", err))
	}

	if notify {
		notifyAssocChanged()
	}
	return errors.Join(errs...)
}

func notifyAssocChanged() {
	_, _, _ = shChangeNotify.Call(shcneAssocChanged, shcnfIdList, 0, 0)
}
