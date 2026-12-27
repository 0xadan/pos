package servicio

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/solicitud"
)

// Agenda de proveedores (T-PC6-03, RF-90, RF-43, CP-71): comparación del pedido contra lo recibido,
// cierre del pedido a mano y pagos pendientes. Todo local y solo Dueño (shared/permisos). Sin PIN ni
// auditoría (RN-21 no lo lista); el pago pendiente no mueve caja.

// ComparacionPedido es el pedido contra lo recibido en las compras vinculadas (solo lectura).
type ComparacionPedido struct {
	Pedido    dominio.Pedido
	Compras   []dominio.Compra
	Renglones []dominio.RenglonComparacion
	Resumen   dominio.ResumenComparacion
}

// validarPedidoDeCompra comprueba que el pedido existe, está ENVIADO y es del proveedor de la compra.
func (s *Servicio) validarPedidoDeCompra(ctx context.Context, tx db.Ejecutor, pedidoID, proveedorID int64) error {
	prov, estado, err := s.repo.LeerEstadoPedido(ctx, tx, pedidoID)
	if err != nil {
		if errors.Is(err, dominio.ErrNoExiste) {
			return dominio.DatosInvalidos("Ese pedido no existe.")
		}
		return err
	}
	switch estado {
	case dominio.PedidoBorrador:
		return dominio.ErrPedidoNoEnviado
	case dominio.PedidoRecibido, dominio.PedidoAnulado:
		return dominio.ErrPedidoCerrado
	}
	if prov != proveedorID {
		return dominio.ErrPedidoOtroProveedor
	}
	return nil
}

// Comparacion arma pedido contra recibido, sumando todas las compras vinculadas. Solo lee.
func (s *Servicio) Comparacion(ctx context.Context, id int64) (ComparacionPedido, error) {
	q := s.base.Lector()
	p, err := s.repo.LeerPedido(ctx, q, id)
	if err != nil {
		return ComparacionPedido{}, err
	}
	switch p.Estado {
	case dominio.PedidoBorrador:
		return ComparacionPedido{}, dominio.ErrPedidoNoEnviado
	case dominio.PedidoAnulado:
		return ComparacionPedido{}, dominio.ErrPedidoAnulado
	}
	compras, err := s.repo.ComprasDePedido(ctx, q, id)
	if err != nil {
		return ComparacionPedido{}, err
	}
	renglones, resumen, err := s.compararConRecibido(ctx, q, p)
	if err != nil {
		return ComparacionPedido{}, err
	}
	return ComparacionPedido{Pedido: p, Compras: compras, Renglones: renglones, Resumen: resumen}, nil
}

// compararConRecibido compara el pedido con lo que suman las compras vinculadas.
func (s *Servicio) compararConRecibido(ctx context.Context, q db.Ejecutor, p dominio.Pedido) ([]dominio.RenglonComparacion, dominio.ResumenComparacion, error) {
	recibido, err := s.repo.RecibidoDePedido(ctx, q, p.ID)
	if err != nil {
		return nil, dominio.ResumenComparacion{}, err
	}
	pedido := make([]dominio.CantidadProducto, 0, len(p.Items))
	for _, it := range p.Items {
		pedido = append(pedido, dominio.CantidadProducto{ProductoID: it.ProductoID, Descripcion: it.Descripcion, Milesimas: it.Cantidad})
	}
	renglones, resumen := dominio.CompararPedido(pedido, recibido)
	return renglones, resumen, nil
}

