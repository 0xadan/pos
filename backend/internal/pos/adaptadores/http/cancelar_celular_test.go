// RF-33, RN-03, RN-21, CP-36 (T-AND1-02, tanda 1; riesgo R2): el contrato HTTP de cancelar desde la PC la venta de un celular.
//
//	POST /api/caja/tickets-celular/{venta_id}/cancelar {"motivo","cancelar_cobro"?,"cancelar_igual"?}
//	  → 200 {"venta_id","numero_ticket","estado"}
//	  → 404 venta_no_encontrada · 409 cobro_en_curso (+ error.medio, error.monto_centavos) · 409 mp_no_contesta · 409 venta_ya_cobrada
package http_test

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	catsqlite "pos/backend/internal/catalogo/adaptadores/sqlite"
	catdominio "pos/backend/internal/catalogo/dominio"
	catservicio "pos/backend/internal/catalogo/servicio"
	contsqlite "pos/backend/internal/contabilidad/adaptadores/sqlite"
	contservicio "pos/backend/internal/contabilidad/servicio"
	pagosfalso "pos/backend/internal/pagos/adaptadores/falso"
	pagossqlite "pos/backend/internal/pagos/adaptadores/sqlite"
	pagosusuarios "pos/backend/internal/pagos/adaptadores/usuarios"
	pagosdominio "pos/backend/internal/pagos/dominio"
	pagosservicio "pos/backend/internal/pagos/servicio"
	poscat "pos/backend/internal/pos/adaptadores/catalogo"
	poscont "pos/backend/internal/pos/adaptadores/contabilidad"
	poshttp "pos/backend/internal/pos/adaptadores/http"
	pospagos "pos/backend/internal/pos/adaptadores/pagos"
	possqlite "pos/backend/internal/pos/adaptadores/sqlite"
	posusuarios "pos/backend/internal/pos/adaptadores/usuarios"
	"pos/backend/internal/pos/dominio"
	posservicio "pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/flags"
	"pos/backend/internal/shared/outbox"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/servidor"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/tiemporeal"
	"pos/backend/internal/shared/usuarios"
	"pos/backend/migrations"
)

// mpCaible es el Mercado Pago falso que se puede dejar sin responder.
type mpCaible struct {
	pagosdominio.OrdenesMP
	caido atomic.Bool
}

func (m *mpCaible) ConsultarOrden(ctx context.Context, token registro.Secreto, id string) (pagosdominio.OrdenMP, error) {
	if m.caido.Load() {
		return pagosdominio.OrdenMP{}, pagosdominio.ErrMPSinConexion
	}
	return m.OrdenesMP.ConsultarOrden(ctx, token, id)
}

func (m *mpCaible) CancelarOrden(ctx context.Context, token registro.Secreto, id, clave string) error {
	if m.caido.Load() {
		return pagosdominio.ErrMPSinConexion
	}
	return m.OrdenesMP.CancelarOrden(ctx, token, id, clave)
}

