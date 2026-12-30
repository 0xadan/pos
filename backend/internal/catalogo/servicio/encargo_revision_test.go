// RF-18, RF-78, RF-94, RN-29 (T-AND2-03): la compra encargada en sus bordes.
package servicio_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"testing"
	"time"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/operador"
)

func datosEncargo(comprador int64) dominio.DatosEncargo {
	return dominio.DatosEncargo{CompradorID: comprador, Tope: 5_000_000, Efectivo: 3_000_000, ConsultarDesde: 1000}
}

func (e *entorno) borrador(clave string, items ...dominio.DatosItemPedido) (id, proveedor int64) {
	e.t.Helper()
	proveedor = e.proveedor("Makro " + clave)
	v, err := e.svc.CrearPedido(e.comoDueno(), dominio.DatosPedido{ProveedorID: proveedor, Items: items})
	if err != nil {
		e.t.Fatal(err)
	}
	return v.ID, proveedor
}

func unidades(producto int64, n int64) dominio.DatosItemPedido {
	return dominio.DatosItemPedido{ProductoID: producto, Cantidad: dinero.Milesimas(n * 1000), UnidadesPorPack: 1}
}

// encargar manda un borrador de 6 unidades de ese producto.
func (e *entorno) encargar(clave string, d dominio.DatosEncargo, producto int64) dominio.Encargo {
	e.t.Helper()
	id, _ := e.borrador(clave, unidades(producto, 6))
	enc, _, err := e.svc.EncargarPedido(e.comoDueno(), id, d, clave)
	if err != nil {
		e.t.Fatal(err)
	}
	return enc
}

func (e *entorno) respuesta(clave string, enc dominio.Encargo, precio int64) dominio.Anotacion {
	a := e.anotacion(clave, dominio.AnotacionRespuesta, 0)
	a.PedidoID, a.ItemID = enc.PedidoID, enc.Renglones[0].ID
	a.Compra = dominio.RespuestaCompra{Resultado: dominio.CompraLlevado, Cantidad: 6_000, UnidadesPorBulto: 1, PrecioBulto: dinero.Centavos(precio)}
	return a
}

func (e *entorno) terminada(clave string, enc dominio.Encargo, gastado int64) dominio.Anotacion {
	a := e.anotacion(clave, dominio.AnotacionTerminada, 0)
	a.PedidoID, a.Gastado = enc.PedidoID, dinero.Centavos(gastado)
	return a
}

// subirUna sube una anotación y exige su estado y su motivo.
func (e *entorno) subirUna(ctx context.Context, a dominio.Anotacion, estado dominio.EstadoAnotacion, motivo string) {
	e.t.Helper()
	if r := e.subir(ctx, a)[0]; r.Estado != estado || r.Motivo != motivo {
		e.t.Errorf("%s = %+v; quiero %s %q", a.Clave, r, estado, motivo)
	}
}

// CP-114: la clave cubre también la respuesta y el nivel.
func TestAnotaciones_LaHuellaCubreRespuestaYNivel_CP114(t *testing.T) {
	e := nuevoEntorno(t, true)
	yerba := e.yerbaConCosto().ID
	enc := e.encargar("h-1", datosEncargo(e.dueno), yerba)
	a := e.respuesta("h-r", enc, 100_000)
	e.subirUna(e.comoDueno(), a, dominio.AnotacionAplicada, "")
	a.Compra.PrecioBulto++
	e.subirUna(e.comoDueno(), a, dominio.AnotacionRechazada, dominio.ErrClaveRepetida.Mensaje)
	if n := e.contar("SELECT count(*) FROM pedido_encargo_respuesta"); n != 1 {
		t.Errorf("respuestas = %d; quiero 1", n)
	}
	f := e.anotacion("h-f", dominio.AnotacionFaltante, yerba)
	f.Nivel = dominio.NivelPoco
	e.subirUna(e.comoDueno(), f, dominio.AnotacionAplicada, "")
	f.Nivel = dominio.NivelAcabado
	e.subirUna(e.comoDueno(), f, dominio.AnotacionRechazada, dominio.ErrClaveRepetida.Mensaje)
	if n := e.contar("SELECT count(*) FROM faltante_anotado"); n != 1 {
		t.Errorf("faltantes = %d; quiero 1", n)
	}
}

