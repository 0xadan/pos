package servicio

import (
	"context"
	"errors"
	"strings"
	"time"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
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
	recibido, err := s.repo.RecibidoDePedido(ctx, q, id)
	if err != nil {
		return ComparacionPedido{}, err
	}
	pedido := make([]dominio.CantidadProducto, 0, len(p.Items))
	for _, it := range p.Items {
		pedido = append(pedido, dominio.CantidadProducto{ProductoID: it.ProductoID, Descripcion: it.Descripcion, Milesimas: it.Cantidad})
	}
	renglones, resumen := dominio.CompararPedido(pedido, recibido)
	return ComparacionPedido{Pedido: p, Compras: compras, Renglones: renglones, Resumen: resumen}, nil
}

// CerrarPedido pasa un pedido ENVIADO a RECIBIDO o ANULADO (a mano; nunca se cierra solo). Con compras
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
	CerradoEn      *time.Time
	CreatedAt      time.Time
}

// PagoVista es un pago con su situación respecto de hoy (solo si está PENDIENTE).
type PagoVista struct {
	PagoFila
	Situacion      *dominio.SituacionVencimiento
	DiasParaVencer *int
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
			if previa.ProveedorID != p.ProveedorID || previa.Concepto != concepto || previa.Monto != p.Monto || previa.Vence != p.Vence {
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
				return dominio.ErrPagoRepetido
			}
		}
		id, err := s.repo.InsertarPago(ctx, tx, NuevoPago{ProveedorID: p.ProveedorID, UsuarioID: act.UsuarioID,
			Concepto: concepto, Monto: p.Monto, Vence: p.Vence, Clave: p.ClaveSolicitud, Ahora: s.ahora()})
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

// CerrarPago marca un pago PENDIENTE como PAGADO o ANULADO. Solo cambia el estado: no mueve caja ni
// toca compras. Los dos estados son finales.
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
			return dominio.ErrPagoCerrado
		}
		ok, err := s.repo.CerrarPago(ctx, tx, id, destino, act.UsuarioID, s.ahora())
		if err != nil {
			return err
		}
		if !ok {
			return dominio.ErrPagoCerrado
		}
		f, err = s.repo.LeerPago(ctx, tx, id)
		if err != nil {
			return err
		}
		v = s.vistaPago(f, dominio.DiaLocal(s.ahora()))
		return nil
	})
	return v, err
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
