package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"

	posdom "pos/backend/internal/pos/dominio"
)

// RF-53: recargos_cuotas.json, la tabla de recargos por cuotas que carga el Dueño.
type archivoRecargos struct {
	Cuotas posdom.TablaRecargos `json:"cuotas"`
}

// decodificarRecargosCuotas lee y valida el archivo.
func decodificarRecargosCuotas(b []byte) (posdom.TablaRecargos, error) {
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	var a archivoRecargos
	if err := dec.Decode(&a); err != nil {
		return nil, err
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, errors.New("datos después del objeto")
	}
	if a.Cuotas == nil {
		return nil, errors.New("falta la lista de cuotas")
	}
	return a.Cuotas.Validar()
}

func serializarRecargosCuotas(t posdom.TablaRecargos) ([]byte, error) {
	if t == nil {
		t = posdom.TablaRecargos{}
	}
	b, err := json.MarshalIndent(archivoRecargos{Cuotas: t}, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}