// RN-29: varios cambios de nivel sin conexión subidos juntos: vale el último que se vio. Lo que alguien quitó de verdad
// sigue quitado.
func TestFaltante_CambiosDeNivelSubidosJuntos_RN29(t *testing.T) {
	for _, c := range []struct {
		nombre     string
		quitaEn    time.Duration // 0 = nadie quita; si no, anota en la PC y quita a esa hora
		quieroNive string
		quieroFila int
	}{
		{"sin quitar", 0, "ACABADO", 3},
		{"quitado en el medio", 5 * time.Minute, "ACABADO", 3},
		{"quitado después de todos", 30 * time.Minute, "", 1},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			e := nuevoEntorno(t, true)
			yerba := e.yerbaConCosto().ID
			e.reloj.Avanzar(time.Minute)
			base := e.reloj.Ahora()
			if c.quitaEn > 0 {
				if _, _, err := e.svc.AnotarFaltante(e.comoDueno(), yerba, dominio.NivelAcabado); err != nil {
					t.Fatal(err)
				}
				e.reloj.Avanzar(c.quitaEn)
				if err := e.svc.QuitarFaltante(e.comoDueno(), yerba); err != nil {
					t.Fatal(err)
				}
			}
			e.reloj.Avanzar(2 * time.Hour)
			vio := func(clave string, minutos int, nivel dominio.NivelFaltante) dominio.Anotacion {
				a := e.anotacion(clave, dominio.AnotacionFaltante, yerba)
				a.Hora, a.Nivel = base.Add(time.Duration(minutos)*time.Minute), nivel
				return a
			}
			for _, r := range e.subir(e.comoDueno(), vio("j-1", 2, dominio.NivelAcabado), vio("j-2", 10, dominio.NivelPoco),
				vio("j-3", 20, dominio.NivelAcabado)) {
				if r.Estado != dominio.AnotacionAplicada {
					t.Errorf("= %+v", r)
				}
			}
			if n := e.nivelAnotado(yerba); n != c.quieroNive {
				t.Errorf("nivel = %q; quiero %q", n, c.quieroNive)
			}
			if n := e.contar("SELECT count(*) FROM faltante_anotado"); n != c.quieroFila {
				t.Errorf("filas = %d; quiero %d", n, c.quieroFila)
			}
		})
	}
}

// RN-29: sin marca previa, una observación más vieja que llega después no pisa a la nueva.
func TestFaltante_UnaViejaNoPisaALaPrimera_RN29(t *testing.T) {
	e := nuevoEntorno(t, true)
	yerba := e.yerbaConCosto().ID
	e.reloj.Avanzar(2 * time.Hour)
	poco := e.anotacion("k-1", dominio.AnotacionFaltante, yerba)
	poco.Nivel = dominio.NivelPoco
	acabado := e.anotacion("k-2", dominio.AnotacionFaltante, yerba)
	acabado.Hora, acabado.Nivel = poco.Hora.Add(-5*time.Minute), dominio.NivelAcabado
	e.subir(e.comoDueno(), poco)
	e.subir(e.comoDueno(), acabado)
	if n := e.nivelAnotado(yerba); n != "POCO" {
		t.Errorf("nivel = %q; quiero POCO", n)
	}
}

// RF-18: guardar el borrador sin mandar el motivo no lo pierde.
func TestPedido_ModificarConservaElMotivo_RF18(t *testing.T) {
	e := nuevoEntorno(t, true)
	yerba := e.yerbaConCosto().ID
	con := unidades(yerba, 6)
	con.Motivo = dominio.MotivoSeAcabo
	id, prov := e.borrador("m-1", con)
	v, err := e.svc.ModificarPedido(e.comoDueno(), id, dominio.DatosPedido{ProveedorID: prov, Items: []dominio.DatosItemPedido{unidades(yerba, 8)}})
	if err != nil || len(v.Items) != 1 || v.Items[0].Motivo != dominio.MotivoSeAcabo {
		t.Errorf("renglones = %+v, %v; quiero SE_ACABO", v.Items, err)
	}
}

