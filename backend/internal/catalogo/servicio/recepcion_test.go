// RF-98, CP-117 (T-AND3-06): anotar con el celular lo que llegó de un pedido.
package servicio_test

import (
	"errors"
	"strings"
	"testing"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/dinero"
)

// enviado manda al proveedor un pedido de 2 packs de 12 yerbas y 6 aceites sueltos.
func (e *entorno) enviado(clave string) (pedidoID, proveedor, yerba, aceite int64) {
	e.t.Helper()
	yerba = e.yerbaConCosto().ID
	aceite = e.normal("Aceite", nil, nil, 300_000).ID
	pedidoID, proveedor = e.borrador(clave, dominio.DatosItemPedido{ProductoID: yerba, Cantidad: 24_000, UnidadesPorPack: 12}, unidades(aceite, 6))
	if _, err := e.svc.EnviarPedido(e.comoDueno(), pedidoID, nil); err != nil {
		e.t.Fatal(err)
	}
	e.paso()
	return pedidoID, proveedor, yerba, aceite
}

// llegaron arma lo que manda el celular: lo que ve en cada renglón y cuánto llegó, en ese orden.
func (e *entorno) llegaron(pedidoID int64, cantidades ...dinero.Milesimas) []dominio.RenglonRecibido {
	e.t.Helper()
	v, err := e.svc.RecepcionDePedido(e.comoDueno(), pedidoID)
	if err != nil {
		e.t.Fatal(err)
	}
	if len(v.PorRecibir) != len(cantidades) {
		e.t.Fatalf("por recibir = %+v; quiero %d renglones", v.PorRecibir, len(cantidades))
	}
	out := make([]dominio.RenglonRecibido, len(cantidades))
	for i, x := range v.PorRecibir {
		out[i] = dominio.RenglonRecibido{ItemID: x.ID, Esperada: x.Esperada, Recibida: cantidades[i]}
	}
	return out
}

func (e *entorno) recibir(pedidoID int64, clave string, rs []dominio.RenglonRecibido, quieroNueva bool) {
	e.t.Helper()
	nueva, err := e.svc.RecibirPedido(e.comoDueno(), pedidoID, clave, rs)
	if err != nil || nueva != quieroNueva {
		e.t.Fatalf("recibir %s = %v, %v", clave, nueva, err)
	}
	e.paso()
}

const quietoAlRecibir = `SELECT (SELECT count(*) FROM compra) + (SELECT count(*) FROM movimiento_stock) + (SELECT count(*) FROM movimiento_caja)
	+ (SELECT count(*) FROM historial_precio) + (SELECT count(*) FROM pedido_proveedor WHERE estado <> 'ENVIADO')`

// CP-117: pedí 2 packs y llegó 1. Queda 1 recibido y 1 que faltó, y nada más se mueve.
func TestRecepcion_ConFaltante_CP117(t *testing.T) {
	e := nuevoEntorno(t, true)
	id, _, yerba, _ := e.enviado("r-1")
	antes := e.contar(quietoAlRecibir)
	rs := e.llegaron(id, 12_000, 6_000)
	e.recibir(id, "k-1", rs, true)
	e.recibir(id, "k-1", rs, false) // se perdió la respuesta: la misma clave no agrega otra
	v, err := e.svc.RecepcionDePedido(e.comoDueno(), id)
	if err != nil || v.Ultima == nil {
		t.Fatalf("recepción = %+v, %v", v, err)
	}
	x := v.Ultima.Renglones[0]
	if x.ProductoID != yerba || x.Esperada != 24_000 || x.Recibida != 12_000 || x.UnidadesPorPack != 12 {
		t.Errorf("yerba = %+v; quiero 12 de 24", x)
	}
	if n := v.Ultima.Faltaron(); n != 1 {
		t.Errorf("faltaron = %d productos; quiero 1", n)
	}
	if !v.SinCargar {
		t.Error("todavía no hay compra: tiene que decir que falta cargarla")
	}
	if n := e.contar("SELECT count(*) FROM pedido_recepcion"); n != 1 {
		t.Errorf("recepciones = %d; quiero 1", n)
	}
	if n := e.contar(quietoAlRecibir); n != antes {
		t.Errorf("cambió algo más: %d → %d", antes, n)
	}
	ps, err := e.svc.PedidosPorRecibir(e.comoDueno())
	if err != nil || len(ps) != 1 || ps[0].Recepcion == nil || ps[0].Recepcion.Faltaron != 1 {
		t.Errorf("por recibir = %+v, %v", ps, err)
	}

	rs[0].Recibida = 24_000
	if _, err := e.svc.RecibirPedido(e.comoDueno(), id, "k-1", rs); !errors.Is(err, dominio.ErrClaveRepetida) {
		t.Errorf("la clave con otros datos = %v", err)
	}
	// Corregir es otra recepción, y vale la última.
	e.recibir(id, "k-2", rs, true)
	if v, _ = e.svc.RecepcionDePedido(e.comoDueno(), id); v.Ultima.Faltaron() != 0 {
		t.Errorf("corregida = %+v", v.Ultima)
	}
}

