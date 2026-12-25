package servicio

import (
	"context"
	"log/slog"
	"time"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/db"
)

// ConComisionInformada fija los números del aviso de comisión distinta de la cargada (RN-26). Sin esto rigen los de por defecto.
func (s *Servicio) ConComisionInformada(c dominio.ConfigComisionInformada) *Servicio {
	s.cfgInformada = c
	return s
}

// comisionesDe arma las filas de los pagos que informan su comisión y todavía no se anotaron.
func (s *Servicio) comisionesDe(ctx context.Context, q db.Ejecutor, cuentaID, mpUserID int64, pagos []dominio.PagoMP) ([]dominio.ComisionInformada, error) {
	var out []dominio.ComisionInformada
	for _, p := range pagos {
		if p.ComisionCentavos == nil {
			continue
		}
		intentoID, medio, err := s.repo.IntentoDeOrden(ctx, q, p.ExternalReference, p.OrderID)
		if err != nil {
			return nil, err
		}
		c, ok := dominio.InformadaDe(p, mpUserID, medio)
		if !ok {
			continue
		}
		if ya, err := s.repo.ComisionInformadaExiste(ctx, q, c.IDExterno); err != nil {
			return nil, err
		} else if ya {
			continue
		}
		c.CuentaCobroID = cuentaID
		if intentoID > 0 {
			c.IntentoCobroID = &intentoID
		}
		out = append(out, c)
	}
	return out, nil
}

// anotarComisiones guarda la comisión de los pagos que se acaban de leer, cada uno una sola vez.
func (s *Servicio) anotarComisiones(ctx context.Context, tx db.Ejecutor, cuentaID, mpUserID int64, pagos []dominio.PagoMP, ahora time.Time) error {
	filas, err := s.comisionesDe(ctx, tx, cuentaID, mpUserID, pagos)
	if err != nil {
		return err
	}
	for _, c := range filas {
		if err := s.repo.InsertarComisionInformada(ctx, tx, c, ahora); err != nil {
			return err
		}
	}
	return nil
}

// anotarComisionesVistas es anotarComisiones para la búsqueda de la caja, que se repite cada 2 s: solo abre una transacción
// si hay algo nuevo, y un error no frena el cobro.
func (s *Servicio) anotarComisionesVistas(ctx context.Context, cuentaID, mpUserID int64, pagos []dominio.PagoMP) {
	ctx = context.WithoutCancel(ctx)
	var nuevas []dominio.ComisionInformada
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) (err error) {
		nuevas, err = s.comisionesDe(ctx, q, cuentaID, mpUserID, pagos)
		return err
	})
	if err == nil && len(nuevas) > 0 {
		err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
			return s.anotarComisiones(ctx, tx, cuentaID, mpUserID, pagos, s.ahora())
		})
	}
	if err != nil {
		slog.WarnContext(ctx, "pagos: no se pudo anotar la comisión de los pagos vistos", "cuenta_cobro_id", cuentaID, "error", err)
	}
}

// compararComisiones compara lo que informó Mercado Pago con lo cargado, de una cuenta o de todas (cuentaID = 0). Una cuenta
// dada de baja no avisa: no admite comisiones nuevas.
func (s *Servicio) compararComisiones(ctx context.Context, q db.Ejecutor, cuentaID int64, tarifas []dominio.ComisionCobro) ([]dominio.ComparacionComision, error) {
	ahora := s.ahora()
	pagos, err := s.repo.ListarComisionesInformadas(ctx, q, cuentaID, ahora.AddDate(0, 0, -s.cfgInformada.Dias))
	if err != nil {
		return nil, err
	}
	out, err := dominio.CompararComisiones(pagos, tarifas, s.cfgInformada, ahora)
	if err != nil || len(out) == 0 {
		return out, err
	}
	cuentas, err := s.repo.ListarCuentas(ctx, q, true, "")
	if err != nil {
		return nil, err
	}
	porID := make(map[int64]dominio.CuentaCobro, len(cuentas))
	for _, c := range cuentas {
		porID[c.ID] = c
	}
	for i := range out {
		c := porID[out[i].CuentaCobroID]
		out[i].CuentaNombre = c.Nombre
		out[i].Avisar = out[i].Avisar && c.Activo
	}
	return out, nil
}

// ComisionesParaRevisar son las comisiones que se alejaron de la cargada, o que no están cargadas: el aviso de «Hoy» (RF-75).
func (s *Servicio) ComisionesParaRevisar(ctx context.Context) ([]dominio.ComparacionComision, error) {
	var out []dominio.ComparacionComision
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		tarifas, err := s.repo.ListarComisiones(ctx, q, 0)
		if err != nil {
			return err
		}
		todas, err := s.compararComisiones(ctx, q, 0, tarifas)
		if err != nil {
			return err
		}
		for _, c := range todas {
			if c.Avisar {
				out = append(out, c)
			}
		}
		return nil
	})
	return out, err
}
