// RNF-04, RNF-02, T-PC1-04 (b), problema P2 del plan: costuras sin exportar
// del Hasheador para fijar la sal (golden, b8) y observar el cálculo de
// Argon2id (un solo cálculo a la vez, b9; "no calcula Argon2", b7 y b20).
// Solo existen en las pruebas.
//
// El Hasheador tiene que tener estos dos campos sin exportar:
//
//	aleatorio io.Reader // fuente de la sal; por defecto crypto/rand.Reader
//	calcular  FuncArgon2 // el cálculo; por defecto argon2.IDKey de x/crypto
//
// y llamar a calcular con el semáforo tomado (contrato 7 de RequierePIN).
package usuarios

import "io"

// FuncArgon2 tiene la firma de argon2.IDKey (golang.org/x/crypto/argon2).
type FuncArgon2 = func(clave, sal []byte, pasadas, memoriaKiB uint32, hilos uint8, largo uint32) []byte

// CambiarAleatorio hace que h saque la sal de r.
func CambiarAleatorio(h *Hasheador, r io.Reader) { h.aleatorio = r }

// EnvolverCalculo reemplaza el cálculo de Argon2id de h por envolver(actual).
// Se llama antes de usar h.
func EnvolverCalculo(h *Hasheador, envolver func(FuncArgon2) FuncArgon2) {
	h.calcular = envolver(h.calcular)
}
