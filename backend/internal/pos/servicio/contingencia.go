package servicio

import (
	"context"
	"errors"
	"time"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/solicitud"
)

// Pasar a la caja las ventas hechas sin sistema (RF-95, RN-28, ADR 0149).

// AccionVentasContingenciaPasadas: con un Cajero, con el PIN del Dueño (RN-21).
const AccionVentasContingenciaPasadas = "VENTAS_CONTINGENCIA_PASADAS"

// maxCelular es el largo máximo del nombre con que la app se identifica al avisar lo que le falta pasar.
const maxCelular = 100

// VentaSinSistemaPrevia es una venta ya pasada, con su huella.
type VentaSinSistemaPrevia struct {
	VentaID, NumeroTicket int64
	Huella                string
}

// ProductoVendido es un producto tal como está hoy en el catálogo, aunque esté dado de baja.
type ProductoVendido struct {
	RubroID     int64
	Costo       dinero.Centavos
	CostoReal   bool
	PrecioVenta *dinero.Centavos
	PrecioKg    *dinero.Centavos
}

// PaseContingencia es quién pasó una venta sin sistema.
type PaseContingencia struct {
	VentaID       int64
	Huella        string
	SinComprobar  bool
	PasadaPor     int64
	AutorizadoPor *int64 // nil: la pasó el Dueño
	PasadaEn      time.Time
}

// VentaPendiente es una venta que un celular todavía tiene sin pasar.
type VentaPendiente struct {
	Clave         string
	Hora          time.Time
	Total         dinero.Centavos
	CuentaCobroID *int64
}

// CelularConVentas es lo que le falta pasar a un celular (RN-28.9).
type CelularConVentas struct {
	Nombre    string
	Cantidad  int
	Total     dinero.Centavos
	Desde     time.Time
	AvisadoEn time.Time
}

// AvisoCelulares es lo que el Cierre Z dice de los celulares. No frena el cierre.
type AvisoCelulares struct {
	ConVentas []CelularConVentas
	// SinConectar son los celulares que no se conectaron desde que volvió el sistema.
	SinConectar []string
}

// RepositorioContingencia es la parte del repositorio que guarda las ventas sin sistema.
type RepositorioContingencia interface {
	VentasSinSistemaPrevias(ctx context.Context, q db.Ejecutor, claves []string) (map[string]VentaSinSistemaPrevia, error)
	// ProductoVendido lee el producto aunque esté dado de baja; false si no existe.
	ProductoVendido(ctx context.Context, q db.Ejecutor, id int64) (ProductoVendido, bool, error)
	OfertaExiste(ctx context.Context, q db.Ejecutor, id int64) (bool, error)
	// PuedeHaberVendido: el usuario existe y es Dueño o Cajero, aunque esté dado de baja.
	PuedeHaberVendido(ctx context.Context, q db.Ejecutor, usuarioID int64) (bool, error)
	// InsertarVentaSinSistema guarda la venta ya Confirmada, con su clave y el tope de RN-09 de hoy.
	InsertarVentaSinSistema(ctx context.Context, tx db.Ejecutor, v dominio.Venta, clave string, tope int64) (int64, error)
	InsertarPaseContingencia(ctx context.Context, tx db.Ejecutor, p PaseContingencia) error
	GuardarVentasEnCelular(ctx context.Context, tx db.Ejecutor, celular string, dispositivoID int64, ventas []VentaPendiente, ahora time.Time) error
	// AvisoCelulares lee lo que falta pasar y los celulares sin conectar desde arranque; con arranque cero, ninguno.
	AvisoCelulares(ctx context.Context, q db.Ejecutor, arranque time.Time) (AvisoCelulares, error)
}

// CobroPosible es un cobro recibido que puede ser el pago de una venta sin sistema.
type CobroPosible struct {
	ID            int64
	Monto         dinero.Centavos
	Fecha         time.Time
	NombrePagador string
	Facturado     bool
}

// PagoSinSistema es el pago digital de una venta que se está pasando.
type PagoSinSistema struct {
	PagoID, CuentaCobroID int64
	Medio                 dominio.MedioPago
	CobroElegido          *int64
}