// Con la compra cargada, la recepción ya se usó y se espera solo lo que falta; anulada, vuelve a valer.
func TestRecepcion_SegundaEntrega_RF98(t *testing.T) {
	e := nuevoEntorno(t, true)
	id, prov, yerba, aceite := e.enviado("r-2")
	viejos := e.llegaron(id, 12_000, 6_000)
	e.recibir(id, "k-1", viejos, true)
	p := pedido("c-1", prov, porPack(yerba, 1, 12, 3_600_000), porUnidad(aceite, 6_000, 200_000))
	p.PedidoID = &id
	c := e.comprar(p)
	e.paso()

	v, err := e.svc.RecepcionDePedido(e.comoDueno(), id)
	if err != nil || v.SinCargar || len(v.PorRecibir) != 1 || v.PorRecibir[0].ProductoID != yerba || v.PorRecibir[0].Esperada != 12_000 {
		t.Fatalf("después de la compra = %+v, %v; quiero 12 yerbas", v, err)
	}
	if ps, _ := e.svc.PedidosPorRecibir(e.comoDueno()); len(ps) != 1 || ps[0].Recepcion != nil {
		t.Errorf("la lista sigue diciendo que falta cargar: %+v", ps)
	}
	// Un celular con la lista vieja no pisa: tiene que mirarla de nuevo.
	if _, err := e.svc.RecibirPedido(e.comoDueno(), id, "k-2", viejos); !errors.Is(err, dominio.ErrRecepcionCambio) {
		t.Errorf("lista vieja = %v", err)
	}
	// Pero repetir la que ya había entrado contesta igual.
	e.recibir(id, "k-1", viejos, false)

	e.anular(c.ID)
	if v, _ = e.svc.RecepcionDePedido(e.comoDueno(), id); !v.SinCargar || len(v.PorRecibir) != 2 {
		t.Errorf("con la compra anulada = %+v", v)
	}
}

// Una compra cargada antes sin pedido, que se une después de recibir, también consume la recepción (T-NUE-138).
func TestRecepcion_CompraUnidaDespues_RF98(t *testing.T) {
	e := nuevoEntorno(t, true)
	id, prov, yerba, aceite := e.enviado("r-8")
	c := e.comprar(pedido("c-1", prov, porPack(yerba, 1, 12, 3_600_000), porUnidad(aceite, 6_000, 200_000)))
	e.paso()
	e.recibir(id, "k-1", e.llegaron(id, 12_000, 6_000), true)
	unir := func(a *int64) {
		t.Helper()
		if _, err := e.svc.CambiarPedidoCompra(e.comoDueno(), c.ID, a); err != nil {
			t.Fatal(err)
		}
		e.paso()
	}
	mirar := func(cuando string, sinCargar bool, porRecibir int) {
		t.Helper()
		v, err := e.svc.RecepcionDePedido(e.comoDueno(), id)
		if err != nil || v.SinCargar != sinCargar || len(v.PorRecibir) != porRecibir {
			t.Errorf("%s = %+v, %v; quiero sinCargar %v y %d renglones", cuando, v, err, sinCargar, porRecibir)
		}
		ps, err := e.svc.PedidosPorRecibir(e.comoDueno())
		if err != nil || len(ps) != 1 || (ps[0].Recepcion != nil) != sinCargar {
			t.Errorf("%s, en la lista = %+v, %v", cuando, ps, err)
		}
	}
	mirar("sin unir", true, 2)
	unir(&id)
	mirar("unida", false, 1)
	unir(nil)
	mirar("separada", true, 2)
	unir(&id)
	// La entrega que sigue es posterior a la unión: vale.
	e.recibir(id, "k-2", e.llegaron(id, 12_000), true)
	mirar("segunda entrega", true, 1)
}