// RF-94: un Cajero dado de baja no figura ni se le puede mandar una compra.
func TestEncargo_CajeroDesactivado_RF94(t *testing.T) {
	e := nuevoEntorno(t, true)
	yerba := e.yerbaConCosto().ID
	ana := e.usuario("Ana", "CAJERO")
	if _, err := e.base.Escritor().Exec("UPDATE usuario SET puede_comprar = 1, activo = 0 WHERE id = ?", ana); err != nil {
		t.Fatal(err)
	}
	cs, _, err := e.svc.OpcionesEncargo(e.comoDueno())
	if err != nil || len(cs) != 1 || cs[0].ID != e.dueno {
		t.Errorf("compradores = %+v, %v; quiero solo el Dueño", cs, err)
	}
	id, _ := e.borrador("d-1", unidades(yerba, 1))
	_, _, err = e.svc.EncargarPedido(e.comoDueno(), id, datosEncargo(ana), "d-1")
	quiereCodigo(t, err, "no_puede_comprar")
}

// La compra la firma quien la sube, aunque el celular diga otra cosa.
func TestEncargo_LaRespuestaNoLaFirmaOtro(t *testing.T) {
	e := nuevoEntorno(t, true)
	ana := e.usuario("Ana", "CAJERO")
	if _, err := e.base.Escritor().Exec("UPDATE usuario SET puede_comprar = 1 WHERE id = ?", ana); err != nil {
		t.Fatal(err)
	}
	enc := e.encargar("p-1", datosEncargo(ana), e.yerbaConCosto().ID)
	a := e.respuesta("p-r", enc, 100_000) // dice que es del Dueño
	e.subirUna(operador.Con(conCaja(t), operador.Operador{UsuarioID: ana, Rol: operador.RolCajero, DispositivoID: 1}), a, dominio.AnotacionAplicada, "")
	if n := e.contar("SELECT count(*) FROM anotacion_celular WHERE clave = 'p-r' AND usuario_id = ?", ana); n != 1 {
		t.Error("no quedó a nombre de quien la subió")
	}
}

// RF-78: la lista de pedidos deja de decir que hay compra si se anuló.
func TestEncargo_ConCompraSoloSiNoSeAnulo_RF78(t *testing.T) {
	e := nuevoEntorno(t, true)
	yerba := e.yerbaConCosto().ID
	enc := e.encargar("v-1", datosEncargo(e.dueno), yerba)
	conCompra := func() bool {
		t.Helper()
		ps, err := e.svc.Pedidos(e.comoDueno(), servicio.FiltroPedidos{})
		if err != nil || len(ps) != 1 || ps[0].Encargo == nil {
			t.Fatalf("pedidos = %+v, %v", ps, err)
		}
		return ps[0].Encargo.ConCompra
	}
	p := pedido("v-c", int64(e.contar("SELECT proveedor_id FROM pedido_proveedor WHERE id = ?", enc.PedidoID)), porUnidad(yerba, 6000, 300000))
	p.PedidoID = &enc.PedidoID
	p.Fecha = e.reloj.Ahora().Format(time.DateOnly)
	id := e.comprar(p).ID
	if !conCompra() {
		t.Fatal("con la compra cargada no dice que hay compra")
	}
	e.anular(id)
	if conCompra() {
		t.Error("la compra anulada sigue contando")
	}
}

// discoMemoria es un ArchivosFoto en memoria. Con entro y seguir, cada escritura avisa y espera.
type discoMemoria struct {
	archivos      map[string][]byte
	escrituras    int
	entro, seguir chan struct{}
}

