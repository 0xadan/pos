package servicio

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/solicitud"
)

// Listas de precios de corredores (T-PC6-01, RF-17, RN-17). Una cotización es un dato histórico por
// (proveedor, producto, vigencia_desde): nunca cambia producto.costo_centavos, ni historial de precios,
// ni auditoría. El permiso «solo Dueño» lo aplica shared/permisos.

// maxMaxTextoLista son los topes de texto de un ítem (coinciden con los CHECK de la tabla).
const (
	maxDescripcionItemLista = 200
	maxCodigoItemLista      = 64
	maxProductosComparacion = 500
)

// ItemListaNuevo es una línea confirmada de una lista.
type ItemListaNuevo struct {
	ProductoID          int64
	CodigoProveedor     string
	Descripcion         string
	UnidadesPorPack     int64
	PrecioCostoCentavos dinero.Centavos
	ConfianzaPB         int // 0 a 10000
}

// PedidoLista confirma una lista leída. ClaveSolicitud hace idempotente el reintento; ListaToken
// identifica la lectura (una carga por lectura).
type PedidoLista struct {
	ClaveSolicitud string
	ListaToken     string
	ProveedorID    int64
	VigenciaDesde  string // AAAA-MM-DD, no futura en Buenos Aires
	Items          []ItemListaNuevo
	PreciosConIVA  *bool     // nil = la lista no lo aclara
	costoVisto     bool      // un costo visto con la calculadora del celular (RF-42)
	vistoEn        time.Time // cuándo se vio, si se anotó sin conexión (RN-29); cero = ahora
}

// FiltroComparacion filtra la comparación; los ceros son «sin filtro». Texto busca en el nombre del
// producto (contiene, sin distinguir mayúsculas ASCII).
type FiltroComparacion struct {
	ProductoID  int64
	ProductoIDs []int64 // lote de productos (además de ProductoID, si viene)
	Texto       string
}

// FilaCotizacion es una cotización con los datos del producto, tal como la lee el repositorio.
type FilaCotizacion struct {
	ProductoID          int64
	ProductoNombre      string
	ProductoTipo        dominio.Tipo
	CostoActualCentavos dinero.Centavos
	CostoActualReal     bool
	dominio.CotizacionLista
}

// hashPedidoLista es el sha256 hex del cuerpo normalizado: sin el orden de los ítems.
func hashPedidoLista(p PedidoLista) string {
	items := slices.Clone(p.Items)
	slices.SortFunc(items, func(a, b ItemListaNuevo) int { return int(a.ProductoID - b.ProductoID) })
	var b strings.Builder
	fmt.Fprintf(&b, "lista-v1|%d|%s|%s", p.ProveedorID, p.ListaToken, p.VigenciaDesde)
	for _, it := range items {
		fmt.Fprintf(&b, "|%d;%q;%q;%d;%d;%d", it.ProductoID, it.CodigoProveedor, it.Descripcion, it.UnidadesPorPack, it.PrecioCostoCentavos, it.ConfianzaPB)
	}
	// Solo si viene: las claves guardadas antes de este campo siguen valiendo.
	if p.PreciosConIVA != nil {
		fmt.Fprintf(&b, "|iva=%t", *p.PreciosConIVA)
	}
	h := sha256.Sum256([]byte(b.String()))
	return hex.EncodeToString(h[:])
}

// GuardarListaProveedor guarda la carga y sus ítems en una transacción. Misma clave y mismos datos
// devuelve la carga original (nueva = false); misma clave con otros datos es clave_repetida; una lista
// ya guardada con otra clave es lista_ya_cargada.
func (s *Servicio) GuardarListaProveedor(ctx context.Context, p PedidoLista) (c dominio.CargaLista, nueva bool, err error) {
	if strings.TrimSpace(p.ClaveSolicitud) == "" {
		return dominio.CargaLista{}, false, dominio.DatosInvalidos("Falta la clave de la solicitud.")
	}
	if !solicitud.ClaveValida(p.ClaveSolicitud) {
		return dominio.CargaLista{}, false, dominio.DatosInvalidos("La clave de la solicitud no es válida.")
	}
	if strings.TrimSpace(p.ListaToken) == "" {
		return dominio.CargaLista{}, false, dominio.DatosInvalidos("Esa lista no existe. Subila de nuevo.")
	}
	p.Items = slices.Clone(p.Items)
	for i := range p.Items {
		p.Items[i].CodigoProveedor = strings.TrimSpace(p.Items[i].CodigoProveedor)
		p.Items[i].Descripcion = strings.TrimSpace(p.Items[i].Descripcion)
	}
	return s.guardarCarga(ctx, p, hashPedidoLista(p))
}

