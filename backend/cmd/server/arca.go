package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	fiscalfalso "pos/backend/internal/fiscal/adaptadores/falso"
	fiscalsqlite "pos/backend/internal/fiscal/adaptadores/sqlite"
	"pos/backend/internal/fiscal/adaptadores/wsaa"
	"pos/backend/internal/fiscal/adaptadores/wsfe"
	fiscaldominio "pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/shared/db"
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

// verificarEntornoARCA compara POS_ARCA con el entorno guardado en la base y lo
// fija si hace falta (T-PC6-16, ADR 0066). Un entorno incompatible corta el arranque.
func verificarEntornoARCA(ctx context.Context, base *db.Base, modo string, logger *slog.Logger) error {
	r, err := fiscalsqlite.VerificarEntornoARCA(ctx, base, modo, time.Now().UTC())
	if err != nil {
		if errors.Is(err, fiscaldominio.ErrEntornoARCA) {
			return &errInicio{mensaje: fiscaldominio.MensajeEntornoARCA(err), causa: err}
		}
		return err
	}
	if r.Registrado {
		logger.Info("entorno de ARCA fijado", "entorno", modo)
	}
	return nil
}
