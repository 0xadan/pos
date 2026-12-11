package main

import (
	"fmt"

	fiscalfalso "pos/backend/internal/fiscal/adaptadores/falso"
	"pos/backend/internal/fiscal/adaptadores/wsaa"
	fiscaldominio "pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/shared/reloj"
)

// Entorno de ARCA (POS_ARCA, T-PC3-01, RF-09). Sin definir, homologación.
const (
	arcaHomologacion = "homologacion"
	arcaProduccion   = "produccion"
	arcaFalso        = "falso"
)

// arcaDe lee POS_ARCA; cualquier valor desconocido corta el arranque.
func arcaDe(getenv func(string) string) (string, error) {
	modo := getenv("POS_ARCA")
	if modo == "" {
		return arcaHomologacion, nil
	}
	switch modo {
	case arcaHomologacion, arcaProduccion, arcaFalso:
		return modo, nil
	}
	return "", fmt.Errorf("POS_ARCA desconocido: %q (homologacion, produccion o falso)", modo)
}

// wsaaDe arma el puerto de WSAA según POS_ARCA: el real de homologación o
// producción, o el falso (desarrollo y pruebas).
func wsaaDe(modo string) fiscaldominio.WSAA {
	switch modo {
	case arcaFalso:
		return fiscalfalso.NuevoWSAA(reloj.Sistema{})
	case arcaProduccion:
		return wsaa.NuevoCliente(wsaa.URLProduccion)
	default:
		return wsaa.NuevoCliente(wsaa.URLHomologacion)
	}
}
