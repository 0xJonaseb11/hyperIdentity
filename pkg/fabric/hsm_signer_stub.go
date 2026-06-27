//go:build !hsm

package fabric

import "fmt"

func newHSMSigner(cfg HSMConfig) (func([]byte) ([]byte, error), func() error, error) {
	return nil, nil, fmt.Errorf("HSM signing requires building with -tags=hsm (library=%s)", cfg.LibraryPath)
}
