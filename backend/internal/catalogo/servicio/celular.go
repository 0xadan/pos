package servicio

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"
	"unicode/utf8"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/operador"
)

// Precio y alta desde el celular (T-AND1-02, RF-23). Si se corta la señal el celular repite el pedido: la clave
// (SOLICITUD_CELULAR, de solo agregado) hace que se aplique una sola vez, en la misma transacción que el cambio.

const (
	solicitudPrecio = "PRECIO"
	solicitudAlta   = "ALTA"

	maxClaveCelular = 100
)

// SolicitudCelular es una fila de SOLICITUD_CELULAR. También guarda la clave del alta hecha en la PC
// (CrearProductoUnaVez).
type SolicitudCelular struct {
	Clave      string
	Tipo       string // PRECIO o ALTA
	ProductoID int64
	// Huella es el SHA-256 de los datos pedidos: la misma clave con otros datos se rechaza.
	Huella string
	// PrecioAntesCentavos es nil en un alta.
	PrecioAntesCentavos *dinero.Centavos
	PrecioCentavos      dinero.Centavos
	EtiquetaID          *int64
	UsuarioID           int64
	DispositivoID       int64
	CreatedAt           time.Time
}

// PrecioCelular pide cambiar el precio de venta (el del kilo en un pesable) de un producto.
type PrecioCelular struct {
	ProductoID int64
	Precio     dinero.Centavos
	// Visto es el precio que el celular tenía en pantalla.
	Visto          dinero.Centavos
	Clave          string
	ConfirmarGrupo bool
}

// ResultadoPrecioCelular es lo que se le contesta al celular.
type ResultadoPrecioCelular struct {
	Producto           dominio.Producto
	PrecioAntes        dinero.Centavos
	ProductosCambiados int
	// EtiquetaID es la etiqueta pendiente de este producto (nil si el precio no cambió); EtiquetaIDs, las de todos
	// los productos que cambiaron (en un grupo, más de una).
	EtiquetaID  *int64
	EtiquetaIDs []int64
}

// AltaCelular es el alta rápida desde el celular: solo productos por unidad.
type AltaCelular struct {
	Codigo      string // "" = sin código de barras
	Nombre      string
	Marca       *string
	CategoriaID int64
	Precio      dinero.Centavos
	// Costo es opcional (0 = sin costo). IVAPB y OtrosPB son los impuestos a sumarle (0 y 0 = ya es el final, RF-92).
	Costo   dinero.Centavos
	IVAPB   dinero.PuntosBasicos
	OtrosPB dinero.PuntosBasicos
	VenceEl *string // "AAAA-MM-DD"; nil = sin fecha (RF-36)
	Clave   string
}

// ResultadoAltaCelular es el producto creado; Repetida = la clave ya se había usado y no se creó nada.
type ResultadoAltaCelular struct {
	Producto   dominio.Producto
	EtiquetaID *int64
	Repetida   bool
}

func claveCelularValida(clave string) error {
	if n := utf8.RuneCountInString(clave); n < 1 || n > maxClaveCelular {
		return dominio.DatosInvalidos("Los datos enviados no son válidos.")
	}
	return nil
}

func huellaCelular(datos ...any) (string, error) {
	b, err := json.Marshal(datos)
	if err != nil {
		return "", fmt.Errorf("armar la huella: %w", err)
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:]), nil
}

// solicitudPrevia busca la clave: si está con otra huella es clave_repetida.
func (s *Servicio) solicitudPrevia(ctx context.Context, tx db.Ejecutor, clave, huella string) (SolicitudCelular, bool, error) {
	previa, hay, err := s.repo.LeerSolicitudCelular(ctx, tx, clave)
	if err != nil || !hay {
		return previa, false, err
	}
	if previa.Huella != huella {
		return previa, false, dominio.ErrPedidoRepetido
	}
	return previa, true, nil
}