func TestAPICancelarTicketCelular(t *testing.T) {
	var mp *mpCaible
	b, err := db.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	ctx := sesion.ConDispositivo(t.Context(), cajaPC)
	r := reloj.NuevoFalso(fechaRef)
	mp = &mpCaible{OrdenesMP: pagosfalso.NuevasOrdenesMP(r)}
	acciones := append(append(append(append(catservicio.Acciones(), contservicio.Acciones()...), posservicio.Acciones()...),
		pagosservicio.Acciones()...), usuarios.Acciones()...)
	aud := auditoria.NuevoServicio(r, b, acciones...)
	usu := usuarios.NuevoServicio(b, r, usuarios.NuevoHasheador(cifrado.ClaveAleatoria(),
		cifrado.ParametrosArgon2{MemoriaKiB: 64, Pasadas: 1, Hilos: 1}), aud)
	if _, _, err := usu.AsegurarDueno(ctx); err != nil {
		t.Fatal(err)
	}
	pin := registro.Secreto(pinHTTPPrueba)
	if err := usu.FijarPINDueno(ctx, pin, cajaPC.ID); err != nil {
		t.Fatal(err)
	}
	cat := catservicio.Nuevo(b, catsqlite.NuevoRepositorio(b), r, aud)
	cont, err := contservicio.Nuevo(b, contsqlite.NuevoRepositorio(b), contsqlite.NuevoVentas(), r, aud, flags.MasUsados{Cantidad: 16, Dias: 7})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cont.AbrirTurno(ctx, 0); err != nil {
		t.Fatal(err)
	}

	cif, err := cifrado.NuevoCifrador(cifrado.ClaveAleatoria())
	if err != nil {
		t.Fatal(err)
	}
	pagos := pagosservicio.Nuevo(b, pagossqlite.NuevoRepositorio(b).ConCifrador(cif), pagosusuarios.Nuevo(usu), r, aud).
		ConMercadoPago(pagosfalso.NuevaCuentasMP()).ConOrdenesMP(mp)
	if _, err := pagos.CrearCuit(ctx, pagosdominio.DatosCuitMonotributo{CUIT: "20123456786", RazonSocial: "Almacén"}, pin); err != nil {
		t.Fatal(err)
	}
	alias := "almacen.mp"
	cuenta, err := pagos.CrearCuenta(ctx, pagosdominio.DatosCuentaCobro{CUIT: "20123456786", Tipo: pagosdominio.TipoCuentaManual,
		Nombre: "MP", Alias: &alias, AdmiteQR: true}, pin)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pagos.ConectarMP(ctx, cuenta.ID, "TEST-prueba", pin); err != nil {
		t.Fatal(err)
	}
	if _, err := pagos.ElegirCajaMP(ctx, cuenta.ID, "S1", "CAJA1", pin); err != nil {
		t.Fatal(err)
	}

	logger := slog.New(slog.DiscardHandler)
	adapt := poscont.Nuevo(cont)
	svc := posservicio.NuevoCompleto(b, possqlite.NuevoRepositorio(b), adapt, poscat.Nuevo(cat), adapt, adapt,
		posusuarios.Nuevo(usu), outbox.Nuevo(b, r, logger), r, aud, true, true, "preguntar", "no_imprimir").
		ConPagos(pospagos.Nuevo(pagos)).
		ConCobroQR(pospagos.Nuevo(pagos), func() posservicio.ConfigQR {
			return posservicio.ConfigQR{Integrado: true, Vencimiento: time.Minute}
		}, tiemporeal.NuevoDifusor())
	a := &cobroAPI{t: t, base: b, h: servidor.ProtegerOrigen(hostPropio,
		sesion.Exigir(verificador{}, servidor.NuevoMux("v", poshttp.Rutas(svc, logger)), logger), logger)}

	var categoria int64
	if err := b.Lector().QueryRowContext(ctx, "SELECT id FROM categoria WHERE nombre = 'General' LIMIT 1").Scan(&categoria); err != nil {
		t.Fatal(err)
	}
	precio := dinero.Centavos(495_000)
	p, err := cat.CrearProducto(ctx, catdominio.DatosProducto{Nombre: "Aceite", CategoriaID: categoria,
		Tipo: catdominio.TipoNormal, PrecioVentaCentavos: &precio})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cat.AgregarCodigo(ctx, p.ID, "7791111111111", catdominio.DatosCodigoBarra{UnidadesPorPack: 1}); err != nil {
		t.Fatal(err)
	}

	// Un celular deja un QR esperando.
	res, err := b.Escritor().ExecContext(ctx, `INSERT INTO dispositivo (nombre, tipo, created_at, updated_at)
		SELECT 'Celu', 'PWA', created_at, updated_at FROM dispositivo WHERE id = ?`, cajaPC.ID)
	if err != nil {
		t.Fatal(err)
	}
	celID, _ := res.LastInsertId()
	cel := sesion.ConDispositivo(t.Context(), sesion.Dispositivo{ID: celID, Nombre: "Celu", Tipo: sesion.TipoPWA})
	esperando := func() int64 {
		t.Helper()
		v, err := svc.EscanearCodigo(cel, posservicio.EscanearPedido{Codigo: "7791111111111", Origen: dominio.OrigenLector, Multiplicador: 1})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := svc.IniciarCobroQR(cel, posservicio.PedidoCobroQR{CuentaCobroID: cuenta.ID, MontoCentavos: precio}); err != nil {
			t.Fatal(err)
		}
		return v.ID
	}

	type errorJSON struct {
		Codigo  string `json:"codigo"`
		Mensaje string `json:"mensaje"`
		Medio   string `json:"medio"`
		Monto   int64  `json:"monto_centavos"`
	}
	cancelar := func(venta int64, cuerpo string, codigo int, quiero errorJSON) []byte {
		t.Helper()
		got, resp := a.post(fmt.Sprintf("/api/caja/tickets-celular/%d/cancelar", venta), cuerpo)
		var v struct {
			Error errorJSON `json:"error"`
		}
		_ = json.Unmarshal(resp, &v)
		if got != codigo || v.Error != quiero {
			t.Fatalf("cancelar %s = %d %s; quiero %d %+v", cuerpo, got, resp, codigo, quiero)
		}
		return resp
	}
	noAbierta := errorJSON{Codigo: "venta_no_encontrada", Mensaje: "Esa venta ya no está abierta en un celular."}
	enCurso := errorJSON{Codigo: "cobro_en_curso", Mensaje: "Ese celular está esperando un cobro. Hay que cancelarlo primero.",
		Medio: "QR", Monto: 495_000}

	venta := esperando()
	cancelar(999_999, `{"motivo":"x"}`, 404, noAbierta)
	if code, resp := a.post(fmt.Sprintf("/api/caja/tickets-celular/%d/cancelar", venta), `{"motivo":""}`); code != 400 && code != 409 {
		t.Errorf("sin motivo = %d %s", code, resp)
	}
	cancelar(venta, `{"motivo":"sin batería"}`, 409, enCurso)
	mp.caido.Store(true)
	cancelar(venta, `{"motivo":"sin batería","cancelar_cobro":true}`, 409,
		errorJSON{Codigo: "mp_no_contesta", Mensaje: "Mercado Pago no contesta. No sabemos si pagó."})
	resp := cancelar(venta, `{"motivo":"sin batería","cancelar_cobro":true,"cancelar_igual":true}`, 200, errorJSON{})
	var ok struct {
		VentaID      int64  `json:"venta_id"`
		NumeroTicket int64  `json:"numero_ticket"`
		Estado       string `json:"estado"`
	}
	if err := json.Unmarshal(resp, &ok); err != nil || ok.VentaID != venta || ok.NumeroTicket <= 0 || ok.Estado != "Cancelada" {
		t.Errorf("respuesta = %s (%v)", resp, err)
	}
	cancelar(venta, `{"motivo":"x"}`, 404, noAbierta)
	mp.caido.Store(false)
	// El cobro pasado a mano ocupa la cuenta hasta que Mercado Pago contesta (RF-77, RN-14).
	r.Avanzar(time.Hour)
	for range 3 {
		svc.SeguirCobrosQR(t.Context())
	}

	// El falso aprueba la orden pasado un rato: al cancelar, la venta queda cobrada.
	venta = esperando()
	r.Avanzar(10 * time.Second)
	cancelar(venta, `{"motivo":"x","cancelar_cobro":true}`, 409,
		errorJSON{Codigo: "venta_ya_cobrada", Mensaje: "El pago llegó: la venta quedó cobrada."})

	if code, _ := a.hacer("POST", fmt.Sprintf("/api/caja/tickets-celular/%d/cancelar", venta), nil, nil, false); code != 401 {
		t.Errorf("sin sesión = %d", code)
	}
}
