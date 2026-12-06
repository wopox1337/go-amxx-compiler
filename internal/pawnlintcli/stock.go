package pawnlintcli

import (
	"fmt"
	"path/filepath"

	"github.com/wopox1337/go-amxx-compiler/internal/pawnlint"
)

// The user opts into a fixed compiler model for this invocation. Read only
// headers requested by the existing SDK proof. The proof, not the directory
// name or this loader, decides whether the bytes are an approved version.
func openStockIncludes(path string) (*pawnlint.StockIncludes, func() error, error) {
	sdk, err := openProject(path)
	if err != nil {
		return nil, nil, fmt.Errorf("open --stock-amxx-include: %w", err)
	}
	snapshot := make(map[string][]byte)
	read := func(name string) ([]byte, bool) {
		if filepath.Base(name) != name || filepath.Ext(name) != ".inc" {
			return nil, false
		}
		if data, found := snapshot[name]; found {
			return data, data != nil
		}
		data, err := sdk.read(name, 512<<10)
		if err != nil {
			data = nil
		}
		snapshot[name] = data
		return data, err == nil
	}
	return &pawnlint.StockIncludes{
		SDK:               pawnlint.StockAMXX1105490,
		NoImplicitPrefix:  true,
		NoExternalSymbols: true,
		ReadResolved:      read,
	}, sdk.dir.Close, nil
}
