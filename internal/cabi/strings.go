package cabi

import "errors"

// CStringFor roots a NUL-terminated string in the invocation allocator where
// the ABI supports ownership. The caller still releases it with Xfree.
func CStringFor(tls *TLS, value string) (uintptr, error) {
	p := Xcalloc(tls, 1, uint64(len(value))+1)
	if p == 0 {
		return 0, errors.New("allocate compiler C string")
	}
	copy(GoBytes(p, len(value)), value)
	return p, nil
}
