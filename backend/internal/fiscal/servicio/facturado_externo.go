package servicio

import (
	"context"
	"slices"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
)

// Lo facturado fuera del sistema (T-NUE-102, RF-11, RN-02): configuración que carga el Dueño y suma al tope.

const entidadFacturadoExterno = "facturado_externo"

// MesExterno es un mes cargado; Cuenta dice si entra hoy en la ventana del tope.
type MesExterno struct {
	Mes    string
	Monto  dinero.Centavos
	Cuenta bool
}

// FacturadoExternoCuit es lo cargado de un CUIT y los meses que hoy cuentan.
type FacturadoExternoCuit struct {
	CUIT               string
	DesdeMes, HastaMes string
	Meses              []MesExterno
	TotalEnVentana     dinero.Centavos
}

func (s *Servicio) cuitExistente(ctx context.Context, q db.Ejecutor, cuit string) error {
	_, ok, err := s.repo.ObtenerFiscal(ctx, q, cuit)
	if err == nil && !ok {
		err = dominio.ErrCuitNoExiste
	}
	return err
}

func (s *Servicio) mesesDelTope() (desde, hasta string, err error) {
	return dominio.MesesDelTope(dominio.VentanaTope(s.ahora()))
}

// FacturadoExterno lista lo cargado de un CUIT.
func (s *Servicio) FacturadoExterno(ctx context.Context, cuit string) (FacturadoExternoCuit, error) {
	out := FacturadoExternoCuit{CUIT: cuit, Meses: []MesExterno{}}
	var err error
	if out.DesdeMes, out.HastaMes, err = s.mesesDelTope(); err != nil {
		return out, err
	}
	err = s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		if err := s.cuitExistente(ctx, q, cuit); err != nil {
			return err
		}
		l, err := s.repo.ListarFacturadoExterno(ctx, q, cuit)
		if err != nil {
			return err
		}
		for _, f := range l {
			m := MesExterno{Mes: f.Mes, Monto: f.Monto, Cuenta: f.Mes >= out.DesdeMes && f.Mes <= out.HastaMes}
			if m.Cuenta {
				out.TotalEnVentana += m.Monto
			}
			out.Meses = append(out.Meses, m)
		}
		return nil
	})
	return out, err
}

// buscarMes devuelve lo cargado de un CUIT y mes; nil si no hay.
func (s *Servicio) buscarMes(ctx context.Context, q db.Ejecutor, cuit, mes string) (*dominio.FacturadoExterno, error) {
	l, err := s.repo.ListarFacturadoExterno(ctx, q, cuit)
	if err != nil {
		return nil, err
	}
	i := slices.IndexFunc(l, func(f dominio.FacturadoExterno) bool { return f.Mes == mes })
	if i < 0 {
		return nil, nil
	}
	return &l[i], nil
}

// GuardarFacturadoExterno da de alta o cambia el total de un mes, con PIN del Dueño y auditoría (RN-21). Repetir el mismo
// monto no escribe ni audita.
func (s *Servicio) GuardarFacturadoExterno(ctx context.Context, cuit, mes string, monto dinero.Centavos, pin registro.Secreto) (MesExterno, error) {
	desde, hasta, err := s.mesesDelTope()
	if err != nil {
		return MesExterno{}, err
	}
	if err := dominio.ValidarFacturadoExterno(mes, monto, hasta); err != nil {
		return MesExterno{}, err
	}
	disp, operadorID, duenoID, err := s.verificarPIN(ctx, pin)
	if err != nil {
		return MesExterno{}, err
	}
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if err := s.cuitExistente(ctx, tx, cuit); err != nil {
			return err
		}
		antes, err := s.buscarMes(ctx, tx, cuit, mes)
		if err != nil || (antes != nil && antes.Monto == monto) {
			return err
		}
		id, err := s.repo.GuardarFacturadoExterno(ctx, tx, dominio.FacturadoExterno{CUIT: cuit, Mes: mes, Monto: monto}, s.ahora())
		if err != nil {
			return err
		}
		d := map[string]any{"accion": "facturado_externo_alta", "cuit": cuit, "mes": mes, "monto_centavos": int64(monto)}
		if antes != nil {
			d["accion"], d["monto_anterior_centavos"] = "facturado_externo_cambiado", int64(antes.Monto)
		}
		return s.auditarEntidad(ctx, tx, disp, operadorID, duenoID, entidadFacturadoExterno, &id, d)
	})
	if err != nil {
		return MesExterno{}, err
	}
	return MesExterno{Mes: mes, Monto: monto, Cuenta: mes >= desde}, nil
}

// BorrarFacturadoExterno saca un mes cargado, con PIN del Dueño y auditoría (RN-21).
func (s *Servicio) BorrarFacturadoExterno(ctx context.Context, cuit, mes string, pin registro.Secreto) error {
	disp, operadorID, duenoID, err := s.verificarPIN(ctx, pin)
	if err != nil {
		return err
	}
	return s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if err := s.cuitExistente(ctx, tx, cuit); err != nil {
			return err
		}
		antes, err := s.buscarMes(ctx, tx, cuit, mes)
		if err != nil {
			return err
		}
		if antes == nil {
			return dominio.ErrFacturadoExternoNoExiste
		}
		if err := s.repo.BorrarFacturadoExterno(ctx, tx, antes.ID); err != nil {
			return err
		}
		return s.auditarEntidad(ctx, tx, disp, operadorID, duenoID, entidadFacturadoExterno, &antes.ID, map[string]any{
			"accion": "facturado_externo_borrado", "cuit": cuit, "mes": mes, "monto_anterior_centavos": int64(antes.Monto),
		})
	})
}

// MarcarSinFacturadoExterno guarda que un CUIT no facturó nada fuera del sistema, con PIN del Dueño y auditoría (RN-21).
// Solo apaga el aviso de «Hoy»; después se puede cargar un mes igual. Repetirlo no audita.
func (s *Servicio) MarcarSinFacturadoExterno(ctx context.Context, cuit string, pin registro.Secreto) error {
	disp, operadorID, duenoID, err := s.verificarPIN(ctx, pin)
	if err != nil {
		return err
	}
	return s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if err := s.cuitExistente(ctx, tx, cuit); err != nil {
			return err
		}
		cambio, err := s.repo.MarcarSinFacturadoExterno(ctx, tx, cuit)
		if err != nil || !cambio {
			return err
		}
		return s.auditarEntidad(ctx, tx, disp, operadorID, duenoID, entidadFacturadoExterno, nil,
			map[string]any{"accion": "facturado_externo_nada", "cuit": cuit})
	})
}

// FaltanteTope es lo que falta cargar de un CUIT activo para que su tope sea confiable.
type FaltanteTope struct {
	CUIT, RazonSocial      string
	FaltaTope, FaltaAfuera bool
}

// FaltantesTope lista los CUIT activos sin tope vigente o sin lo facturado afuera (D10).
func (s *Servicio) FaltantesTope(ctx context.Context) ([]FaltanteTope, error) {
	var out []FaltanteTope
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		c, err := s.calcular(ctx, q)
		if err != nil {
			return err
		}
		sinAfuera, err := s.repo.CuitsSinFacturadoExterno(ctx, q)
		if err != nil {
			return err
		}
		for _, x := range c.cuits {
			f := FaltanteTope{CUIT: x.CUIT, RazonSocial: x.RazonSocial, FaltaTope: x.TopeAnualCentavos == nil, FaltaAfuera: slices.Contains(sinAfuera, x.CUIT)}
			if f.FaltaTope || f.FaltaAfuera {
				out = append(out, f)
			}
		}
		return nil
	})
	return out, err
}
