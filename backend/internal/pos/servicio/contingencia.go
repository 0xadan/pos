package servicio

import (
	"context"
	"errors"
	"slices"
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

// MaxCelularesPorDispositivo es de cuántas instalaciones de la app se guarda lo que falta pasar, por dispositivo vinculado.
const MaxCelularesPorDispositivo = 10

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
	DadoBaja  bool // hay que vincularlo de nuevo para pasarlas (CP-122)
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
	// InsertarVentaSinSistema guarda la venta ya Confirmada, con su clave, el tope de RN-09 de hoy y su receptor (nil: ninguno).
	InsertarVentaSinSistema(ctx context.Context, tx db.Ejecutor, v dominio.Venta, clave string, tope int64, r *ReceptorPedido) (int64, error)
	InsertarPaseContingencia(ctx context.Context, tx db.Ejecutor, p PaseContingencia) error
	// InsertarAnuladaContingencia anota una marcada por error; false si ya estaba.
	InsertarAnuladaContingencia(ctx context.Context, tx db.Ejecutor, a dominio.AnuladaContingencia, dispositivoID, usuarioID int64, ahora time.Time) (bool, error)
	// GuardarVentasEnCelular guarda lo que falta pasar; false si ese dispositivo ya tiene MaxCelularesPorDispositivo.
	GuardarVentasEnCelular(ctx context.Context, tx db.Ejecutor, celular string, dispositivoID int64, ventas []VentaPendiente, ahora time.Time) (bool, error)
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
	Monto                 dinero.Centavos
	Hora                  time.Time
	CobroElegido          *int64
	Ninguno               bool // no es ninguno de los posibles
}

// QuienPasa es quién pasa el lote y el Dueño que lo autoriza.
type QuienPasa struct{ UsuarioID, AutorizadoPor, DispositivoID int64 }

// EstadoSinSistema es cómo quedó el pago digital de una venta: unido a su cobro o esperando que se decida. Los dos en
// false: no hay nada que esperar.
type EstadoSinSistema struct{ Unida, Esperando bool }

// CobrosSinSistema une los pagos digitales con sus cobros recibidos. Nunca llama a Mercado Pago.
type CobrosSinSistema interface {
	CobrosPosibles(ctx context.Context, q db.Ejecutor, cuentaID int64, medio dominio.MedioPago, monto dinero.Centavos, hora time.Time) ([]CobroPosible, error)
	// CobroSeguro: el cobro al que se uniría sola, 0 si ninguno. lote son las claves que se pasan juntas.
	CobroSeguro(ctx context.Context, q db.Ejecutor, cuentaID int64, medio dominio.MedioPago, monto dinero.Centavos, hora time.Time, lote []string) (int64, error)
	// EsperaCobro: si no, la venta se factura al pasarla.
	EsperaCobro(ctx context.Context, q db.Ejecutor, cuentaID int64, medio dominio.MedioPago) (bool, error)
	// UnirSinSistema corre en la transacción que pasa las ventas, con todos los pagos ya guardados: deja esperando a los que
	// tienen que esperar y une los que no dejan dudas.
	UnirSinSistema(ctx context.Context, tx db.Ejecutor, pagos []PagoSinSistema, quien QuienPasa) error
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
	CobroSeguro  int64 // con el que se une sola; 0 si hay que elegir o esperar
	// FaltaReceptor: llega al tope de RN-09 y sin el cliente identificado no entra. ReceptorMotivo: qué tiene mal el que vino.
	FaltaReceptor  bool
	ReceptorMotivo string
	// RubroNoHabilitado: el CUIT de la cuenta no factura algún producto (RF-54). Avisa y no frena: ya se cobró.
	RubroNoHabilitado bool
}

// VentaPasada es cómo quedó cada una.
type VentaPasada struct {
	Clave                 string
	Estado                EstadoPase
	Motivo                string
	VentaID, NumeroTicket int64
	EstadoSinSistema
}

