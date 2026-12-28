// Package cableado revisa lo que el arranque conecta a mano en cada servicio.
package cableado

import (
	"reflect"
	"slices"
)

// SinConectar devuelve el nombre de cada campo de un *struct que puede ser una dependencia (puerto, función, puntero o
// lista) y quedó en nil. ignorar son los campos que son estado propio o que en nil significan algo a propósito. Así, una
// dependencia opcional nueva aparece sola si alguien se olvida de conectarla en cmd/server.
func SinConectar(servicio any, ignorar ...string) []string {
	v := reflect.ValueOf(servicio).Elem()
	var out []string
	for i := range v.NumField() {
		switch v.Field(i).Kind() {
		case reflect.Interface, reflect.Func, reflect.Pointer, reflect.Slice:
			if n := v.Type().Field(i).Name; v.Field(i).IsNil() && !slices.Contains(ignorar, n) {
				out = append(out, n)
			}
		}
	}
	return out
}