// CerrarPedido pasa un pedido ENVIADO a RECIBIDO o ANULADO (a mano; el único que lo cierra solo es CambiarPedidoCompra). Con compras
// vinculadas solo se puede marcar RECIBIDO.
func (s *Servicio) CerrarPedido(ctx context.Context, id int64, destino dominio.EstadoPedido) (PedidoVista, error) {
	if destino != dominio.PedidoRecibido && destino != dominio.PedidoAnulado {
		return PedidoVista{}, dominio.DatosInvalidos("Los datos enviados no son válidos.")
	}
	var v PedidoVista
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if _, err := s.actor(ctx, tx); err != nil {
			return err
		}
		_, estado, err := s.repo.LeerEstadoPedido(ctx, tx, id)
		if err != nil {
			return err
		}
		switch estado {
		case dominio.PedidoBorrador:
			return dominio.ErrPedidoNoEnviado
		case dominio.PedidoRecibido, dominio.PedidoAnulado:
			return dominio.ErrPedidoCerrado
		}
		if destino == dominio.PedidoAnulado {
			n, err := s.repo.ContarComprasDePedido(ctx, tx, id)
			if err != nil {
				return err
			}
			if n > 0 {
				return dominio.ErrPedidoConCompras
			}
		}
		ok, err := s.repo.CerrarPedido(ctx, tx, id, destino, s.ahora())
		if err != nil {
			return err
		}
		if !ok {
			return dominio.ErrPedidoCerrado
		}
		v, err = s.leerVistaEstricta(ctx, tx, id)
		return err
	})
	return v, err
}

// --- Pagos pendientes (RF-43) ---

// PagoFila es un pago pendiente tal como se guarda.
type PagoFila struct {
	dominio.PagoPendiente
	ClaveSolicitud string
	UsuarioID      int64
	UsuarioNombre  string
	CerradoPorID   *int64
	// CerradoPorNombre es quien lo marcó pagado o lo anuló; "" si está pendiente.
	CerradoPorNombre string
	CerradoEn        *time.Time
	CreatedAt        time.Time
}

// PagoVista es un pago con su situación respecto de hoy (solo si está PENDIENTE).
type PagoVista struct {
	PagoFila
	Situacion      *dominio.SituacionVencimiento
	DiasParaVencer *int
	// Siguiente es el pago del mes siguiente que se anotó al marcar pagado uno mensual; si no, nil.
	Siguiente *PagoSiguiente
}

// PagoSiguiente identifica el pago que nació de marcar pagado uno mensual.
type PagoSiguiente struct {
	ID    int64
	Vence string
}

// NuevoPago es el alta lista para guardar.
type NuevoPago struct {
	ProveedorID int64
	UsuarioID   int64
	Concepto    string
	Monto       dinero.Centavos
	Vence       string
	Clave       string
	Ahora       time.Time
	// CompraID es la compra de la que nace el pago (RF-65); nil en un pago anotado a mano.
	CompraID *int64
	// RepiteDia 0 = no se repite. OrigenID es el pago mensual del que nace este.
	RepiteDia int
	OrigenID  *int64
	// ReabrePagoID es el pago que este reemplaza al reabrir.
	ReabrePagoID *int64
}

// FiltroPagos filtra el listado. Limite 0 = sin tope (uso interno).
type FiltroPagos struct {
	Estado      string
	ProveedorID int64
	Limite      int
}

// PedidoPago es el alta de un pago pendiente. ClaveSolicitud la hace idempotente.
type PedidoPago struct {
	ClaveSolicitud  string
	ProveedorID     int64
	Concepto        string
	Monto           dinero.Centavos
	Vence           string
	AceptarRepetido bool
	// Repite es "" o dominio.RepiteMensual.
	Repite string
}

func (s *Servicio) vistaPago(f PagoFila, hoy string) PagoVista {
	v := PagoVista{PagoFila: f}
	if f.Estado == dominio.EstadoPagoPendiente {
		sit, d := dominio.SituacionPago(f.Vence, hoy)
		v.Situacion, v.DiasParaVencer = &sit, &d
	}
	return v
}

