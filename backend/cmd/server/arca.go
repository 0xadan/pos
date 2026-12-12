package main

import (
	"fmt"

	fiscalfalso "pos/backend/internal/fiscal/adaptadores/falso"
	"pos/backend/internal/fiscal/adaptadores/wsaa"
	"pos/backend/internal/fiscal/adaptadores/wsfe"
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

// wsfeDe arma el puerto de WSFE según POS_ARCA: el real de homologación o producción, o el falso.
func wsfeDe(modo string) fiscaldominio.WSFE {
	switch modo {
	case arcaFalso:
		return fiscalfalso.NuevoWSFE()
	case arcaProduccion:
		return wsfe.NuevoCliente(wsfe.URLProduccion)
	default:
		return wsfe.NuevoCliente(wsfe.URLHomologacion)
	}
}

// urlsARCA devuelve las URL de WSAA y WSFEv1 que usa el modo (sin secretos); "falso" no sale a la red.
func urlsARCA(modo string) (urlWSAA, urlWSFE string) {
	switch modo {
	case arcaFalso:
		return "(falso, sin red)", "(falso, sin red)"
	case arcaProduccion:
		return wsaa.URLProduccion, wsfe.URLProduccion
	default:
		return wsaa.URLHomologacion, wsfe.URLHomologacion
	}
}
