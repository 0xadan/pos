package servicio

import (
	"context"
	"strconv"
	"time"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
)

// CuentaTransferencia exige una cuenta MP activa, conectada, con token y que
// admita transferencia (T-PC2-05). No pide caja. No sale a la red.
func (s *Servicio) CuentaTransferencia(ctx context.Context, q db.Ejecutor, cuentaID int64) error {
	c, err := s.cuentaConectada(ctx, q, cuentaID)
	if err != nil {
		return err
	}
	if !c.AdmiteTransferencia {
		return dominio.ErrCuentaSinTransferencia
	}
	if _, err := strconv.ParseInt(*c.MPUserID, 10, 64); err != nil {
		return dominio.ErrCuentaSinMP
	}
	_, err = s.repo.LeerTokenMP(ctx, q, cuentaID)
	return err
}

// DestinoTransferencia es el alias de la cuenta o, si no tiene, su CVU; nunca el nombre. Vacío si no hay ninguno.
func (s *Servicio) DestinoTransferencia(ctx context.Context, q db.Ejecutor, cuentaID int64) (string, error) {
	c, err := s.cuentaActiva(ctx, q, cuentaID)
	switch {
	case err != nil:
		return "", err
	case c.Alias != nil && *c.Alias != "":
		return *c.Alias, nil
	case c.CVU != nil:
		return *c.CVU, nil
	}
	return "", nil
}

// CrearIntentoTransferencia guarda un intento Creado de transferencia (sin orden).
func (s *Servicio) CrearIntentoTransferencia(ctx context.Context, tx db.Ejecutor, ventaID, cuentaID int64, monto dinero.Centavos,
	vencimiento time.Duration, imprimir bool) (dominio.IntentoCobro, error) {
	return s.crearIntento(ctx, tx, ventaID, cuentaID, monto, vencimiento, imprimir, dominio.MedioIntentoTransferencia, "")
}

// IntentoPorPagoExterno lee el intento cuyo PAGO tiene ese ID externo.
func (s *Servicio) IntentoPorPagoExterno(ctx context.Context, q db.Ejecutor, idExterno string) (dominio.IntentoCobro, bool, error) {
	return s.repo.IntentoPorPagoExterno(ctx, q, idExterno)
}

// BuscarTransferencias busca en Mercado Pago las transferencias al CVU y los
// envíos entre cuentas de Mercado Pago (ADR 0115) por el monto del intento dentro de [desde, hasta], del más reciente al más viejo.
// Lee el token en su propia lectura: no usar dentro de una transacción.
func (s *Servicio) BuscarTransferencias(ctx context.Context, i dominio.IntentoCobro, desde, hasta time.Time) ([]dominio.PagoMP, error) {
	if s.pagosMP == nil {
		return nil, dominio.ErrMPSinConexion
	}
	var (
		token  registro.Secreto
		userID int64
	)
	err := s.base.EnLectura(context.WithoutCancel(ctx), func(q db.Ejecutor) error {
		c, err := s.cuentaConectada(ctx, q, i.CuentaCobroID)
		if err != nil {
			return err
		}
		if userID, err = strconv.ParseInt(*c.MPUserID, 10, 64); err != nil {
			return dominio.ErrCuentaSinMP
		}
		token, err = s.repo.LeerTokenMP(ctx, q, i.CuentaCobroID)
		return err
	})
	if err != nil {
		return nil, err
	}
	pagos, err := s.pagosMP.BuscarPagos(ctx, token, dominio.FiltroPagos{Desde: desde, Hasta: hasta, MontoSimulado: i.Monto})
	s.anotarMP(ctx, i.CuentaCobroID, err)
	if err != nil {
		return nil, err
	}
	s.anotarComisionesVistas(ctx, i.CuentaCobroID, userID, pagos)
	validos := make([]dominio.PagoMP, 0, len(pagos))
	for _, p := range pagos {
		if dominio.EsTransferenciaCVU(p, userID) || dominio.EsEnvioMP(p, userID) {
			validos = append(validos, p)
		}
	}
	return dominio.Candidatas(validos, i.Monto, desde, hasta), nil
}

// TransferenciasParecidas son los cobros por transferencia ya anotados que pueden ser la misma plata (RN-03, T-NUE-154).
func (s *Servicio) TransferenciasParecidas(ctx context.Context, q db.Ejecutor, b dominio.BusquedaParecidas) ([]dominio.TransferenciaParecida, error) {
	return s.repo.TransferenciasParecidas(ctx, q, b)
}
