package servicio

import (
	"context"
	"slices"
	"time"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// PagoDeVentaSinSistema es el pago digital de una venta sin sistema recién pasada. CobroElegido es el que marcó quien la pasó;
// Ninguno, que dijo que no es ninguno de los que había.
type PagoDeVentaSinSistema struct {
	PagoID, CuentaCobroID int64
	Medio                 string
	Monto                 dinero.Centavos
	Hora                  time.Time
	CobroElegido          *int64
	Ninguno               bool
}

// QuienPasa es quién pasa las ventas sin sistema, para la auditoría.
type QuienPasa struct{ UsuarioID, AutorizadoPor, DispositivoID int64 }

// Por qué un pago sin sistema no se une solo (pago_sin_union).
const (
	motivoNinguno      = "NINGUNO"
	motivoVarios       = "VARIOS"
	motivoNoDisponible = "NO_DISPONIBLE"
)

// EsperaCobro dice si un pago de esa cuenta tiene que esperar su cobro. Una terminal que no es de Mercado Pago no tiene cobro
// que esperar: es una tarjeta a mano como cualquiera (RN-28.6).
func (s *Servicio) EsperaCobro(ctx context.Context, q db.Ejecutor, cuentaID int64, tarjeta bool) (bool, error) {
	c, ok, err := s.repo.ObtenerCuenta(ctx, q, cuentaID)
	return !tarjeta || !ok || c.VerCobros, err
}

func (s *Servicio) pagoPorPasar(cuentaID int64, medio string, monto dinero.Centavos, hora time.Time) dominio.PagoTransferenciaManual {
	return dominio.PagoTransferenciaManual{CuentaCobroID: cuentaID, Medio: medio, Monto: monto, InicioCobro: hora, CreadoEn: s.ahora()}
}

// CobrosParaVentaSinSistema son los cobros recibidos que pueden ser esa venta, antes de pasarla.
func (s *Servicio) CobrosParaVentaSinSistema(ctx context.Context, q db.Ejecutor, cuentaID int64, medio string, monto dinero.Centavos, hora time.Time) ([]dominio.CobroRecibido, error) {
	return s.repo.CandidatosSinSistema(ctx, q, s.pagoPorPasar(cuentaID, medio, monto, hora), s.ventanaVinculo)
}

// CobroSeguroSinSistema es el cobro al que esa venta se uniría sola al pasarla, 0 si ninguno. lote son las claves que se pasan
// juntas: si dos de ellas se disputan un cobro lo ve quien arma el lote.
func (s *Servicio) CobroSeguroSinSistema(ctx context.Context, q db.Ejecutor, cuentaID int64, medio string, monto dinero.Centavos, hora time.Time, lote []string) (int64, error) {
	return s.repo.CobroSeguroSinSistema(ctx, q, s.pagoPorPasar(cuentaID, medio, monto, hora), lote, s.ventanaVinculo)
}

// UnirVentasSinSistema decide qué pagos esperan y une los que no dejan dudas (RN-28.5 y 28.6). Va en la transacción que pasa las
// ventas, con todas ya guardadas: así dos ventas iguales no se reparten mal un solo cobro. No llama a Mercado Pago.
func (s *Servicio) UnirVentasSinSistema(ctx context.Context, tx db.Ejecutor, pagos []PagoDeVentaSinSistema, quien QuienPasa) error {
	ahora := s.ahora()
	var cuentas []int64
	retenidos := make([]PagoDeVentaSinSistema, 0, len(pagos))
	for _, p := range pagos {
		espera, err := s.EsperaCobro(ctx, tx, p.CuentaCobroID, p.Medio == "TARJETA")
		if err != nil {
			return err
		}
		if !espera {
			if _, err := s.repo.VincularTransferenciaManual(ctx, tx, p.PagoID, s.ventanaVinculo); err != nil {
				return err
			}
			continue
		}
		if err := s.repo.RetenerPago(ctx, tx, p.PagoID, ahora); err != nil {
			return err
		}
		retenidos = append(retenidos, p)
		if !slices.Contains(cuentas, p.CuentaCobroID) {
			cuentas = append(cuentas, p.CuentaCobroID)
		}
	}
	if err := s.aplicarElegidos(ctx, tx, retenidos, quien); err != nil {
		return err
	}
	for _, id := range cuentas {
		if _, err := s.repo.AplicarVinculos(ctx, tx, id, s.ventanaVinculo); err != nil {
			return err
		}
	}
	return s.resolverSinOpciones(ctx, tx)
}

// aplicarElegidos une lo que eligió quien pasa. Lo que no se puede unir a lo elegido, lo que «no es ninguno» y lo que tenía más
// de un cobro posible y quedó sin elegir no se une solo después: lo decide el Dueño (RN-28.5).
func (s *Servicio) aplicarElegidos(ctx context.Context, tx db.Ejecutor, pagos []PagoDeVentaSinSistema, quien QuienPasa) error {
	marcar := func(p PagoDeVentaSinSistema, motivo string) error {
		return s.repo.MarcarNoSeUneSolo(ctx, tx, p.PagoID, motivo, s.ahora())
	}
	// Antes de unir nada: es lo que vio quien pasó.
	elegidos := make([]PagoDeVentaSinSistema, 0, len(pagos))
	for _, p := range pagos {
		if p.CobroElegido != nil || p.Ninguno {
			elegidos = append(elegidos, p)
			continue
		}
		cobros, err := s.CobrosParaVentaSinSistema(ctx, tx, p.CuentaCobroID, p.Medio, p.Monto, p.Hora)
		if err != nil {
			return err
		}
		if len(cobros) > 1 {
			if err := marcar(p, motivoVarios); err != nil {
				return err
			}
		}
	}
	if len(elegidos) == 0 {
		return nil
	}
	abiertas, err := s.repo.TransferenciasAElegir(ctx, tx, s.ventanaVinculo)
	if err != nil {
		return err
	}
	usados := map[int64]bool{}
	for _, p := range elegidos {
		if p.CobroElegido == nil {
			if err := marcar(p, motivoNinguno); err != nil {
				return err
			}
			if err := s.auditarElegido(ctx, tx, p, nil, nil, false, quien); err != nil {
				return err
			}
			continue
		}
		id := *p.CobroElegido
		var (
			cobro *dominio.CobroRecibido
			otros []int64 // pagos que también esperaban ese cobro
		)
		for _, t := range abiertas {
			k := slices.IndexFunc(t.Candidatos, func(c dominio.CobroRecibido) bool { return c.ID == id })
			switch {
			case k < 0:
			case t.PagoID == p.PagoID:
				cobro = &t.Candidatos[k]
			default:
				otros = append(otros, t.PagoID)
			}
		}
		if cobro == nil || usados[id] {
			if err := marcar(p, motivoNoDisponible); err != nil {
				return err
			}
			if err := s.auditarElegido(ctx, tx, p, &id, otros, true, quien); err != nil {
				return err
			}
			continue
		}
		if err := s.repo.VincularCobroRecibido(ctx, tx, p.PagoID, id, cobro.IDExterno); err != nil {
			return err
		}
		usados[id] = true
		if err := s.auditarElegido(ctx, tx, p, &id, otros, false, quien); err != nil {
			return err
		}
	}
	return nil
}

// auditarElegido anota la decisión. noDisponible: ese cobro ya no estaba y el pago quedó sin unir.
func (s *Servicio) auditarElegido(ctx context.Context, tx db.Ejecutor, p PagoDeVentaSinSistema, cobro *int64, otros []int64, noDisponible bool, quien QuienPasa) error {
	detalle := map[string]any{"pago_id": p.PagoID, "monto_centavos": int64(p.Monto), "cuenta_cobro_id": p.CuentaCobroID, "cobro_recibido_id": cobro, "sin_sistema": true}
	if noDisponible {
		detalle["no_disponible"] = true
	}
	if len(otros) > 0 {
		detalle["pagos_que_lo_esperaban"] = otros
	}
	_, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{UsuarioID: quien.UsuarioID, AutorizadoPor: &quien.AutorizadoPor, DispositivoID: quien.DispositivoID,
		Accion: AccionTransferenciaElegida, Entidad: "pago", EntidadID: &p.PagoID, Detalle: detalle})
	return err
}

// EstadosSinSistema dice qué ventas quedaron unidas a su cobro y cuáles esperan.
func (s *Servicio) EstadosSinSistema(ctx context.Context, q db.Ejecutor, ventas []int64) (unidas, esperando map[int64]bool, err error) {
	return s.repo.EstadosSinSistema(ctx, q, ventas)
}