func precioDeVenta(p dominio.Producto) dinero.Centavos {
	v := p.PrecioVentaCentavos
	if p.Tipo == dominio.TipoPesable {
		v = p.PrecioKgCentavos
	}
	if v == nil {
		return 0
	}
	return *v
}

// CambiarPrecioDesdeCelular cambia un precio con el precio visto y clave de solicitud (RF-23, RF-93, RN-21). Todo va
// en una transacción; solo el intento por debajo del costo se anota aparte, porque la transacción se deshace.
func (s *Servicio) CambiarPrecioDesdeCelular(ctx context.Context, pedido PrecioCelular) (ResultadoPrecioCelular, error) {
	var res ResultadoPrecioCelular
	if err := claveCelularValida(pedido.Clave); err != nil {
		return res, err
	}
	if pedido.Precio <= 0 {
		return res, dominio.DatosInvalidos("El precio tiene que ser mayor a $0.")
	}
	huella, err := huellaCelular(solicitudPrecio, pedido.ProductoID, pedido.Precio, pedido.Visto)
	if err != nil {
		return res, err
	}
	// Sin operador se trata como Cajero.
	op, hayOp := operador.De(ctx)
	esDueno := hayOp && op.Rol == operador.RolDueno

	err = s.enTxConPrecios(ctx, func(ctx context.Context, tx db.Ejecutor) error {
		res = ResultadoPrecioCelular{EtiquetaIDs: []int64{}}
		previa, repetida, err := s.solicitudPrevia(ctx, tx, pedido.Clave, huella)
		if err != nil {
			return err
		}
		if repetida {
			return s.precioYaAplicado(ctx, tx, previa, &res)
		}
		actual, err := s.repo.LeerProducto(ctx, tx, pedido.ProductoID)
		if err != nil {
			return err
		}
		if !actual.Activo {
			return dominio.ErrProductoDeBaja
		}
		if actual.Tipo == dominio.TipoPrecioLibre {
			return dominio.ErrSinPrecioFijo
		}
		antes := precioDeVenta(actual)
		if antes != pedido.Visto {
			return s.precioCambiadoPorOtro(ctx, tx, actual)
		}
		if actual.GrupoPrecioID != nil {
			if !esDueno {
				return dominio.ErrGrupoSoloDueno
			}
			if !pedido.ConfirmarGrupo {
				return dominio.ConfirmarGrupo(actual.GrupoPrecio.Nombre, actual.GrupoPrecio.CantidadProductos)
			}
		}
		// CP-105: el Cajero no baja del costo cargado (con costo 0 no hay piso).
		if !esDueno && pedido.Precio != antes && pedido.Precio < actual.CostoCentavos {
			return dominio.ErrPrecioMuyBajo
		}
		cambio := dominio.PreciosACambiar{PrecioVentaCentavos: &pedido.Precio}
		if actual.Tipo == dominio.TipoPesable {
			cambio = dominio.PreciosACambiar{PrecioKgCentavos: &pedido.Precio}
		}
		_, n, err := s.cambiarPreciosContandoTx(ctx, tx, actual.ID, cambio, dominio.OrigenManual, "")
		if err != nil {
			return err
		}
		res.Producto, res.PrecioAntes, res.ProductosCambiados = actual, antes, n
		if n > 0 {
			if res.EtiquetaID, res.EtiquetaIDs, err = s.etiquetasPendientesDe(ctx, tx, actual); err != nil {
				return err
			}
		}
		return s.anotarSolicitud(ctx, tx, SolicitudCelular{Clave: pedido.Clave, Tipo: solicitudPrecio,
			ProductoID: actual.ID, Huella: huella, PrecioAntesCentavos: &antes, PrecioCentavos: pedido.Precio,
			EtiquetaID: res.EtiquetaID})
	})
	if errors.Is(err, dominio.ErrPrecioMuyBajo) {
		s.anotarPrecioBajo(ctx, pedido)
	}
	if err != nil {
		return ResultadoPrecioCelular{}, fmt.Errorf("cambiar el precio del producto %d desde el celular: %w", pedido.ProductoID, err)
	}
	s.despertarPLU()
	if res.Producto, err = s.Producto(ctx, res.Producto.ID); err != nil {
		return ResultadoPrecioCelular{}, err
	}
	return res, nil
}