// AltaPagoPendiente anota un pago. nueva es false si la clave ya se había usado con los mismos datos:
// devuelve el primero y no escribe. La clave se busca antes de validar vence y proveedor.
func (s *Servicio) AltaPagoPendiente(ctx context.Context, p PedidoPago) (v PagoVista, nueva bool, err error) {
	if p.ClaveSolicitud == "" {
		return PagoVista{}, false, dominio.DatosInvalidos("Falta la clave de la solicitud.")
	}
	if !solicitud.ClaveValida(p.ClaveSolicitud) {
		return PagoVista{}, false, dominio.DatosInvalidos("La clave de la solicitud no es válida.")
	}
	if p.Repite != "" && p.Repite != dominio.RepiteMensual {
		return PagoVista{}, false, dominio.DatosInvalidos("Los datos enviados no son válidos.")
	}
	if strings.HasPrefix(p.ClaveSolicitud, prefijoClaveRepetido) || strings.HasPrefix(p.ClaveSolicitud, prefijoClaveReabierto) {
		return PagoVista{}, false, dominio.DatosInvalidos("Los datos enviados no son válidos.")
	}
	concepto := strings.TrimSpace(p.Concepto)
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		nueva = false
		act, err := s.actor(ctx, tx)
		if err != nil {
			return err
		}
		hoy := dominio.DiaLocal(s.ahora())
		previa, ok, err := s.repo.LeerPagoPorClave(ctx, tx, p.ClaveSolicitud)
		if err != nil {
			return err
		}
		if ok {
			if previa.ProveedorID != p.ProveedorID || previa.Concepto != concepto || previa.Monto != p.Monto || previa.Vence != p.Vence ||
				(previa.RepiteDia != 0) != (p.Repite != "") {
				return dominio.ErrSolicitudRepetida
			}
			v = s.vistaPago(previa, hoy)
			return nil
		}
		if err := dominio.ValidarPagoPendiente(concepto, p.Monto, p.Vence, hoy); err != nil {
			return err
		}
		prov, err := s.repo.LeerProveedor(ctx, tx, p.ProveedorID)
		if err != nil {
			return err
		}
		if !prov.Activo {
			return dominio.ErrProveedorDeBaja
		}
		if !p.AceptarRepetido {
			pend, err := s.repo.ListarPagos(ctx, tx, FiltroPagos{Estado: dominio.EstadoPagoPendiente, ProveedorID: p.ProveedorID})
			if err != nil {
				return err
			}
			existentes := make([]dominio.PagoPendiente, 0, len(pend))
			for _, e := range pend {
				existentes = append(existentes, e.PagoPendiente)
			}
			nuevo := dominio.PagoPendiente{ProveedorID: p.ProveedorID, Monto: p.Monto, Vence: p.Vence}
			if dominio.EsPagoRepetido(nuevo, existentes) {
				return dominio.ErrorPagoRepetido(p.Vence)
			}
		}
		dia := 0
		if p.Repite == dominio.RepiteMensual {
			dia = dominio.DiaDelMes(p.Vence)
		}
		id, err := s.repo.InsertarPago(ctx, tx, NuevoPago{ProveedorID: p.ProveedorID, UsuarioID: act.UsuarioID,
			Concepto: concepto, Monto: p.Monto, Vence: p.Vence, Clave: p.ClaveSolicitud, Ahora: s.ahora(), RepiteDia: dia})
		if err != nil {
			return err
		}
		f, err := s.repo.LeerPago(ctx, tx, id)
		if err != nil {
			return err
		}
		v, nueva = s.vistaPago(f, hoy), true
		return nil
	})
	if err != nil {
		return PagoVista{}, false, err
	}
	return v, nueva, nil
}

// Pagos lista los pagos de un estado (def. PENDIENTE), con tope 1 a 500 (def. 100).
func (s *Servicio) Pagos(ctx context.Context, f FiltroPagos) ([]PagoVista, error) {
	switch f.Estado {
	case "":
		f.Estado = dominio.EstadoPagoPendiente
	case dominio.EstadoPagoPendiente, dominio.EstadoPagoPagado, dominio.EstadoPagoAnulado:
	default:
		return nil, dominio.DatosInvalidos("Elegí un estado válido.")
	}
	if f.Limite == 0 {
		f.Limite = 100
	}
	if f.Limite < 1 || f.Limite > 500 || f.ProveedorID < 0 {
		return nil, dominio.DatosInvalidos("Ese número no es válido.")
	}
	filas, err := s.repo.ListarPagos(ctx, s.base.Lector(), f)
	if err != nil {
		return nil, err
	}
	hoy := dominio.DiaLocal(s.ahora())
	out := make([]PagoVista, 0, len(filas))
	for _, fila := range filas {
		out = append(out, s.vistaPago(fila, hoy))
	}
	return out, nil
}

