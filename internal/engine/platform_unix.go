//go:build darwin || linux || wasip1

package engine

type binaryOffset = int64

func (*compilerContext) hostPath(name string) string { return name }
