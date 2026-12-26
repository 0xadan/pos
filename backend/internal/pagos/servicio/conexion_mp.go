package servicio

// T-NUE-68 (RF-07): cómo quedó la conexión de cada cuenta con Mercado Pago, anotada con las consultas que ya se
// hacen (no suma ninguna). Se escribe cuando cambia el estado o, igual, como mucho una vez por minuto.

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/db"
)

const cadaCuantoAnotarMP = time.Minute

type conexionAnotada struct {
	estado string
	cuando time.Time
}

// estadoConexion dice qué enseña una respuesta del token; "" = nada (sin internet, 429, respuesta rara).
func estadoConexion(err error) string {
	switch {
	case err == nil:
		return dominio.ConexionMPOK
	case errors.Is(err, dominio.ErrMPTokenRechazado):
		return dominio.ConexionMPRechazada
	}
	return ""
}

// anotarMP va fuera de toda transacción y no falla: es un dato para mostrar.
func (s *Servicio) anotarMP(ctx context.Context, cuentaID int64, err error) {
	estado := estadoConexion(err)
	if estado == "" {
		return
	}
	s.guardarConexion(ctx, cuentaID, estado, "", false)
}

// probadaMP es una prueba pedida desde la pantalla: se anota siempre y devuelve cómo quedó.
func (s *Servicio) probadaMP(ctx context.Context, cuentaID int64, cuit string, err error, antes dominio.ConexionMP) dominio.ConexionMP {
	estado := estadoConexion(err)
	if estado == "" {
		return antes
	}
	ahora := s.guardarConexion(ctx, cuentaID, estado, cuit, true)
	antes.Estado, antes.ProbadaEn = estado, &ahora
	if estado == dominio.ConexionMPOK {
		antes.UltimaOK = &ahora
	}
	if cuit != "" {
		antes.CUIT = cuit
	}
	return antes
}

func (s *Servicio) guardarConexion(ctx context.Context, cuentaID int64, estado, cuit string, siempre bool) time.Time {
	ahora := s.reloj.Ahora().UTC()
	s.muConexion.Lock()
	defer s.muConexion.Unlock()
	if u, ok := s.conexion[cuentaID]; ok && !siempre && u.estado == estado && ahora.Sub(u.cuando) < cadaCuantoAnotarMP {
		return ahora
	}
	ctx = context.WithoutCancel(ctx)
	if err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		return s.repo.AnotarConexionMP(ctx, tx, cuentaID, estado, cuit, ahora)
	}); err != nil {
		slog.ErrorContext(ctx, "pagos: no se pudo anotar la conexión con Mercado Pago", "cuenta_id", cuentaID, "error", err)
		return ahora
	}
	s.conexion[cuentaID] = conexionAnotada{estado, ahora}
	return ahora
}

// CuentaParaRevisar es una cuenta de Mercado Pago que no puede cobrar hasta que el Dueño la arregle.
type CuentaParaRevisar struct {
	ID     int64
	Nombre string
}

// CuentasMPParaRevisar son las cuentas activas cuyo token Mercado Pago rechazó la última vez, o que no se puede
// descifrar. No consulta a Mercado Pago.
func (s *Servicio) CuentasMPParaRevisar(ctx context.Context) ([]CuentaParaRevisar, error) {
	out := []CuentaParaRevisar{}
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		cuentas, err := s.repo.ListarCuentas(ctx, q, false, "")
		if err != nil {
			return err
		}
		for _, c := range cuentas {
			if c.Tipo != dominio.TipoCuentaMP {
				continue
			}
			mal := c.Conexion.Estado == dominio.ConexionMPRechazada
			if !mal {
				_, err := s.repo.LeerTokenMP(ctx, q, c.ID)
				mal = errors.Is(err, cifrado.ErrSecretoDanado) || errors.Is(err, cifrado.ErrFormatoCifrado)
				if err != nil && !mal {
					return err
				}
			}
			if mal {
				out = append(out, CuentaParaRevisar{c.ID, c.Nombre})
			}
		}
		return nil
	})
	return out, err
}