func TestRecepcion_Clave_RF98(t *testing.T) {
	e := nuevoEntorno(t, true)
	id, _, yerba, _ := e.enviado("r-9")
	rs := e.llegaron(id, 12_000, 6_000)
	for _, clave := range []string{"", strings.Repeat("x", 101)} {
		_, err := e.svc.RecibirPedido(e.comoDueno(), id, clave, rs)
		if x, ok := errors.AsType[*dominio.Error](err); !ok || x.Codigo != dominio.CodigoDatosInvalidos {
			t.Errorf("clave de %d = %v", len(clave), err)
		}
	}
	e.recibir(id, "k-1", rs, true)
	otro, _ := e.borrador("r-10", unidades(yerba, 1))
	if _, err := e.svc.EnviarPedido(e.comoDueno(), otro, nil); err != nil {
		t.Fatal(err)
	}
	// Los mismos renglones, para otro pedido.
	if _, err := e.svc.RecibirPedido(e.comoDueno(), otro, "k-1", rs); !errors.Is(err, dominio.ErrClaveRepetida) {
		t.Errorf("la clave de otro pedido = %v", err)
	}
}

func TestRecepcion_Rechazos_RF98(t *testing.T) {
	e := nuevoEntorno(t, true)
	id, _, _, _ := e.enviado("r-3")
	bien := e.llegaron(id, 12_000, 6_000)
	con := func(i int, f func(*dominio.RenglonRecibido)) []dominio.RenglonRecibido {
		out := append([]dominio.RenglonRecibido{}, bien...)
		f(&out[i])
		return out
	}
	for nombre, c := range map[string]struct {
		rs     []dominio.RenglonRecibido
		codigo string
	}{
		"nada llegó":          {e.llegaron(id, 0, 0), dominio.CodigoDatosInvalidos},
		"negativo":            {con(0, func(r *dominio.RenglonRecibido) { r.Recibida = -1 }), dominio.CodigoDatosInvalidos},
		"demasiado":           {con(0, func(r *dominio.RenglonRecibido) { r.Recibida = dominio.MaxCantidadPedido + 1 }), dominio.CodigoDatosInvalidos},
		"media unidad":        {con(0, func(r *dominio.RenglonRecibido) { r.Recibida = 500 }), dominio.CodigoDatosInvalidos},
		"falta un renglón":    {bien[:1], dominio.ErrRecepcionCambio.Codigo},
		"renglón repetido":    {[]dominio.RenglonRecibido{bien[0], bien[0]}, dominio.ErrRecepcionCambio.Codigo},
		"renglón de otro":     {con(1, func(r *dominio.RenglonRecibido) { r.ItemID = 999 }), dominio.ErrRecepcionCambio.Codigo},
		"esperaba otra cosa":  {con(0, func(r *dominio.RenglonRecibido) { r.Esperada = 12_000 }), dominio.ErrRecepcionCambio.Codigo},
		"sin ningún producto": {nil, dominio.ErrRecepcionCambio.Codigo},
	} {
		_, err := e.svc.RecibirPedido(e.comoDueno(), id, "x-"+nombre, c.rs)
		if x, ok := errors.AsType[*dominio.Error](err); !ok || x.Codigo != c.codigo {
			t.Errorf("%s = %v; quiero %s", nombre, err, c.codigo)
		}
	}
	// Más de lo pedido y un pack abierto: se anota lo que llegó.
	e.recibir(id, "de-mas", con(0, func(r *dominio.RenglonRecibido) { r.Recibida = 31_000 }), true)

	yerba := e.contar("SELECT producto_id FROM pedido_proveedor_item WHERE pedido_id = ? ORDER BY id LIMIT 1", id)
	enBorrador, _ := e.borrador("r-4", unidades(int64(yerba), 1))
	enc := e.encargar("r-5", datosEncargo(e.dueno), int64(yerba))
	if _, err := e.svc.CerrarPedido(e.comoDueno(), id, dominio.PedidoRecibido); err != nil {
		t.Fatal(err)
	}
	for nombre, c := range map[string]struct {
		id    int64
		error *dominio.Error
	}{
		"borrador": {enBorrador, dominio.ErrPedidoNoEnviado}, "encargada": {enc.PedidoID, dominio.ErrRecepcionEncargada},
		"cerrado": {id, dominio.ErrPedidoCerrado}, "no existe": {9999, dominio.ErrPedidoNoExiste},
	} {
		if _, err := e.svc.RecibirPedido(e.comoDueno(), c.id, "y-"+nombre, bien); !errors.Is(err, c.error) {
			t.Errorf("%s = %v; quiero %v", nombre, err, c.error)
		}
	}
	if ps, err := e.svc.PedidosPorRecibir(e.comoDueno()); err != nil || len(ps) != 0 {
		t.Errorf("por recibir = %+v, %v; quiero ninguno", ps, err)
	}
	if n := e.contar("SELECT count(*) FROM pedido_recepcion"); n != 1 {
		t.Errorf("recepciones = %d; quiero solo la que entró", n)
	}
}