// EstadoSinSistema es cómo quedó el pago digital de una venta: unido a su cobro o esperando que se decida. Los dos en
// false: no hay nada que esperar.
type EstadoSinSistema struct{ Unida, Esperando bool }

// CobrosSinSistema une los pagos digitales con sus cobros recibidos. Nunca llama a Mercado Pago.
type CobrosSinSistema interface {
	CobrosPosibles(ctx context.Context, q db.Ejecutor, cuentaID int64, medio dominio.MedioPago, monto dinero.Centavos, hora time.Time) ([]CobroPosible, error)
	// EsperaCobro: si no, la venta se factura al pasarla.
	EsperaCobro(ctx context.Context, q db.Ejecutor, cuentaID int64, medio dominio.MedioPago) (bool, error)
	// UnirSinSistema corre en la transacción que pasa las ventas, con todos los pagos ya guardados: deja esperando a los que
	// tienen que esperar y une los que no dejan dudas.
	UnirSinSistema(ctx context.Context, tx db.Ejecutor, pagos []PagoSinSistema) error
	EstadosSinSistema(ctx context.Context, q db.Ejecutor, ventas []int64) (map[int64]EstadoSinSistema, error)
}

// ConVentasSinSistema conecta los cobros recibidos y dice cuándo se prendió el sistema.
func (s *Servicio) ConVentasSinSistema(c CobrosSinSistema, arranque time.Time) *Servicio {
	s.sinSistema, s.arranque = c, arranque.UTC()
	return s
}

// EstadoPase es qué pasa (o pasó) con cada venta del lote.
type EstadoPase string

const (
	PaseLista     EstadoPase = "lista"
	PasePasada    EstadoPase = "pasada"
	PaseYaPasada  EstadoPase = "ya_pasada"
	PaseRechazada EstadoPase = "rechazada"
)

// PrecioDistinto es un renglón cobrado a un precio que hoy es otro (CP-110).
type PrecioDistinto struct {
	Descripcion     string
	Cobrado, Actual dinero.Centavos
}

// VentaEnRevision es una venta del lote antes de pasarla.
type VentaEnRevision struct {
	Clave        string
	Estado       EstadoPase
	Motivo       string
	SuperaLimite bool
	Exceso       dinero.Centavos // cuánto se pasa del límite
	Precios      []PrecioDistinto
	EsperaCobro  bool // no se factura hasta que aparezca su cobro
	Cobros       []CobroPosible
}

// VentaPasada es cómo quedó cada una.
type VentaPasada struct {
	Clave                 string
	Estado                EstadoPase
	Motivo                string
	VentaID, NumeroTicket int64
	EstadoSinSistema
}

// AnuladasEnCelular son las que se marcaron en el celular como cargadas por error: no suman, quedan en la auditoría.
type AnuladasEnCelular struct {
	Cantidad int             `json:"cantidad"`
	Total    dinero.Centavos `json:"total_centavos"`
}

func validarLote(ventas []dominio.VentaContingencia) error {
	switch {
	case len(ventas) == 0:
		return dominio.ErrSinVentasQuePasar
	case len(ventas) > dominio.MaxVentasContingencia:
		return dominio.ErrMuchasVentas
	}
	return nil
}

func clavesDe(ventas []dominio.VentaContingencia) []string {
	out := make([]string, 0, len(ventas))
	for _, v := range ventas {
		out = append(out, v.Clave)
	}
	return out
}

// RevisarVentasSinSistema mira el lote sin escribir nada: qué entra, qué conviene mirar y si hace falta el PIN del Dueño.
func (s *Servicio) RevisarVentasSinSistema(ctx context.Context, ventas []dominio.VentaContingencia) (out []VentaEnRevision, pidePIN bool, err error) {
	if err := validarLote(ventas); err != nil {
		return nil, false, err
	}
	err = s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		previas, err := s.repo.VentasSinSistemaPrevias(ctx, q, clavesDe(ventas))
		if err != nil {
			return err
		}
		fiado := map[int64]dinero.Centavos{} // lo que ya se le fió en este mismo lote
		for _, v := range ventas {
			r := VentaEnRevision{Clave: v.Clave, Estado: PaseLista}
			if previa, ya := previas[v.Clave]; ya {
				r.Estado = PaseYaPasada
				if previa.Huella != v.Huella() {
					r.Estado, r.Motivo = PaseRechazada, dominio.ErrClaveContingenciaRepetida.Mensaje
				}
				out = append(out, r)
				continue
			}
			if err := s.mirarVenta(ctx, q, v, &r, fiado); err != nil {
				e, ok := errors.AsType[*dominio.Error](err)
				if !ok {
					return err
				}
				r = VentaEnRevision{Clave: v.Clave, Estado: PaseRechazada, Motivo: e.Mensaje}
			}
			out = append(out, r)
		}
		return nil
	})
	return out, esCajero(ctx), err
}

