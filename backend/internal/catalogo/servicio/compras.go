package servicio

import (
	"context"
	"errors"
	"fmt"
	"pos/backend/internal/shared/reloj"
	"strings"
	"time"
	_ "time/tzdata" // la zona de Argentina va dentro del binario

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/solicitud"
)

// Compras manuales a proveedores (T-PC1-21, RF-65, RF-37, RN-17, RN-21).

// PedidoCompra es el alta de una compra. ClaveSolicitud la hace idempotente.
type PedidoCompra struct {
	ClaveSolicitud        string
	ProveedorID           int64
	Fecha                 string // YYYY-MM-DD, día local
	NumeroComprobante     *string
	AceptarNumeroRepetido bool
	Lineas                []dominio.LineaCompra
	// Origen es COMPRA.origen: "" = MANUAL; "BOLETA_IA" para la compra de una boleta leída por la IA.
	Origen string
	// ArchivoPath es la foto de la boleta (relativa); solo con origen BOLETA_IA. Un archivo, una compra.
	ArchivoPath *string
	// PedidoID es el pedido ENVIADO del mismo proveedor al que responde la compra (RF-90); nil = ninguno.
	// Después se cambia solo con CambiarPedidoCompra.
	PedidoID *int64
	// Pago es «Ya la pagué» o «Queda a pagar» (RF-65, RF-43); nil = sin el dato (todo sigue como antes).
	Pago *PagoDeCompra
	// IVA y percepciones incluidos en el total, como figuran en la boleta; nil = sin desglose.
	IVACentavos          *dinero.Centavos
	PercepcionesCentavos *dinero.Centavos
	// Descuento de la boleta que se resta del total de las líneas; no cambia los costos.
	DescuentoCentavos *dinero.Centavos
}

// PagoDeCompra es cómo se paga la compra al cargarla. Con PENDIENTE hace falta Vence (YYYY-MM-DD) y se anota
// un pago pendiente en la agenda de proveedores por el total; con PAGADA no se crea nada (Vence se ignora).
type PagoDeCompra struct {
	Estado string
	Vence  string
}

// FiltroCompras filtra la lista. Los ceros son "sin filtro"; Desde y Hasta
// (YYYY-MM-DD) son inclusivos.
type FiltroCompras struct {
	Desde       string
	Hasta       string
	ProveedorID int64
}

// zonaCompras es America/Argentina/Buenos_Aires.
var zonaCompras = reloj.ZonaAR()

func fechaValida(f string) bool {
	_, err := time.Parse(time.DateOnly, f)
	return err == nil
}

// Compra devuelve una compra con sus ítems.
func (s *Servicio) Compra(ctx context.Context, id int64) (dominio.Compra, error) {
	return s.repo.LeerCompra(ctx, s.base.Lector(), id)
}

// Compras lista las compras (sin ítems), de la más nueva a la más vieja.
func (s *Servicio) Compras(ctx context.Context, f FiltroCompras) ([]dominio.Compra, error) {
	for _, d := range []string{f.Desde, f.Hasta} {
		if d != "" && !fechaValida(d) {
			return nil, dominio.DatosInvalidos("Esa fecha no es válida.")
		}
	}
	return s.repo.ListarCompras(ctx, s.base.Lector(), f)
}

// CompraPorArchivo devuelve la compra cargada con esa foto de boleta, si hay una (T-PC5-09).
func (s *Servicio) CompraPorArchivo(ctx context.Context, archivoPath string) (dominio.Compra, bool, error) {
	return s.repo.LeerCompraPorArchivo(ctx, s.base.Lector(), archivoPath)
}

// RegistrarCompra guarda la compra y actualiza los costos en una sola
// transacción. nueva es false si la clave ya se había usado: devuelve la
// compra guardada y no escribe nada.
func (s *Servicio) RegistrarCompra(ctx context.Context, p PedidoCompra) (c dominio.Compra, nueva bool, err error) {
	c, nueva, _, err = s.RegistrarCompraConAlertas(ctx, p)
	return c, nueva, err
}