// ResultadoPase es cómo quedó cada venta y qué marcadas por error ya están en la auditoría, de ahora o de antes: esas y solo
// esas se pueden borrar del celular.
type ResultadoPase struct {
	Ventas   []VentaPasada
	Anuladas []string
}

func validarLote(ventas []dominio.VentaContingencia, anuladas []dominio.AnuladaContingencia) error {
	switch {
	case len(ventas) == 0 && len(anuladas) == 0:
		return dominio.ErrSinVentasQuePasar
	case len(ventas) > dominio.MaxVentasContingencia || len(anuladas) > dominio.MaxAnuladasContingencia:
		return dominio.ErrMuchasVentas
	}
	for _, a := range anuladas {
		if err := a.Validar(); err != nil {
			return err
		}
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
func (s *Servicio) RevisarVentasSinSistema(ctx context.Context, ventas []dominio.VentaContingencia, anuladas []dominio.AnuladaContingencia) (out []VentaEnRevision, pidePIN bool, err error) {
	if err := validarLote(ventas, anuladas); err != nil {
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
			if err := s.mirarVenta(ctx, q, v, &r, fiado, clavesDe(ventas)); err != nil {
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

func (s *Servicio) mirarVenta(ctx context.Context, q db.Ejecutor, v dominio.VentaContingencia, r *VentaEnRevision, fiado map[int64]dinero.Centavos, lote []string) error {
	productos, cliente, cuenta, err := s.comprobarVenta(ctx, q, v)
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
	if cuenta != nil {
		if r.RubroNoHabilitado, err = s.rubroNoHabilitado(ctx, q, cuenta.CUIT, productos); err != nil {
			return err
		}
	}
	if err := s.comprobarReceptor(ctx, q, v); errors.Is(err, dominio.ErrFaltaReceptor) {
		r.FaltaReceptor = true
	} else if e, ok := errors.AsType[*dominio.Error](err); ok {
		r.FaltaReceptor, r.ReceptorMotivo = true, e.Mensaje
	} else if err != nil {
		return err
	}
	if v.EsDigital() && s.sinSistema != nil {
		if r.EsperaCobro, err = s.sinSistema.EsperaCobro(ctx, q, *v.CuentaCobroID, v.Medio); err != nil || !r.EsperaCobro {
			return err
		}
		if r.Cobros, err = s.sinSistema.CobrosPosibles(ctx, q, *v.CuentaCobroID, v.Medio, v.Total, v.Hora); err != nil || len(r.Cobros) != 1 {
			return err
		}
		r.CobroSeguro, err = s.sinSistema.CobroSeguro(ctx, q, *v.CuentaCobroID, v.Medio, v.Total, v.Hora, lote)
	}
	return err
}

// comprobarReceptor aplica RN-09 al pago digital, el único que se factura (RN-28.4): desde el tope hace falta identificar al
// cliente, porque sin eso la factura no podría salir nunca.
func (s *Servicio) comprobarReceptor(ctx context.Context, q db.Ejecutor, v dominio.VentaContingencia) error {
	r := receptorDe(v)
	if !v.EsDigital() || s.clavePolitica == "" {
		return nil
	}
	if r == nil {
		if s.topeReceptor != nil && s.exigeIdentificacion(v.Total, int64(s.topeReceptor())) {
			return dominio.ErrFaltaReceptor
		}
		return nil
	}
	var condiciones []int
	if s.cuitsFact != nil {
		var err error
		if condiciones, err = s.cuitsFact.CondicionesIVA(ctx, q); err != nil {
			return err
		}
	}
	return validarReceptor(*r, condiciones)
}

// receptorDe es a nombre de quién va la factura; en efectivo y fiado no hay (RN-28.4).
func receptorDe(v dominio.VentaContingencia) *ReceptorPedido {
	if v.Receptor == nil || !v.EsDigital() {
		return nil
	}
	r := ReceptorPedido(*v.Receptor)
	return &r
}

// rubroNoHabilitado dice si el CUIT no factura el rubro de algún producto (RF-54, RN-16). Sin rubros cargados factura todos.
func (s *Servicio) rubroNoHabilitado(ctx context.Context, q db.Ejecutor, cuit string, productos []ProductoVendido) (bool, error) {
	if s.clavePolitica == "" || s.cuitsFact == nil {
		return false, nil
	}
	habilitados, err := s.cuitsFact.RubrosHabilitados(ctx, q, cuit)
	if err != nil || len(habilitados) == 0 {
		return false, err
	}
	return slices.ContainsFunc(productos, func(p ProductoVendido) bool { return p.RubroID != 0 && !slices.Contains(habilitados, p.RubroID) }), nil
}

// superaLimite: con límite cero no hay límite, igual que al fiar en la caja.
func superaLimite(c *dominio.ClienteVenta, fiado dinero.Centavos) bool {
	return c.LimiteCentavos > 0 && fiado > c.LimiteCentavos-c.SaldoCentavos
}

// comprobarVenta valida la venta y que exista todo lo que nombra. Devuelve los productos por renglón, el cliente y la cuenta de
// cobro, si tiene.
func (s *Servicio) comprobarVenta(ctx context.Context, q db.Ejecutor, v dominio.VentaContingencia) ([]ProductoVendido, *dominio.ClienteVenta, *dominio.CuentaCobro, error) {
	if err := v.Validar(s.ahora()); err != nil {
		return nil, nil, nil, err
	}
	productos := make([]ProductoVendido, len(v.Renglones))
	for i, r := range v.Renglones {
		if r.Tipo == dominio.ItemAjuste {
			continue
		}
		p, ok, err := s.repo.ProductoVendido(ctx, q, *r.ProductoID)
		if err != nil {
			return nil, nil, nil, err
		}
		if !ok {
			return nil, nil, nil, dominio.DatosInvalidos("Un producto de la venta no existe en la PC.")
		}
		productos[i] = p
	}
	var cliente *dominio.ClienteVenta
	if v.ClienteID != nil {
		c, _, err := s.clientes.ObtenerCliente(ctx, q, *v.ClienteID)
		if err != nil {
			return nil, nil, nil, err
		}
		cliente = &c
	}
	var cuenta *dominio.CuentaCobro
	if v.EsDigital() {
		if s.pagos == nil {
			return nil, nil, nil, errors.New("pos: puerto de pagos sin configurar")
		}
		c, ok, err := s.pagos.ObtenerCuenta(ctx, q, *v.CuentaCobroID)
		if err != nil {
			return nil, nil, nil, err
		}
		if !ok {
			return nil, nil, nil, dominio.DatosInvalidos("La cuenta de cobro de la venta no existe en la PC.")
		}
		cuenta = &c
	}
	return productos, cliente, cuenta, nil
}

// PasarVentasSinSistema entra el lote en una sola transacción. Una venta que no cierra se rechaza sola y sigue en el
// celular; repetir una clave ya pasada devuelve la venta que ya está (CP-109).
func (s *Servicio) PasarVentasSinSistema(ctx context.Context, ventas []dominio.VentaContingencia, anuladas []dominio.AnuladaContingencia, pin registro.Secreto) (ResultadoPase, error) {
	if err := validarLote(ventas, anuladas); err != nil {
		return ResultadoPase{}, err
	}
	disp, err := dispositivoDe(ctx)
	if err != nil {
		return ResultadoPase{}, err
	}
	op, ok := operador.De(ctx)
	if !ok || op.UsuarioID == 0 {
		return ResultadoPase{}, operador.ErrSinOperador
	}
	if s.sinSistema == nil || s.outbox == nil {
		return ResultadoPase{}, errors.New("pos: ventas sin sistema sin configurar")
	}
	duenoID, err := s.autorizarDueno(ctx, AccionVentasContingenciaPasadas, op.UsuarioID, disp.ID, pin,
		dominio.PINRequerido("Ingresá el PIN del Dueño para pasar las ventas."))
	if err != nil {
		return ResultadoPase{}, err
	}
	p := pase{disp: disp.ID, operador: op.UsuarioID, dueno: duenoID, ahora: s.ahora()}
	if op.UsuarioID != duenoID {
		p.autorizado = &duenoID
	}
	var (
		out         []VentaPasada
		registradas []string
	)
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
				pagos = append(pagos, PagoSinSistema{PagoID: g.pagoID, CuentaCobroID: *v.CuentaCobroID, Medio: v.Medio,
					Monto: v.Total, Hora: v.Hora, CobroElegido: v.CobroRecibidoID, Ninguno: v.NingunCobro && v.CobroRecibidoID == nil})
			}
			out = append(out, VentaPasada{Clave: v.Clave, Estado: PasePasada, VentaID: g.venta.ID, NumeroTicket: g.venta.NumeroTicket})
		}
		// Primero se decide qué pago espera y recién después sale el pedido de factura: si esto falla, no entra nada.
		if len(pagos) > 0 {
			if err := s.sinSistema.UnirSinSistema(ctx, tx, pagos, QuienPasa{UsuarioID: p.operador, AutorizadoPor: p.dueno, DispositivoID: p.disp}); err != nil {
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
		registradas = make([]string, 0, len(anuladas))
		marcadas := struct {
			Cantidad int             `json:"cantidad"`
			Total    dinero.Centavos `json:"total_centavos"`
		}{}
		for _, a := range anuladas {
			nueva, err := s.repo.InsertarAnuladaContingencia(ctx, tx, a, p.disp, p.operador, p.ahora)
			if err != nil {
				return err
			}
			if registradas = append(registradas, a.Clave); nueva {
				marcadas.Cantidad++
				marcadas.Total += a.Total
			}
		}
		if len(nuevas) == 0 && marcadas.Cantidad == 0 {
			return nil
		}
		_, err = s.aud.Registrar(ctx, tx, auditoria.Entrada{UsuarioID: p.operador, AutorizadoPor: p.autorizado, DispositivoID: p.disp,
			Accion: AccionVentasContingenciaPasadas, Entidad: "dispositivo", EntidadID: &p.disp,
			Detalle: map[string]any{"cantidad": len(nuevas), "total_centavos": int64(total), "marcadas_por_error": marcadas}})
		return err
	})
	if err != nil {
		return ResultadoPase{}, err
	}
	s.outbox.Despertar()
	return ResultadoPase{Ventas: out, Anuladas: registradas}, nil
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
	productos, cliente, cuenta, err := s.comprobarVenta(ctx, tx, vc)
	if err != nil {
		return ventaGuardada{}, err
	}
	if err := s.comprobarReceptor(ctx, tx, vc); err != nil {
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
	if v.ID, err = s.repo.InsertarVentaSinSistema(ctx, tx, v, vc.Clave, g.tope, receptorDe(vc)); err != nil {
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
	if cuenta != nil {
		falta, err := s.rubroNoHabilitado(ctx, tx, cuenta.CUIT, productos)
		if err != nil {
			return ventaGuardada{}, err
		}
		if falta {
			if err := s.auditarRubrosConfirmados(ctx, tx, &v, []confirmacionRubro{{CuentaID: cuenta.ID, CUIT: cuenta.CUIT}}); err != nil {
				return ventaGuardada{}, err
			}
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
				if !existe && ajustes { // sin su oferta sería un descuento a mano, que pide PIN (RN-21)
					return dominio.DatosInvalidos("Una oferta de la venta no existe en la PC.")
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
		ok, err := s.repo.GuardarVentasEnCelular(ctx, tx, celular, disp.ID, ventas, s.ahora())
		if err == nil && !ok {
			return dominio.DatosInvalidos("Este celular avisó desde demasiadas instalaciones de la app.")
		}
		return err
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