// Pago devuelve un pago pendiente por id.
func (s *Servicio) Pago(ctx context.Context, id int64) (PagoVista, error) {
	f, err := s.repo.LeerPago(ctx, s.base.Lector(), id)
	if err != nil {
		return PagoVista{}, err
	}
	return s.vistaPago(f, dominio.DiaLocal(s.ahora())), nil
}

// prefijoClaveRepetido reserva las claves de los pagos que anota el sistema.
const prefijoClaveRepetido = "repite:"

// anotarSiguienteTx anota el pago del mes siguiente de uno mensual (RF-43), en la misma transacción que lo
// marca pagado. Con el proveedor dado de baja no anota nada, como el alta a mano.
func (s *Servicio) anotarSiguienteTx(ctx context.Context, tx db.Ejecutor, f PagoFila, usuarioID int64) (*PagoSiguiente, error) {
	vence, ok := dominio.SiguienteMensual(f.Vence, f.RepiteDia)
	if !ok {
		return nil, nil
	}
	prov, err := s.repo.LeerProveedor(ctx, tx, f.ProveedorID)
	if err != nil {
		return nil, err
	}
	if !prov.Activo {
		return nil, nil
	}
	// Si ya se anotó antes de reabrirlo, no se duplica.
	ya, err := s.repo.TieneSiguiente(ctx, tx, f.ID)
	if err != nil || ya {
		return nil, err
	}
	id, err := s.repo.InsertarPago(ctx, tx, NuevoPago{ProveedorID: f.ProveedorID, UsuarioID: usuarioID,
		Concepto: f.Concepto, Monto: f.Monto, Vence: vence, Clave: prefijoClaveRepetido + strconv.FormatInt(f.ID, 10),
		Ahora: s.ahora(), RepiteDia: f.RepiteDia, OrigenID: &f.ID})
	if err != nil {
		return nil, err
	}
	return &PagoSiguiente{ID: id, Vence: vence}, nil
}

// CerrarPago marca un pago PENDIENTE como PAGADO o ANULADO. No mueve caja ni toca compras. Los dos estados
// son finales. Pagar uno mensual anota el del mes siguiente; anularlo corta la repetición.
func (s *Servicio) CerrarPago(ctx context.Context, id int64, destino string) (PagoVista, error) {
	if destino != dominio.EstadoPagoPagado && destino != dominio.EstadoPagoAnulado {
		return PagoVista{}, dominio.DatosInvalidos("Los datos enviados no son válidos.")
	}
	var v PagoVista
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		act, err := s.actor(ctx, tx)
		if err != nil {
			return err
		}
		f, err := s.repo.LeerPago(ctx, tx, id)
		if err != nil {
			return err
		}
		if f.Estado != dominio.EstadoPagoPendiente {
			return pagoCerrado(f, s.ahora())
		}
		ok, err := s.repo.CerrarPago(ctx, tx, id, destino, act.UsuarioID, s.ahora())
		if err != nil {
			return err
		}
		if !ok {
			return dominio.ErrPagoCerrado
		}
		var sig *PagoSiguiente
		if destino == dominio.EstadoPagoPagado {
			if sig, err = s.anotarSiguienteTx(ctx, tx, f, act.UsuarioID); err != nil {
				return err
			}
		}
		f, err = s.repo.LeerPago(ctx, tx, id)
		if err != nil {
			return err
		}
		v = s.vistaPago(f, dominio.DiaLocal(s.ahora()))
		v.Siguiente = sig
		return nil
	})
	return v, err
}

// prefijoClaveReabierto reserva las claves de los pagos que reemplazan a uno reabierto.
const prefijoClaveReabierto = "reabre:"