func (d *discoMemoria) Escribir(_ context.Context, nombre string, datos []byte) error {
	if d.entro != nil {
		d.entro <- struct{}{}
		<-d.seguir
	}
	d.archivos[nombre] = datos
	d.escrituras++
	return nil
}

func (d *discoMemoria) Leer(_ context.Context, nombre string) ([]byte, error) {
	if b, hay := d.archivos[nombre]; hay {
		return b, nil
	}
	return nil, fs.ErrNotExist
}

func hoja(n int) []byte { return fmt.Appendf([]byte{0xFF, 0xD8, 0xFF}, "hoja %d", n) }

func TestEncargo_FotosDeLaBoleta(t *testing.T) {
	e := nuevoEntorno(t, true)
	disco := &discoMemoria{archivos: map[string][]byte{}}
	e.svc.FijarArchivosBoletas(disco)
	enc := e.encargar("f-1", datosEncargo(e.dueno), e.yerbaConCosto().ID)
	sube := func(n int) (bool, error) { return e.svc.GuardarFotoCompra(e.comoDueno(), enc.PedidoID, hoja(n)) }
	for n := range dominio.MaxFotosEncargo - 1 {
		if nueva, err := sube(n); !nueva || err != nil {
			t.Fatalf("foto %d = %v, %v", n+1, nueva, err)
		}
	}

	// Un archivo perdido se recupera al subirlo de nuevo, sin otra fila.
	clear(disco.archivos)
	if nueva, err := sube(0); nueva || err != nil {
		t.Fatalf("repetida = %v, %v", nueva, err)
	}
	if len(disco.archivos) != 1 {
		t.Errorf("archivos = %d; quiero el recuperado", len(disco.archivos))
	}

	// Dos a la vez con un solo lugar: la segunda espera y no llega a escribir.
	disco.entro, disco.seguir = make(chan struct{}), make(chan struct{})
	errores := make(chan error, 2)
	ctx := e.comoDueno()
	subeAparte := func(n int) {
		_, err := e.svc.GuardarFotoCompra(ctx, enc.PedidoID, hoja(n))
		errores <- err
	}
	go subeAparte(100)
	<-disco.entro
	go subeAparte(101)
	select {
	case <-disco.entro:
		t.Error("escribieron dos a la vez")
		disco.seguir <- struct{}{}
	case <-time.After(200 * time.Millisecond):
	}
	antes := disco.escrituras
	disco.seguir <- struct{}{}
	a, b := <-errores, <-errores
	if a != nil {
		a, b = b, a
	}
	if a != nil || !errors.Is(b, dominio.ErrMuchasFotos) {
		t.Errorf("errores = %v, %v; quiero una bien y una muchas_fotos", a, b)
	}
	if disco.escrituras != antes+1 {
		t.Errorf("escrituras = %d; quiero %d", disco.escrituras, antes+1)
	}
	if n := e.contar("SELECT count(*) FROM pedido_encargo_foto"); n != dominio.MaxFotosEncargo {
		t.Errorf("fotos = %d", n)
	}
}

// RF-78: un reemplazo de precio libre no se carga, y el bulto sigue al tipo del reemplazo.
func TestEncargo_ReemplazoSegunSuTipo_RF78(t *testing.T) {
	e := nuevoEntorno(t, true)
	enc := e.encargar("r-1", datosEncargo(e.dueno), e.yerbaConCosto().ID)
	arroz, jamon := e.normal("Arroz", nil, nil, 100_000).ID, e.crear(e.jamon()).ID
	for i, c := range []struct {
		producto, cantidad, bulto int64
		motivo                    string
	}{
		{e.generico("04"), 1_000, 1, "El producto que llevaste en su lugar no se puede cargar."},
		{arroz, 18_000, 12, "La respuesta de ese producto no es válida."},
		{jamon, 4_000, 2, "La respuesta de ese producto no es válida."},
		{jamon, 4_235, 1, ""},
		{arroz, 24_000, 12, ""},
	} {
		a := e.respuesta(fmt.Sprintf("r-%d", i), enc, 100_000)
		a.Compra = dominio.RespuestaCompra{Resultado: dominio.CompraReemplazo, ReemplazoID: c.producto, Cantidad: dinero.Milesimas(c.cantidad),
			UnidadesPorBulto: c.bulto, PrecioBulto: 100_000}
		estado := dominio.AnotacionAplicada
		if c.motivo != "" {
			estado = dominio.AnotacionRechazada
		}
		e.subirUna(e.comoDueno(), a, estado, c.motivo)
	}
}