func (s *Servicio) mirarVenta(ctx context.Context, q db.Ejecutor, v dominio.VentaContingencia, r *VentaEnRevision, fiado map[int64]dinero.Centavos) error {
	productos, cliente, err := s.comprobarVenta(ctx, q, v)
	if err != nil {
		return err
	}
	for i, l := range v.Renglones {
		// Con una oferta en la línea el precio ya era otro a propósito, y el del pack no está en el producto.
		if l.OfertaID != nil || l.UnidadesPorPack != 1 {
			continue
		}
		actual := productos[i].PrecioVenta
		if l.Tipo == dominio.ItemPesable {
			actual = productos[i].PrecioKg
		}
		if (l.Tipo == dominio.ItemProducto || l.Tipo == dominio.ItemPesable) && actual != nil && *actual != l.PrecioUnitario {
			r.Precios = append(r.Precios, PrecioDistinto{Descripcion: l.Descripcion, Cobrado: l.PrecioUnitario, Actual: *actual})
		}
	}
	if v.Medio == dominio.MedioFiado {
		fiado[cliente.ID] += v.Total
		if r.SuperaLimite = superaLimite(cliente, fiado[cliente.ID]); r.SuperaLimite {
			r.Exceso = cliente.SaldoCentavos + fiado[cliente.ID] - cliente.LimiteCentavos
		}
	}
	if v.EsDigital() && s.sinSistema != nil {
		if r.EsperaCobro, err = s.sinSistema.EsperaCobro(ctx, q, *v.CuentaCobroID, v.Medio); err != nil || !r.EsperaCobro {
			return err
		}
		r.Cobros, err = s.sinSistema.CobrosPosibles(ctx, q, *v.CuentaCobroID, v.Medio, v.Total, v.Hora)
	}
	return err
}

// superaLimite: con límite cero no hay límite, igual que al fiar en la caja.
func superaLimite(c *dominio.ClienteVenta, fiado dinero.Centavos) bool {
	return c.LimiteCentavos > 0 && fiado > c.LimiteCentavos-c.SaldoCentavos
}

// comprobarVenta valida la venta y que exista todo lo que nombra. Devuelve los productos por renglón y el cliente.
func (s *Servicio) comprobarVenta(ctx context.Context, q db.Ejecutor, v dominio.VentaContingencia) ([]ProductoVendido, *dominio.ClienteVenta, error) {
	if err := v.Validar(s.ahora()); err != nil {
		return nil, nil, err
	}
	productos := make([]ProductoVendido, len(v.Renglones))
	for i, r := range v.Renglones {
		if r.Tipo == dominio.ItemAjuste {
			continue
		}
		p, ok, err := s.repo.ProductoVendido(ctx, q, *r.ProductoID)
		if err != nil {
			return nil, nil, err
		}
		if !ok {
			return nil, nil, dominio.DatosInvalidos("Un producto de la venta no existe en la PC.")
		}
		productos[i] = p
	}
	var cliente *dominio.ClienteVenta
	if v.ClienteID != nil {
		c, _, err := s.clientes.ObtenerCliente(ctx, q, *v.ClienteID)
		if err != nil {
			return nil, nil, err
		}
		cliente = &c
	}
	if v.EsDigital() {
		if s.pagos == nil {
			return nil, nil, errors.New("pos: puerto de pagos sin configurar")
		}
		if _, ok, err := s.pagos.ObtenerCuenta(ctx, q, *v.CuentaCobroID); err != nil {
			return nil, nil, err
		} else if !ok {
			return nil, nil, dominio.DatosInvalidos("La cuenta de cobro de la venta no existe en la PC.")
		}
	}
	return productos, cliente, nil
}

