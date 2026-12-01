// Package cuit verifica la forma de una CUIT/CUIL argentina (RF-66).
//
// Normalizar solo verifica tres cosas: que queden 11 dígitos ASCII, que el
// resto sean guiones (en cualquier posición y cantidad; se sacan) y que el
// dígito verificador coincida. No valida prefijos (20, 23, 27, 30…; decisión
// del orquestador, T-PC1-05 b) ni recorta espacios: quien llama recorta si
// corresponde. Alcanza para los proveedores (resolución 6 de T-PC1-05).
//
// PC-3 (CUIT_RUBRO, CUIT emisora de RN-16) tiene que decidir si agrega una
// validación propia, por ejemplo de prefijos, antes de usarla para facturar.
package cuit

import "errors"

// ErrInvalido: no son 11 dígitos (con guiones opcionales) o el dígito
// verificador no coincide.
var ErrInvalido = errors.New("cuit inválida")

// pesos del dígito verificador sobre los diez primeros dígitos.
var pesos = [10]int{5, 4, 3, 2, 7, 6, 5, 4, 3, 2}

// Normalizar saca los guiones, exige 11 dígitos ASCII y verifica el dígito
// final: 11 − (suma mod 11); 11 → 0; 10 → ninguno sirve.
func Normalizar(s string) (string, error) {
	b := make([]byte, 0, 11)
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '-':
		case c >= '0' && c <= '9':
			b = append(b, c)
		default:
			return "", ErrInvalido
		}
	}
	if len(b) != 11 {
		return "", ErrInvalido
	}
	suma := 0
	for i, p := range pesos {
		suma += int(b[i]-'0') * p
	}
	dv := 11 - suma%11
	if dv == 11 {
		dv = 0
	}
	if dv == 10 || int(b[10]-'0') != dv {
		return "", ErrInvalido
	}
	return string(b), nil
}