// Terminar: lo gastado no puede ser negativo, y una respuesta de la misma hora del cierre todavía entra.
func TestEncargo_Cierre_RN29(t *testing.T) {
	e := nuevoEntorno(t, true)
	enc := e.encargar("t-1", datosEncargo(e.dueno), e.yerbaConCosto().ID)
	e.subirUna(e.comoDueno(), e.terminada("t-mal", enc, -1), dominio.AnotacionRechazada, "Lo gastado no es válido.")
	e.subirUna(e.comoDueno(), e.terminada("t-fin", enc, 0), dominio.AnotacionAplicada, "")
	e.subirUna(e.comoDueno(), e.respuesta("t-igual", enc, 100_000), dominio.AnotacionAplicada, "")
}

// Con la misma hora, vale la respuesta que entró última.
func TestEncargo_DosRespuestasDeLaMismaHora(t *testing.T) {
	e := nuevoEntorno(t, true)
	enc := e.encargar("e-1", datosEncargo(e.dueno), e.yerbaConCosto().ID)
	e.subirUna(e.comoDueno(), e.respuesta("e-a", enc, 100_000), dominio.AnotacionAplicada, "")
	e.subirUna(e.comoDueno(), e.respuesta("e-b", enc, 200_000), dominio.AnotacionAplicada, "")
	got, err := e.svc.Encargo(e.comoDueno(), enc.PedidoID)
	if err != nil || got.Renglones[0].Respuesta == nil || got.Renglones[0].Respuesta.PrecioBulto != 200_000 {
		t.Errorf("respuesta = %+v, %v; quiero la de $2.000,00", got.Renglones[0].Respuesta, err)
	}
}

// RN-21: queda auditado con lo que se eligió, y la próxima compra propone lo último.
func TestEncargo_AuditoriaYUltimo_RN21(t *testing.T) {
	e := nuevoEntorno(t, true)
	yerba := e.yerbaConCosto().ID
	primero := datosEncargo(e.dueno)
	enc := e.encargar("u-1", primero, yerba)
	var crudo string
	if err := e.base.Lector().QueryRowContext(t.Context(),
		"SELECT detalle_json FROM log_auditoria WHERE accion = 'PEDIDO_ENCARGADO' AND entidad_id = ?", enc.PedidoID).Scan(&crudo); err != nil {
		t.Fatal(err)
	}
	var detalle map[string]any
	if err := json.Unmarshal([]byte(crudo), &detalle); err != nil {
		t.Fatal(err)
	}
	quiero := map[string]any{"comprador_id": float64(e.dueno), "tope_centavos": 5_000_000.0, "efectivo_centavos": 3_000_000.0,
		"consultar_desde_pb": 1000.0, "incluye_costos": false, "renglones": 1.0}
	if !maps.Equal(detalle, quiero) {
		t.Errorf("detalle = %v; quiero %v", detalle, quiero)
	}

	e.reloj.Avanzar(time.Hour)
	segundo := dominio.DatosEncargo{CompradorID: e.dueno, Tope: 7_000_000, Efectivo: 0, ConsultarDesde: 2500, ConCostos: true}
	e.encargar("u-2", segundo, yerba)
	if _, ultimo, err := e.svc.OpcionesEncargo(e.comoDueno()); err != nil || ultimo == nil || *ultimo != segundo {
		t.Errorf("último = %+v, %v; quiero %+v", ultimo, err, segundo)
	}
}