// RegistrarCompraConAlertas es RegistrarCompra más las alertas de costo de RF-72: las líneas
// cuyo costo nuevo subió más que el umbral o dejó el margen por debajo del objetivo, en el
// orden de la compra. Si la clave ya se había usado no hay alertas.
func (s *Servicio) RegistrarCompraConAlertas(ctx context.Context, p PedidoCompra) (c dominio.Compra, nueva bool, alertas []dominio.RevisionCosto, err error) {
	if p.ClaveSolicitud == "" {
		return dominio.Compra{}, false, nil, dominio.DatosInvalidos("Falta la clave de la solicitud.")
	}
	if !solicitud.ClaveValida(p.ClaveSolicitud) {
		return dominio.Compra{}, false, nil, dominio.DatosInvalidos("La clave de la solicitud no es válida.")
	}
	origen := dominio.OrigenCompraManual
	var archivo *string
	switch p.Origen {
	case "", dominio.OrigenCompraManual:
		if p.ArchivoPath != nil {
			return dominio.Compra{}, false, nil, dominio.DatosInvalidos("Una compra a mano no lleva archivo.")
		}
	case dominio.OrigenCompraBoletaIA:
		origen = dominio.OrigenCompraBoletaIA
		if p.ArchivoPath == nil || strings.TrimSpace(*p.ArchivoPath) == "" {
			return dominio.Compra{}, false, nil, dominio.DatosInvalidos("Falta la foto de la boleta.")
		}
		a := *p.ArchivoPath
		archivo = &a
	default:
		return dominio.Compra{}, false, nil, dominio.DatosInvalidos("Ese origen de compra no es válido.")
	}
	var pagoCompra *dominio.PagoCompra
	if p.Pago != nil {
		switch p.Pago.Estado {
		case dominio.PagoCompraPagada:
			pagoCompra = &dominio.PagoCompra{Estado: dominio.PagoCompraPagada}
		case dominio.PagoCompraPendiente:
			if !fechaValida(p.Pago.Vence) {
				return dominio.Compra{}, false, nil, dominio.DatosInvalidos("Elegí cuándo vence el pago.")
			}
			pagoCompra = &dominio.PagoCompra{Estado: dominio.PagoCompraPendiente}
		default:
			return dominio.Compra{}, false, nil, dominio.DatosInvalidos("Elegí si ya la pagaste o si queda a pagar.")
		}
	}
	var numero *string
	if p.NumeroComprobante != nil {
		if n := strings.TrimSpace(*p.NumeroComprobante); n != "" {
			numero = &n
		}
	}
	err = s.enTxConPrecios(ctx, func(ctx context.Context, tx db.Ejecutor) error {
		alertas = nil
		quien, err := s.actor(ctx, tx)
		if err != nil {
			return err
		}
		previa, ok, err := s.repo.LeerCompraPorClave(ctx, tx, p.ClaveSolicitud)
		if err != nil || ok {
			// La clave se busca antes de validar el pedido: aunque ya esté cerrado, devuelve la primera.
			// Se compara con el elegido al cargarla, no con el vigente (CambiarPedidoCompra).
			if err == nil && !mismoPedido(previa.PedidoOriginalID, p.PedidoID) {
				return dominio.ErrSolicitudRepetida
			}
			c = previa
			return err
		}
		if err := s.proveedorActivo(ctx, tx, p.ProveedorID); err != nil {
			return err
		}
		if p.PedidoID != nil {
			if err := s.validarPedidoDeCompra(ctx, tx, *p.PedidoID, p.ProveedorID); err != nil {
				return err
			}
		}
		ahora := s.ahora()
		// El formato YYYY-MM-DD se puede comparar como texto.
		if !fechaValida(p.Fecha) || p.Fecha > ahora.In(zonaCompras).Format(time.DateOnly) {
			return dominio.DatosInvalidos("La fecha no es válida o es futura.")
		}
		if numero != nil && !p.AceptarNumeroRepetido {
			repetido, err := s.repo.ExisteNumeroCompra(ctx, tx, p.ProveedorID, *numero)
			if err != nil {
				return err
			}
			if repetido {
				return dominio.ErrNumeroRepetido
			}
		}
		if archivo != nil {
			// Una compra anulada no ocupa su boleta (RF-65).
			if previa, ya, err := s.repo.LeerCompraPorArchivo(ctx, tx, *archivo); err != nil || (ya && !previa.Anulada) {
				if err == nil {
					err = dominio.ErrBoletaYaCargada
				}
				return err
			}
		}
		items, previos, err := s.itemsCompra(ctx, tx, p.Lineas)
		if err != nil {
			return err
		}
		total, err := dominio.TotalCompra(items)
		if err != nil {
			return err
		}
		bruto := total
		if d := p.DescuentoCentavos; d != nil {
			if *d < 0 || *d >= total {
				return dominio.DatosInvalidos("El descuento tiene que ser menor que el total.")
			}
			total -= *d
		}
		iva, percepciones, err := dominio.DesgloseConBonificacion(bruto, total, p.IVACentavos, p.PercepcionesCentavos)
		if err != nil {
			return err
		}
		id, err := s.repo.InsertarCompra(ctx, tx, dominio.Compra{
			ProveedorID: p.ProveedorID, UsuarioID: quien.UsuarioID, Fecha: p.Fecha,
			NumeroComprobante: numero, TotalCentavos: total, Origen: origen, ArchivoPath: archivo, PedidoID: p.PedidoID,
			CreatedAt: ahora, Items: items, Pago: pagoCompra,
			IVACentavos: iva, PercepcionesCentavos: percepciones, DescuentoCentavos: p.DescuentoCentavos,
		}, p.ClaveSolicitud)
		if err != nil {
			return err
		}
		if pagoCompra != nil && pagoCompra.Estado == dominio.PagoCompraPendiente {
			// RF-43: el pago pendiente nace en la misma transacción que la compra. Su clave sale de la de
			// la compra: reintentar la compra devuelve la primera y no pasa por acá, así que no se duplica.
			concepto := dominio.ConceptoPagoCompra(p.Fecha, numero)
			if err := dominio.ValidarPagoPendiente(concepto, total, p.Pago.Vence, dominio.DiaLocal(ahora)); err != nil {
				return err
			}
			if _, err := s.repo.InsertarPago(ctx, tx, NuevoPago{ProveedorID: p.ProveedorID, UsuarioID: quien.UsuarioID,
				Concepto: concepto, Monto: total, Vence: p.Pago.Vence, Clave: "compra:" + p.ClaveSolicitud,
				Ahora: ahora, CompraID: &id}); err != nil {
				return err
			}
		}
		lote := fmt.Sprintf("compra-%d", id)
		origenPrecio := dominio.OrigenCompra
		if origen == dominio.OrigenCompraBoletaIA {
			origenPrecio = dominio.OrigenBoletaIA
		}
		for i, it := range items {
			if it.CostoUnitario > 0 {
				costo := it.CostoUnitario
				if _, err := s.cambiarPreciosTx(ctx, tx, it.ProductoID,
					dominio.PreciosACambiar{CostoCentavos: &costo}, origenPrecio, lote); err != nil {
					return err
				}
				r, err := s.revisarProducto(ctx, tx, previos[i], it.CostoUnitario)
				if err != nil {
					return err
				}
				if r.AlertaCosto || r.MargenBajo {
					alertas = append(alertas, r)
				}
			}
			if err := s.repo.AsignarProveedorSiFalta(ctx, tx, it.ProductoID, p.ProveedorID, ahora); err != nil {
				return err
			}
		}
		if err := s.sumarCompraStockTx(ctx, tx, quien, id, items); err != nil {
			return err
		}
		if _, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{UsuarioID: quien.UsuarioID, DispositivoID: quien.DispositivoID,
			Accion: AccionCompraCargada, Entidad: "compra", EntidadID: &id,
			Detalle: map[string]any{"proveedor_id": p.ProveedorID, "total_centavos": int64(total)}}); err != nil {
			return err
		}
		nueva = true
		c, err = s.repo.LeerCompra(ctx, tx, id)
		return err
	})
	if err != nil {
		return dominio.Compra{}, false, nil, fmt.Errorf("registrar compra: %w", err)
	}
	if !nueva {
		alertas = nil
	}
	return c, nueva, alertas, nil
}

// itemsCompra valida cada línea contra su producto, que tiene que estar activo.
// Devuelve también los productos como estaban antes de la compra (costo anterior, RF-72).
func (s *Servicio) itemsCompra(ctx context.Context, tx db.Ejecutor, lineas []dominio.LineaCompra) ([]dominio.ItemCompra, []dominio.Producto, error) {
	items := make([]dominio.ItemCompra, 0, len(lineas))
	previos := make([]dominio.Producto, 0, len(lineas))
	for _, l := range lineas {
		prod, err := s.repo.LeerProducto(ctx, tx, l.ProductoID)
		if errors.Is(err, dominio.ErrNoExiste) {
			return nil, nil, dominio.DatosInvalidos("Ese producto no existe.")
		}
		if err != nil {
			return nil, nil, err
		}
		if !prod.Activo {
			return nil, nil, dominio.ErrProductoDeBaja
		}
		it, err := dominio.NormalizarLinea(l, prod.Tipo)
		if err != nil {
			return nil, nil, err
		}
		it.Descripcion = prod.Nombre
		items = append(items, it)
		previos = append(previos, prod)
	}
	return items, previos, nil
}

func mismoPedido(a, b *int64) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}