// precioYaAplicado arma la respuesta de una clave repetida con lo guardado, sin escribir.
func (s *Servicio) precioYaAplicado(ctx context.Context, tx db.Ejecutor, previa SolicitudCelular, res *ResultadoPrecioCelular) error {
	p, err := s.repo.LeerProducto(ctx, tx, previa.ProductoID)
	if err != nil {
		return err
	}
	res.Producto, res.EtiquetaID = p, previa.EtiquetaID
	if previa.PrecioAntesCentavos != nil {
		res.PrecioAntes = *previa.PrecioAntesCentavos
	}
	if res.PrecioAntes == previa.PrecioCentavos {
		return nil
	}
	res.ProductosCambiados = 1
	if previa.EtiquetaID != nil {
		res.EtiquetaIDs = []int64{*previa.EtiquetaID}
	}
	if p.GrupoPrecio == nil {
		return nil
	}
	// En un grupo se guarda solo la etiqueta de este producto: las otras son las que sigan pendientes.
	res.ProductosCambiados = p.GrupoPrecio.CantidadProductos
	_, ids, err := s.etiquetasPendientesDe(ctx, tx, p)
	if err != nil {
		return err
	}
	for _, id := range ids {
		if previa.EtiquetaID == nil || id != *previa.EtiquetaID {
			res.EtiquetaIDs = append(res.EtiquetaIDs, id)
		}
	}
	return nil
}

// etiquetasPendientesDe devuelve la etiqueta pendiente del producto y las de todo su grupo (o solo la suya).
func (s *Servicio) etiquetasPendientesDe(ctx context.Context, tx db.Ejecutor, p dominio.Producto) (*int64, []int64, error) {
	productos := []int64{p.ID}
	if p.GrupoPrecioID != nil {
		miembros, err := s.repo.ListarProductosDeGrupo(ctx, tx, *p.GrupoPrecioID, true)
		if err != nil {
			return nil, nil, err
		}
		productos = productos[:0]
		for _, m := range miembros {
			productos = append(productos, m.ID)
		}
	}
	var propia *int64
	ids := []int64{}
	for _, pid := range productos {
		et, hay, err := s.repo.LeerEtiquetaPendiente(ctx, tx, pid)
		if err != nil {
			return nil, nil, err
		}
		if !hay {
			continue
		}
		ids = append(ids, et.ID)
		if pid == p.ID {
			propia = &et.ID
		}
	}
	return propia, ids, nil
}

// precioCambiadoPorOtro dice cuánto vale ahora, quién lo cambió y cuándo.
func (s *Servicio) precioCambiadoPorOtro(ctx context.Context, tx db.Ejecutor, p dominio.Producto) error {
	e := &dominio.PrecioCambio{Actual: precioDeVenta(p), CambiadoEn: p.PrecioActualizadoEn}
	campo := dominio.CampoPrecioVenta
	if p.Tipo == dominio.TipoPesable {
		campo = dominio.CampoPrecioKg
	}
	historial, err := s.repo.ListarHistorial(ctx, tx, p.ID)
	if err != nil {
		return err
	}
	var ultimo dominio.HistorialPrecio
	for _, h := range historial {
		if h.Campo == campo && h.ID > ultimo.ID {
			ultimo = h
		}
	}
	if ultimo.ID != 0 {
		e.Usuario, e.CambiadoEn = ultimo.Usuario, ultimo.FechaHora
	}
	return e
}