// PasarVentasSinSistema entra el lote en una sola transacción. Una venta que no cierra se rechaza sola y sigue en el
// celular; repetir una clave ya pasada devuelve la venta que ya está (CP-109).
func (s *Servicio) PasarVentasSinSistema(ctx context.Context, ventas []dominio.VentaContingencia, anuladas AnuladasEnCelular, pin registro.Secreto) ([]VentaPasada, error) {
	if err := validarLote(ventas); err != nil {
		return nil, err
	}
	disp, err := dispositivoDe(ctx)
	if err != nil {
		return nil, err
	}
	op, ok := operador.De(ctx)
	if !ok || op.UsuarioID == 0 {
		return nil, operador.ErrSinOperador
	}
	if s.sinSistema == nil || s.outbox == nil {
		return nil, errors.New("pos: ventas sin sistema sin configurar")
	}
	duenoID, err := s.autorizarDueno(ctx, AccionVentasContingenciaPasadas, op.UsuarioID, disp.ID, pin,
		dominio.PINRequerido("Ingresá el PIN del Dueño para pasar las ventas."))
	if err != nil {
		return nil, err
	}
	p := pase{disp: disp.ID, operador: op.UsuarioID, dueno: duenoID, ahora: s.ahora()}
	if op.UsuarioID != duenoID {
		p.autorizado = &duenoID
	}
	var out []VentaPasada
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		out = make([]VentaPasada, 0, len(ventas))
		if p.turno, err = s.turno.ExigirTurnoAbierto(ctx, tx); err != nil {
			return err
		}
		previas, err := s.repo.VentasSinSistemaPrevias(ctx, tx, clavesDe(ventas))
		if err != nil {
			return err
		}
		var (
			nuevas []ventaGuardada
			pagos  []PagoSinSistema
			total  dinero.Centavos
		)
		for _, v := range ventas {
			if previa, ya := previas[v.Clave]; ya {
				r := VentaPasada{Clave: v.Clave, Estado: PaseYaPasada, VentaID: previa.VentaID, NumeroTicket: previa.NumeroTicket}
				if previa.Huella != v.Huella() {
					r = VentaPasada{Clave: v.Clave, Estado: PaseRechazada, Motivo: dominio.ErrClaveContingenciaRepetida.Mensaje}
				}
				out = append(out, r)
				continue
			}
			var g ventaGuardada
			err := db.EnSavepoint(ctx, tx, "venta_sin_sistema", func() (err error) {
				g, err = s.guardarVentaSinSistema(ctx, tx, v, p)
				return err
			})
			if e, esDominio := errors.AsType[*dominio.Error](err); esDominio && !errors.Is(err, db.ErrSavepointRoto) {
				out = append(out, VentaPasada{Clave: v.Clave, Estado: PaseRechazada, Motivo: e.Mensaje})
				continue
			}
			if err != nil {
				return err
			}
			previas[v.Clave] = VentaSinSistemaPrevia{VentaID: g.venta.ID, NumeroTicket: g.venta.NumeroTicket, Huella: v.Huella()}
			nuevas = append(nuevas, g)
			total += v.Total
			if v.EsDigital() {
				pagos = append(pagos, PagoSinSistema{PagoID: g.pagoID, CuentaCobroID: *v.CuentaCobroID, Medio: v.Medio, CobroElegido: v.CobroRecibidoID})
			}
			out = append(out, VentaPasada{Clave: v.Clave, Estado: PasePasada, VentaID: g.venta.ID, NumeroTicket: g.venta.NumeroTicket})
		}
		// Primero se decide qué pago espera y recién después sale el pedido de factura: si esto falla, no entra nada.
		if len(pagos) > 0 {
			if err := s.sinSistema.UnirSinSistema(ctx, tx, pagos); err != nil {
				return err
			}
		}
		for _, g := range nuevas {
			if err := s.publicarVentaSinSistema(ctx, tx, g, p); err != nil {
				return err
			}
		}
		if err := s.ponerEstados(ctx, tx, out); err != nil {
			return err
		}
		if len(nuevas) == 0 {
			return nil
		}
		_, err = s.aud.Registrar(ctx, tx, auditoria.Entrada{UsuarioID: p.operador, AutorizadoPor: p.autorizado, DispositivoID: p.disp,
			Accion: AccionVentasContingenciaPasadas, Entidad: "dispositivo", EntidadID: &p.disp,
			Detalle: map[string]any{"cantidad": len(nuevas), "total_centavos": int64(total), "marcadas_por_error": anuladas}})
		return err
	})
	if err != nil {
		return nil, err
	}
	s.outbox.Despertar()
	return out, nil
}