// guardarCarga guarda una lista o un costo visto. El de un costo visto llega sin fecha: es la de hoy, y su huella no la
// lleva, así repetirlo pasada la medianoche no lo rechaza.
func (s *Servicio) guardarCarga(ctx context.Context, p PedidoLista, hash string) (c dominio.CargaLista, nueva bool, err error) {
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) (err error) {
		c, nueva, err = s.guardarCargaTx(ctx, tx, p, hash)
		return err
	})
	if err != nil {
		return dominio.CargaLista{}, false, fmt.Errorf("guardar lista de proveedor: %w", err)
	}
	return c, nueva, nil
}

func (s *Servicio) guardarCargaTx(ctx context.Context, tx db.Ejecutor, p PedidoLista, hash string) (c dominio.CargaLista, nueva bool, err error) {
	quien, err := s.actor(ctx, tx)
	if err != nil {
		return c, false, err
	}
	previa, hashPrevio, ok, err := s.repo.LeerCargaListaPorClave(ctx, tx, p.ClaveSolicitud)
	if err != nil {
		return c, false, err
	}
	if ok {
		if hashPrevio != hash {
			return c, false, dominio.ErrClaveRepetida
		}
		return previa, false, nil
	}
	if p.ProveedorID < 1 {
		return c, false, dominio.DatosInvalidos("Elegí el proveedor.")
	}
	if err := s.proveedorActivo(ctx, tx, p.ProveedorID); err != nil {
		return c, false, err
	}
	ahora := s.ahora()
	if p.costoVisto {
		visto := ahora
		if !p.vistoEn.IsZero() {
			visto = p.vistoEn
		}
		p.VigenciaDesde = visto.In(zonaCompras).Format(time.DateOnly)
	}
	if !fechaValida(p.VigenciaDesde) || p.VigenciaDesde > ahora.In(zonaCompras).Format(time.DateOnly) {
		return c, false, dominio.DatosInvalidos("Elegí una fecha de vigencia válida.")
	}
	if len(p.Items) == 0 {
		return c, false, dominio.DatosInvalidos("Confirmá al menos un producto de la lista.")
	}
	if len(p.Items) > dominio.MaxItemsCarga {
		return c, false, dominio.DatosInvalidos("Son demasiados productos para guardar juntos.")
	}
	if ya, err := s.repo.ExisteCargaListaPorToken(ctx, tx, p.ListaToken); err != nil || ya {
		if err == nil {
			err = dominio.ErrListaYaCargada
		}
		return c, false, err
	}
	items, err := s.itemsLista(ctx, tx, p.Items, p.costoVisto)
	if err != nil {
		return c, false, err
	}
	id, err := s.repo.InsertarCargaLista(ctx, tx, dominio.CargaLista{
		ListaToken: p.ListaToken, ProveedorID: p.ProveedorID, UsuarioID: quien.UsuarioID, DispositivoID: quien.DispositivoID,
		VigenciaDesde: p.VigenciaDesde, PreciosConIVA: p.PreciosConIVA, CostoVisto: p.costoVisto, ItemsGuardados: len(items), CreatedAt: ahora, Items: items,
	}, p.ClaveSolicitud, hash)
	if err != nil {
		return c, false, err
	}
	c, err = s.repo.LeerCargaLista(ctx, tx, id)
	return c, err == nil, err
}

