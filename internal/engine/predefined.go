package engine

import (
	"os"
	"time"

	libc "github.com/wopox1337/go-amxx-compiler/internal/cabi"
)

func inst_datetime_defines(tls *compilerContext) {
	var now time.Time
	if tls.reproducibility.Timestamp != nil {
		now = tls.reproducibility.Timestamp.UTC()
	} else {
		now = time.Now()
	}
	defineString(tls, "__DATE__", now.Format(`"01/02/2006"`))
	defineString(tls, "__TIME__", now.Format(`"15:04:05"`))
}

func defineString(tls *compilerContext, name, value string) {
	cName := compilerString(tls, name)
	defer libc.Xfree(tls.TLS, cName)
	cValue := compilerString(tls, value)
	defer libc.Xfree(tls.TLS, cValue)
	insert_subst(tls, cName, cValue, int32(len(name)))
}

func removeCompilerFile(tls *compilerContext, path uintptr) int32 {
	if tls.input != nil {
		return 0
	}
	if err := os.Remove(tls.hostPath(libc.GoString(path))); err != nil {
		return -1
	}
	return 0
}