// anotarSolicitud completa quién pidió y cuándo, y guarda la clave.
func (s *Servicio) anotarSolicitud(ctx context.Context, tx db.Ejecutor, sol SolicitudCelular) error {
	quien, err := s.actor(ctx, tx)
	if err != nil {
		return err
	}
	sol.UsuarioID, sol.DispositivoID, sol.CreatedAt = quien.UsuarioID, quien.DispositivoID, s.ahora()
	return s.repo.InsertarSolicitudCelular(ctx, tx, sol)
}

// detallePrecioBajo es el detalle_json de PRECIO_BAJO_RECHAZADO (sin el costo).
type detallePrecioBajo struct {
	Pedido dinero.Centavos `json:"precio_pedido_centavos"`
	Actual dinero.Centavos `json:"precio_actual_centavos"`
}

// anotarPrecioBajo audita el intento en su propia transacción (RN-21). Si falla, el precio igual no se cambió.
func (s *Servicio) anotarPrecioBajo(ctx context.Context, pedido PrecioCelular) {
	// Si el celular corta el pedido, el intento igual queda anotado.
	ctx = context.WithoutCancel(ctx)
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		quien, err := s.actor(ctx, tx)
		if err != nil {
			return err
		}
		pid := pedido.ProductoID
		_, err = s.aud.Registrar(ctx, tx, auditoria.Entrada{
			UsuarioID:     quien.UsuarioID,
			DispositivoID: quien.DispositivoID,
			Accion:        AccionPrecioBajoRechazado,
			Entidad:       entidadProducto,
			EntidadID:     &pid,
			Detalle:       detallePrecioBajo{pedido.Precio, pedido.Visto},
		})
		return err
	})
	if err != nil {
		slog.Error("celular: no se pudo auditar el precio rechazado", "producto", pedido.ProductoID, "error", err)
	}
}

// maxSubaCelularPB es la suba más grande que se calcula desde el celular (100 %).
const maxSubaCelularPB = 10_000

// PrecioSubido calcula el precio de los botones «+5 %»: el mismo redondeo que un aumento por porcentaje de la PC
// (RF-40), sobre el precio que se ve (el del kilo en un pesable). No guarda nada. El piso de costo vale para quien ve
// el costo (Dueño y Encargado): al Cajero ese número le diría el costo, y el guardado ya se lo rechaza.
func (s *Servicio) PrecioSubido(ctx context.Context, productoID int64, porcentaje dinero.PuntosBasicos, desde dinero.Centavos) (dinero.Centavos, error) {
	if porcentaje < 1 || porcentaje > maxSubaCelularPB || desde <= 0 || desde > dinero.MaxImporteCentavos {
		return 0, dominio.DatosInvalidos("Los datos enviados no son válidos.")
	}
	p, err := s.Producto(ctx, productoID)
	if err != nil {
		return 0, err
	}
	if !p.Activo {
		return 0, dominio.ErrProductoDeBaja
	}
	if p.Tipo == dominio.TipoPrecioLibre {
		return 0, dominio.ErrSinPrecioFijo
	}
	var costo dinero.Centavos
	if op, ok := operador.De(ctx); ok && (op.Rol == operador.RolDueno || op.Rol == operador.RolEncargado) {
		costo = p.CostoCentavos
	}
	v, err := dominio.CalcularAumento(desde, costo,
		dominio.PedidoAumento{Tipo: dominio.AumentoPorcentaje, ValorPB: porcentaje}, s.multiplo())
	if errors.Is(err, dinero.ErrDesborde) || (err == nil && v > dinero.MaxImporteCentavos) {
		return 0, dominio.DatosInvalidos("Ese precio es demasiado grande.")
	}
	return v, err
}