// detallePagoReabierto es el detalle_json de PAGO_PENDIENTE_REABIERTO.
type detallePagoReabierto struct {
	ProveedorID int64           `json:"proveedor_id"`
	Monto       dinero.Centavos `json:"monto_centavos"`
	Vence       string          `json:"vence"`
	NuevoPagoID int64           `json:"nuevo_pago_id"`
}

// ReabrirPago vuelve a pendiente un pago marcado pagado por error (RF-43, ADR 0091). El pagado no se toca:
// se anota un pendiente nuevo que lo reemplaza y que es el que devuelve. El del mes siguiente, si lo hubo,
// queda como está. No mueve caja.
func (s *Servicio) ReabrirPago(ctx context.Context, id int64) (PagoVista, error) {
	var v PagoVista
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		act, err := s.actor(ctx, tx)
		if err != nil {
			return err
		}
		f, err := s.repo.LeerPago(ctx, tx, id)
		if err != nil {
			return err
		}
		if f.Estado != dominio.EstadoPagoPagado {
			return dominio.ErrPagoNoPagado
		}
		if f.ReabiertoComoID != nil {
			return dominio.ErrPagoYaReabierto
		}
		if f.CompraID != nil {
			c, err := s.repo.LeerCompra(ctx, tx, *f.CompraID)
			if err != nil {
				return err
			}
			if c.Anulada {
				return dominio.ErrCompraAnulada
			}
		}
		nuevo, err := s.repo.InsertarPago(ctx, tx, NuevoPago{ProveedorID: f.ProveedorID, UsuarioID: act.UsuarioID,
			Concepto: f.Concepto, Monto: f.Monto, Vence: f.Vence, Clave: prefijoClaveReabierto + strconv.FormatInt(f.ID, 10),
			Ahora: s.ahora(), CompraID: f.CompraID, RepiteDia: f.RepiteDia, ReabrePagoID: &f.ID})
		if err != nil {
			return err
		}
		if _, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{UsuarioID: act.UsuarioID, DispositivoID: act.DispositivoID,
			Accion: AccionPagoReabierto, Entidad: "pago_pendiente", EntidadID: &f.ID,
			Detalle: detallePagoReabierto{ProveedorID: f.ProveedorID, Monto: f.Monto, Vence: f.Vence, NuevoPagoID: nuevo}}); err != nil {
			return err
		}
		n, err := s.repo.LeerPago(ctx, tx, nuevo)
		if err != nil {
			return err
		}
		v = s.vistaPago(n, dominio.DiaLocal(s.ahora()))
		return nil
	})
	if err != nil {
		return PagoVista{}, err
	}
	return v, nil
}

// AvisosPagos arma los avisos de pagos vencidos, de hoy o de mañana (día local de Argentina).
func (s *Servicio) AvisosPagos(ctx context.Context) ([]dominio.AvisoPago, error) {
	filas, err := s.repo.ListarPagos(ctx, s.base.Lector(), FiltroPagos{Estado: dominio.EstadoPagoPendiente})
	if err != nil {
		return nil, err
	}
	pagos := make([]dominio.PagoPendiente, 0, len(filas))
	for _, f := range filas {
		pagos = append(pagos, f.PagoPendiente)
	}
	return dominio.AvisosPagos(dominio.DiaLocal(s.ahora()), pagos), nil
}

// pagoCerrado dice quién y cuándo lo marcó pagado (T-NUE-38); un pago anulado da el mensaje corto.
func pagoCerrado(f PagoFila, ahora time.Time) error {
	if f.Estado != dominio.EstadoPagoPagado || f.CerradoEn == nil || f.CerradoPorNombre == "" {
		return dominio.ErrPagoCerrado
	}
	en := f.CerradoEn.In(zonaCompras)
	cuando := "el " + en.Format("02/01")
	if dominio.DiaLocal(*f.CerradoEn) == dominio.DiaLocal(ahora) {
		cuando = "hoy"
	}
	return &dominio.Error{Codigo: dominio.ErrPagoCerrado.Codigo,
		Mensaje: "Este pago ya lo marcó " + f.CerradoPorNombre + " " + cuando + " a las " + en.Format("15:04") + "."}
}