// Un producto por kilo se recibe con el peso que dio.
func TestRecepcion_PorKilo_RF98(t *testing.T) {
	e := nuevoEntorno(t, true)
	jamon := e.crear(e.jamon()).ID
	id, _ := e.borrador("r-6", dominio.DatosItemPedido{ProductoID: jamon, Cantidad: 8_000, UnidadesPorPack: 1})
	if _, err := e.svc.EnviarPedido(e.comoDueno(), id, nil); err != nil {
		t.Fatal(err)
	}
	e.recibir(id, "k-1", e.llegaron(id, 7_850), true)
	if v, _ := e.svc.RecepcionDePedido(e.comoDueno(), id); v.Ultima.Renglones[0].Recibida != 7_850 {
		t.Errorf("= %+v", v.Ultima)
	}
}

func TestRecepcion_FotoDelRemito_RF98(t *testing.T) {
	e := nuevoEntorno(t, true)
	disco := &discoMemoria{archivos: map[string][]byte{}}
	e.svc.FijarArchivosBoletas(disco)
	id, _, _, _ := e.enviado("r-7")
	for _, quiero := range []bool{true, false} {
		if nueva, err := e.svc.GuardarFotoRemito(e.comoDueno(), id, hoja(1)); err != nil || nueva != quiero {
			t.Fatalf("foto = %v, %v; quiero %v", nueva, err, quiero)
		}
	}
	if _, err := e.svc.GuardarFotoRemito(e.comoDueno(), id, []byte("%PDF")); !errors.Is(err, dominio.ErrFotoInvalida) {
		t.Errorf("algo que no es una foto = %v", err)
	}
	v, err := e.svc.RecepcionDePedido(e.comoDueno(), id)
	if err != nil || len(v.Fotos) != 1 {
		t.Fatalf("fotos = %+v, %v", v.Fotos, err)
	}
	if _, b, err := e.svc.FotoRemito(e.comoDueno(), id, v.Fotos[0].ID); err != nil || string(b) != string(hoja(1)) {
		t.Errorf("leída = %q, %v", b, err)
	}
	if _, _, err := e.svc.FotoRemito(e.comoDueno(), id+1, v.Fotos[0].ID); !errors.Is(err, dominio.ErrPedidoNoExiste) {
		t.Errorf("la de otro pedido = %v", err)
	}
	if _, err := e.svc.CerrarPedido(e.comoDueno(), id, dominio.PedidoAnulado); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.GuardarFotoRemito(e.comoDueno(), id, hoja(2)); !errors.Is(err, dominio.ErrPedidoCerrado) {
		t.Errorf("con el pedido cerrado = %v", err)
	}
	if len(disco.archivos) != 1 {
		t.Errorf("archivos = %d; quiero 1", len(disco.archivos))
	}
}