// pase es quién pasa el lote, cuándo y a qué turno.
type pase struct {
	disp, operador, dueno, turno int64
	autorizado                   *int64
	ahora                        time.Time
}

type ventaGuardada struct {
	venta  dominio.Venta
	pagoID int64
	tope   int64
}

// guardarVentaSinSistema escribe la venta, sus renglones, el pago y el stock. No factura ni imprime.
func (s *Servicio) guardarVentaSinSistema(ctx context.Context, tx db.Ejecutor, vc dominio.VentaContingencia, p pase) (ventaGuardada, error) {
	productos, cliente, err := s.comprobarVenta(ctx, tx, vc)
	if err != nil {
		return ventaGuardada{}, err
	}
	v := vc.AVenta(p.ahora)
	v.TurnoID, v.DispositivoID = p.turno, p.disp
	sinComprobar := vc.SinComprobar
	vendio, err := s.repo.PuedeHaberVendido(ctx, tx, vc.UsuarioID)
	if err != nil {
		return ventaGuardada{}, err
	}
	if !vendio { // la copia del celular era vieja o el dato no es de esta PC
		v.UsuarioID, sinComprobar = p.operador, true
	}
	if v.NumeroTicket, err = s.repo.SiguienteNumeroTicket(ctx, tx); err != nil {
		return ventaGuardada{}, err
	}
	g := ventaGuardada{}
	if s.topeReceptor != nil {
		g.tope = int64(s.topeReceptor())
	}
	if v.ID, err = s.repo.InsertarVentaSinSistema(ctx, tx, v, vc.Clave, g.tope); err != nil {
		return ventaGuardada{}, err
	}
	if err := s.guardarRenglones(ctx, tx, &v, vc.Renglones, productos); err != nil {
		return ventaGuardada{}, err
	}
	hora := v.FechaHora
	pagos, err := s.cobros.RegistrarCobroVenta(ctx, tx, RegistroCobroVenta{VentaID: v.ID, TurnoID: p.turno, UsuarioID: v.UsuarioID,
		ClienteID: v.ClienteID, TotalFinalCentavos: v.TotalFinalCentavos, Tramos: []dominio.TramoCobro{vc.Tramo()},
		AutorizadoPor: &p.dueno, VendidaEn: &hora})
	if err != nil {
		return ventaGuardada{}, err
	}
	if len(pagos) != 1 {
		return ventaGuardada{}, errors.New("pos: una venta sin sistema lleva un solo pago")
	}
	if err := s.descontarStock(ctx, tx, &v); err != nil {
		return ventaGuardada{}, err
	}
	if err := s.repo.InsertarPaseContingencia(ctx, tx, PaseContingencia{VentaID: v.ID, Huella: vc.Huella(), SinComprobar: sinComprobar,
		PasadaPor: p.operador, AutorizadoPor: p.autorizado, PasadaEn: p.ahora}); err != nil {
		return ventaGuardada{}, err
	}
	if vc.Medio == dominio.MedioFiado && superaLimite(cliente, vc.Total) {
		if _, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{UsuarioID: p.operador, AutorizadoPor: &p.dueno, DispositivoID: p.disp,
			Accion: AccionFiadoSobreLimite, Entidad: entidadVenta, EntidadID: &v.ID,
			Detalle: detalleFiadoSobreLimite{VentaID: v.ID, NumeroTicket: v.NumeroTicket, ClienteID: v.ClienteID, MontoFiadoCentavos: vc.Total,
				SaldoAnteriorCentavos: cliente.SaldoCentavos, LimiteCentavos: cliente.LimiteCentavos}}); err != nil {
			return ventaGuardada{}, err
		}
	}
	g.venta, g.pagoID = v, pagos[0].ID
	return g, nil
}

