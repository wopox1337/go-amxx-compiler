package engine

type rawEmissionStatus uint8

const (
	rawEmissionUnobserved rawEmissionStatus = iota
	rawEmissionAbsent
	rawEmissionPresent
)

// noteRawEmission is called by the translated #emit handler. The discovery
// pass and discarded procedure code do not contribute instructions to the
// output. In the write pass this is a conservative, compilation-wide flag:
// it does not try to determine the effect or final location of the opcode.
func noteRawEmission(tls *compilerContext) {
	if tls.observeRaw && tls.state.sc_status == statWRITE {
		tls.sawRawEmission = true
	}
}