// AltaDesdeCelular crea un producto por unidad, con o sin código de barras, una sola vez por clave (RF-34, CP-74).
func (s *Servicio) AltaDesdeCelular(ctx context.Context, a AltaCelular) (ResultadoAltaCelular, error) {
	var res ResultadoAltaCelular
	if err := claveCelularValida(a.Clave); err != nil {
		return res, err
	}
	if a.Precio <= 0 {
		return res, dominio.DatosInvalidos("El precio tiene que ser mayor a $0.")
	}
	if a.Costo < 0 || a.Costo > dinero.MaxImporteCentavos {
		return res, dominio.DatosInvalidos("El costo no es válido.")
	}
	vence, err := dominio.ValidarVenceEl(a.VenceEl)
	if err != nil {
		return res, err
	}
	datos := []any{solicitudAlta, a.Codigo, a.Nombre, a.Marca, a.CategoriaID, a.Precio}
	if a.Costo != 0 || a.IVAPB != 0 || a.OtrosPB != 0 { // sin costo, las claves de antes siguen valiendo
		datos = append(datos, a.Costo, a.IVAPB, a.OtrosPB)
	}
	if vence != nil {
		datos = append(datos, *vence)
	}
	huella, err := huellaCelular(datos...)
	if err != nil {
		return res, err
	}
	var id int64
	err = s.enTxConPrecios(ctx, func(ctx context.Context, tx db.Ejecutor) error {
		res = ResultadoAltaCelular{}
		previa, repetida, err := s.solicitudPrevia(ctx, tx, a.Clave, huella)
		if err != nil {
			return err
		}
		if repetida {
			id, res.EtiquetaID, res.Repetida = previa.ProductoID, previa.EtiquetaID, true
			return nil
		}
		if a.Codigo != "" {
			creado, err := s.CrearProductoConCodigoTx(ctx, tx, DatosProductoRapido{Codigo: a.Codigo, Nombre: a.Nombre,
				Marca: a.Marca, CategoriaID: a.CategoriaID, PrecioVentaCentavos: a.Precio, CostoCentavos: a.Costo, IVAPB: a.IVAPB, OtrosPB: a.OtrosPB})
			if err != nil {
				return err
			}
			id = creado.Producto.ID
		} else {
			precio := a.Precio
			d, err := dominio.ValidarProducto(dominio.DatosProducto{Nombre: a.Nombre, Marca: a.Marca,
				CategoriaID: a.CategoriaID, Tipo: dominio.TipoNormal, PrecioVentaCentavos: &precio, CostoCentavos: a.Costo})
			if err != nil {
				return err
			}
			if a.IVAPB != 0 || a.OtrosPB != 0 {
				if d, err = s.sumarIVATx(ctx, tx, d, a.IVAPB, a.OtrosPB); err != nil {
					return err
				}
			}
			p, err := s.crearProductoTx(ctx, tx, d, nil)
			if err != nil {
				return err
			}
			id = p.ID
		}
		creado, err := s.repo.LeerProducto(ctx, tx, id)
		if err != nil {
			return err
		}
		// RN-30: nunca por debajo del costo final, tampoco el Dueño desde el celular.
		if creado.CostoCentavos > a.Precio {
			return dominio.ErrPrecioBajoCosto
		}
		if vence != nil { // recién creado no tiene movimientos de stock: siempre se puede fechar (RF-36)
			if err := s.repo.FijarVenceEl(ctx, tx, id, vence, s.ahora()); err != nil {
				return err
			}
		}
		if res.EtiquetaID, _, err = s.etiquetasPendientesDe(ctx, tx, dominio.Producto{ID: id}); err != nil {
			return err
		}
		return s.anotarSolicitud(ctx, tx, SolicitudCelular{Clave: a.Clave, Tipo: solicitudAlta, ProductoID: id,
			Huella: huella, PrecioCentavos: a.Precio, EtiquetaID: res.EtiquetaID})
	})
	if err != nil {
		return ResultadoAltaCelular{}, fmt.Errorf("alta de un producto desde el celular: %w", err)
	}
	if res.Producto, err = s.Producto(ctx, id); err != nil {
		return ResultadoAltaCelular{}, err
	}
	return res, nil
}