// itemsLista valida cada línea contra su producto (activo, no genérico) y calcula el costo unitario. Un costo visto no
// trae descripción: va el nombre del producto.
func (s *Servicio) itemsLista(ctx context.Context, tx db.Ejecutor, nuevos []ItemListaNuevo, costoVisto bool) ([]dominio.ItemLista, error) {
	vistos := make(map[int64]bool, len(nuevos))
	out := make([]dominio.ItemLista, 0, len(nuevos))
	for _, n := range nuevos {
		if vistos[n.ProductoID] {
			return nil, dominio.DatosInvalidos("Ese producto está dos veces en la lista. Elegí una sola cotización.")
		}
		vistos[n.ProductoID] = true
		prod, err := s.repo.LeerProducto(ctx, tx, n.ProductoID)
		if errors.Is(err, dominio.ErrNoExiste) {
			return nil, dominio.DatosInvalidos("Ese producto no existe.")
		}
		if err != nil {
			return nil, err
		}
		if !prod.Activo {
			return nil, dominio.DatosInvalidos("Ese producto está dado de baja.")
		}
		if prod.Tipo != dominio.TipoNormal && prod.Tipo != dominio.TipoPesable {
			return nil, dominio.DatosInvalidos("Los genéricos no se cargan en listas de proveedores.")
		}
		if n.UnidadesPorPack < 1 || n.UnidadesPorPack > dominio.MaxPackLista {
			return nil, dominio.DatosInvalidos("El pack tiene que ser de 1 a 9999 unidades.")
		}
		if prod.Tipo == dominio.TipoPesable && n.UnidadesPorPack != 1 {
			return nil, dominio.DatosInvalidos("Los pesables se cotizan por kilo, no por pack.")
		}
		if n.PrecioCostoCentavos <= 0 {
			return nil, dominio.DatosInvalidos("El costo tiene que ser mayor que cero.")
		}
		if n.PrecioCostoCentavos > dinero.MaxImporteCentavos {
			return nil, dominio.DatosInvalidos("El costo es demasiado grande.")
		}
		unitario, err := dominio.CostoUnitarioLista(n.PrecioCostoCentavos, n.UnidadesPorPack)
		if errors.Is(err, dominio.ErrCostoUnitarioMenorCentavo) {
			return nil, dominio.DatosInvalidos("El costo por unidad queda en menos de un centavo. Revisá el pack.")
		}
		if err != nil {
			return nil, err
		}
		if n.ConfianzaPB < 0 || n.ConfianzaPB > 10000 {
			return nil, dominio.DatosInvalidos("La confianza no es válida.")
		}
		if costoVisto {
			n.Descripcion = recortarRunas(prod.Nombre, maxDescripcionItemLista)
		}
		if d := utf8.RuneCountInString(n.Descripcion); d < 1 || d > maxDescripcionItemLista || utf8.RuneCountInString(n.CodigoProveedor) > maxCodigoItemLista {
			return nil, dominio.DatosInvalidos("Los datos enviados no son válidos.")
		}
		out = append(out, dominio.ItemLista{
			ProductoID: n.ProductoID, ProductoNombre: prod.Nombre, ProductoTipo: prod.Tipo,
			CodigoProveedor: n.CodigoProveedor, Descripcion: n.Descripcion, UnidadesPorPack: n.UnidadesPorPack,
			PrecioCostoCentavos: n.PrecioCostoCentavos, CostoUnitarioCentavos: unitario, ConfianzaPB: n.ConfianzaPB,
		})
	}
	return out, nil
}

// CompararListas compara, por producto, la última cotización de cada proveedor activo, normalizada a
// costo por unidad. Orden: nombre del producto e id. Funciona sin internet.
func (s *Servicio) CompararListas(ctx context.Context, f FiltroComparacion) ([]dominio.ComparacionProducto, error) {
	out, _, err := s.CompararListasPagina(ctx, f)
	return out, err
}

// CompararListasPagina es CompararListas y además avisa (hayMas) si había más de 500 productos y se cortó.
// El tope se aplica en SQL: se piden 501 productos para saber si hubo más.
func (s *Servicio) CompararListasPagina(ctx context.Context, f FiltroComparacion) (out []dominio.ComparacionProducto, hayMas bool, err error) {
	f.Texto = strings.TrimSpace(f.Texto)
	filas, err := s.repo.ListarUltimasCotizaciones(ctx, s.base.Lector(), f, maxProductosComparacion+1)
	if err != nil {
		return nil, false, err
	}
	for i := 0; i < len(filas); {
		j := i
		var cots []dominio.CotizacionLista
		for ; j < len(filas) && filas[j].ProductoID == filas[i].ProductoID; j++ {
			cots = append(cots, filas[j].CotizacionLista)
		}
		cmp, err := dominio.CompararCotizaciones(cots)
		if err != nil {
			return nil, false, fmt.Errorf("comparar cotizaciones del producto %d: %w", filas[i].ProductoID, err)
		}
		if len(out) >= maxProductosComparacion {
			return out, true, nil
		}
		out = append(out, dominio.ComparacionProducto{
			ProductoID: filas[i].ProductoID, ProductoNombre: filas[i].ProductoNombre, ProductoTipo: filas[i].ProductoTipo,
			CostoActualCentavos: filas[i].CostoActualCentavos, CostoActualReal: filas[i].CostoActualReal,
			ComparacionCotizaciones: cmp,
		})
		i = j
	}
	return out, false, nil
}

// CargaListaPorToken devuelve la carga guardada de esa lectura; ok es false si todavía no se confirmó.
func (s *Servicio) CargaListaPorToken(ctx context.Context, token string) (dominio.CargaLista, bool, error) {
	return s.repo.LeerCargaListaPorToken(ctx, s.base.Lector(), token)
}

// ListasCargadas devuelve la última lista guardada de cada proveedor activo, la más nueva primero.
func (s *Servicio) ListasCargadas(ctx context.Context) ([]dominio.CargaLista, error) {
	return s.repo.ListarUltimasCargasLista(ctx, s.base.Lector())
}