// guardarRenglones escribe primero lo vendido y después los descuentos, que apuntan a su renglón. El costo es el de hoy.
func (s *Servicio) guardarRenglones(ctx context.Context, tx db.Ejecutor, v *dominio.Venta, renglones []dominio.RenglonContingencia, productos []ProductoVendido) error {
	for _, ajustes := range []bool{false, true} {
		for i := range v.Items {
			it := &v.Items[i]
			if (it.Tipo == dominio.ItemAjuste) != ajustes {
				continue
			}
			it.VentaID = v.ID
			if it.OfertaID != nil {
				existe, err := s.repo.OfertaExiste(ctx, tx, *it.OfertaID)
				if err != nil {
					return err
				}
				if !existe {
					it.OfertaID = nil
				}
			}
			if ajustes {
				if a := renglones[i].AjustaA; a != nil {
					id := v.Items[*a].ID
					it.ItemAjustadoID = &id
				}
			} else {
				rubro, costo := productos[i].RubroID, int64(productos[i].Costo)
				c, err := dinero.MultiplicarDividir(costo, it.UnidadesPorPack, 1)
				if err != nil {
					return dominio.DatosInvalidos("Un renglón de la venta no cierra.")
				}
				it.RubroID, it.CostoUnitarioCentavos, it.CostoEstimado = &rubro, dinero.Centavos(c), !productos[i].CostoReal
			}
			var err error
			if it.ID, err = s.repo.InsertarItem(ctx, tx, *it); err != nil {
				return err
			}
		}
	}
	return nil
}

// publicarVentaSinSistema pide lo que sigue a una venta, sin cajón ni ticket: eso ya pasó.
func (s *Servicio) publicarVentaSinSistema(ctx context.Context, tx db.Ejecutor, g ventaGuardada, p pase) error {
	_, err := s.outbox.Publicar(ctx, tx, EventoVentaConfirmada, payloadVentaConfirmada{VentaID: g.venta.ID, NumeroTicket: g.venta.NumeroTicket,
		TurnoID: p.turno, DispositivoID: p.disp, ConfirmadaEn: &p.ahora, Politica: s.clavePolitica, TopeCentavos: &g.tope})
	return err
}

func (s *Servicio) ponerEstados(ctx context.Context, q db.Ejecutor, ventas []VentaPasada) error {
	var ids []int64
	for _, v := range ventas {
		if v.VentaID != 0 {
			ids = append(ids, v.VentaID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	estados, err := s.sinSistema.EstadosSinSistema(ctx, q, ids)
	if err != nil {
		return err
	}
	for i := range ventas {
		ventas[i].EstadoSinSistema = estados[ventas[i].VentaID]
	}
	return nil
}

// AvisarVentasEnCelular guarda lo que un celular dice que le falta pasar; pisa lo anterior (RN-28.9).
func (s *Servicio) AvisarVentasEnCelular(ctx context.Context, celular string, ventas []VentaPendiente) error {
	disp, err := dispositivoDe(ctx)
	if err != nil {
		return err
	}
	if !solicitud.ClaveValida(celular) || len(celular) > maxCelular || len(ventas) > 5*dominio.MaxVentasContingencia {
		return dominio.DatosInvalidos("Los datos de las ventas guardadas no son válidos.")
	}
	for _, v := range ventas {
		if !solicitud.ClaveValida(v.Clave) || v.Hora.IsZero() || v.Total <= 0 || v.Total > dinero.MaxImporteCentavos {
			return dominio.DatosInvalidos("Los datos de las ventas guardadas no son válidos.")
		}
	}
	return s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		return s.repo.GuardarVentasEnCelular(ctx, tx, celular, disp.ID, ventas, s.ahora())
	})
}

// VentasEnCelulares es el aviso del Cierre Z: ventas sin pasar y celulares que no volvieron a conectarse.
func (s *Servicio) VentasEnCelulares(ctx context.Context) (AvisoCelulares, error) {
	var out AvisoCelulares
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) (err error) {
		out, err = s.repo.AvisoCelulares(ctx, q, s.arranque)
		return err
	})
	return out, err
}
