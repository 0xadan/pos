package servicio

import (
	"context"
	"slices"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/sesion"
)

// AccionLoteControlado es controlar un lote de tarjeta después del cierre, o cerrarlo con diferencia (RN-21, sin PIN,
// solo el Dueño).
const AccionLoteControlado = "LOTE_CONTROLADO"

// controladosMax es cuántos lotes ya resueltos se muestran, los últimos.
const controladosMax = 100

type detalleControlLote struct {
	CuentaCobroID      int64           `json:"cuenta_cobro_id"`
	Nombre             string          `json:"nombre"` // de la cuenta
	Lote               string          `json:"lote"`
	EsperadoCentavos   dinero.Centavos `json:"esperado_centavos"`
	DeclaradoCentavos  dinero.Centavos `json:"declarado_centavos"`
	DiferenciaCentavos dinero.Centavos `json:"diferencia_centavos"`
	Cerrado            bool            `json:"cerrado"`
	Nota               string          `json:"nota,omitempty"`
	Conciliaciones     []int64         `json:"conciliaciones"`
}

// ConControlarLotes conecta la opción «Controlar lotes de tarjeta» (controlar_lotes, ADR 0132). Apagada no se piden lote ni
// cupón, y no hay lotes en el Cierre Z, en Cobros ni en Hoy; lo ya guardado queda y vuelve a verse al prenderla.
func (s *Servicio) ConControlarLotes(f func() bool) *Servicio {
	s.controlarLotes = f
	return s
}

func (s *Servicio) controlaLotes() bool { return s.controlarLotes == nil || s.controlarLotes() }

// sinLotes saca los lotes del turno abierto cuando no se controlan: quedan los totales por medio y cuenta.
func (s *Servicio) sinLotes(r *dominio.ResumenTurno) {
	if s.controlaLotes() {
		return
	}
	r.LotesTarjeta = []dominio.LoteTarjetaEsperado{}
	for i := range r.VentasDetalle {
		r.VentasDetalle[i].Lotes = []string{}
	}
}

func (s *Servicio) juntarLotes(ctx context.Context, q db.Ejecutor, conPagos bool) ([]dominio.LoteTarjeta, error) {
	cierres, err := s.repo.CierresDeLotes(ctx, q, conPagos)
	if err != nil || len(cierres) == 0 {
		return nil, err
	}
	controles, err := s.repo.ControlesDeLotes(ctx, q)
	if err != nil {
		return nil, err
	}
	return dominio.JuntarLotes(cierres, controles), nil
}

// LotesTarjeta devuelve los lotes por controlar, el más viejo primero, y los últimos ya resueltos (RN-22). No escribe nada.
func (s *Servicio) LotesTarjeta(ctx context.Context) (dominio.LotesTarjeta, error) {
	out := dominio.LotesTarjeta{PorControlar: []dominio.LoteTarjeta{}, Controlados: []dominio.LoteTarjeta{}}
	if !s.controlaLotes() {
		return out, nil
	}
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		var err error
		if out.HuboLotes, err = s.repo.HuboLotes(ctx, q); err != nil {
			return err
		}
		lotes, err := s.juntarLotes(ctx, q, true)
		if err != nil {
			return err
		}
		for _, l := range lotes {
			if l.PorControlar {
				out.PorControlar = append(out.PorControlar, l)
			} else {
				out.Controlados = append(out.Controlados, l)
			}
		}
		return nil
	})
	if err != nil {
		return dominio.LotesTarjeta{}, err
	}
	slices.Reverse(out.Controlados)
	out.Controlados = out.Controlados[:min(len(out.Controlados), controladosMax)]
	return out, nil
}

// ControlarLote anota el total de la liquidación de un lote (RN-22, ADR 0130). No toca el Cierre Z, la caja ni las facturas.
// Los cierres tienen que ser todos los del lote en este momento; si no, ErrLoteCambio. Repetir lo último anotado no agrega nada.
func (s *Servicio) ControlarLote(ctx context.Context, p dominio.PedidoControlLote) (dominio.ResultadoControlLote, error) {
	disp, ok := sesion.DispositivoDe(ctx)
	if !ok {
		return dominio.ResultadoControlLote{}, ErrSinDispositivo
	}
	var out dominio.ResultadoControlLote
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		lote, err := s.loteDe(ctx, tx, p.Conciliaciones)
		if err != nil {
			return err
		}
		c, err := dominio.NuevoControl(lote, p)
		if err != nil {
			return err
		}
		if lote.Control != nil && c.EsElMismo(*lote.Control) {
			out = dominio.ResultadoControlLote{Lote: lote, Repetido: true}
			return nil
		}
		usuario, err := s.repo.DuenoConPIN(ctx, tx)
		if err != nil {
			return err
		}
		c.UsuarioID, c.CreatedAt = operador.ID(ctx, usuario), s.ahoraMs()
		id, err := s.repo.InsertarControlLote(ctx, tx, c)
		if err != nil {
			return err
		}
		if _, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{
			UsuarioID: c.UsuarioID, DispositivoID: disp.ID, Accion: AccionLoteControlado, Entidad: "control_lote", EntidadID: &id,
			Detalle: detalleControlLote{CuentaCobroID: c.CuentaCobroID, Nombre: lote.CuentaNombre, Lote: c.Lote,
				EsperadoCentavos: c.EsperadoCentavos, DeclaradoCentavos: c.DeclaradoCentavos, DiferenciaCentavos: c.DiferenciaCentavos,
				Cerrado: c.Cerrado, Nota: c.Nota, Conciliaciones: c.Conciliaciones},
		}); err != nil {
			return err
		}
		out.Lote, err = s.loteDe(ctx, tx, c.Conciliaciones)
		return err
	})
	if err != nil {
		return dominio.ResultadoControlLote{}, err
	}
	return out, nil
}

// loteDe devuelve el lote formado exactamente por esos cierres.
func (s *Servicio) loteDe(ctx context.Context, q db.Ejecutor, ids []int64) (dominio.LoteTarjeta, error) {
	lotes, err := s.juntarLotes(ctx, q, true)
	if err != nil {
		return dominio.LoteTarjeta{}, err
	}
	pedidos := slices.Compact(slices.Sorted(slices.Values(ids)))
	for _, l := range lotes {
		propios := 0
		for _, c := range l.Cierres {
			if slices.Contains(pedidos, c.ConciliacionID) {
				propios++
			}
		}
		switch {
		case propios == 0:
			continue
		case propios == len(l.Cierres) && propios == len(pedidos):
			return l, nil
		}
		return dominio.LoteTarjeta{}, dominio.ErrLoteCambio
	}
	return dominio.LoteTarjeta{}, dominio.ErrLoteNoExiste
}

// avisoLotes avisa de los lotes que llevan días sin controlar (RF-75); los días salen de salud.json.
func (s *Servicio) avisoLotes(ctx context.Context) (*dominio.Aviso, error) {
	if !s.controlaLotes() {
		return nil, nil
	}
	dias := dominio.ConfigSaludPorDefecto().LotesDias
	if s.salud != nil && s.salud.cfg.LotesDias > 0 {
		dias = s.salud.cfg.LotesDias
	}
	lotes, err := s.juntarLotes(ctx, s.base.Lector(), false)
	if err != nil {
		return nil, err
	}
	return dominio.AvisoLotes(lotes, dias, s.reloj.Ahora()), nil
}
