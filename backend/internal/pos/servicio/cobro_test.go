// RF-06, RF-20, RF-26, RF-32, RF-40, RF-47, RF-67, RF-71, RN-08, RN-14, RN-17,
// RN-18, RN-21, RN-22, CP-04, CP-29, CP-31, CP-34, CP-43, HU-04, HU-07, HU-17,
// HU-18 @PC-1, Sección 5, 7.2, 7.4, 10.5, RNF-03, RNF-04, RNF-12, RNF-15:
// pruebas de integración de cobro en efectivo/fiado y cancelación F11 en pos.
// Plan T-PC1-16.
//
// Contrato que asumen estas pruebas (backend/internal/pos/servicio + adaptadores):
//
//	backend/internal/pos/servicio:
//		const ( AccionTicketCancelado = "TICKET_CANCELADO"; AccionFiadoSobreLimite = "FIADO_SOBRE_LIMITE" )
//		func Acciones() []string // incluye ITEM_BORRADO, TICKET_CANCELADO, FIADO_SOBRE_LIMITE
//		type RegistroCobroVenta struct {
//			VentaID            int64
//			TurnoID            int64
//			UsuarioID          int64
//			ClienteID          *int64
//			TotalFinalCentavos dinero.Centavos
//			Tramos             []dominio.TramoCobro
//			AutorizadoPor      *int64
//		}
//		type PagoRegistrado struct {
//			ID             int64
//			VentaID        int64
//			TurnoID        int64
//			Medio          dominio.MedioPago
//			MontoCentavos  dinero.Centavos
//			VueltoCentavos dinero.Centavos
//			Estado         string
//			AutorizadoPor  *int64
//			CreatedAt      time.Time
//		}
//		type RegistradorCobros interface {
//			RegistrarCobroVenta(ctx context.Context, tx db.Ejecutor, pedido RegistroCobroVenta) ([]PagoRegistrado, error)
//		}
//		type VerificadorPIN interface {
//			VerificarDueno(ctx context.Context, accion string, operadorID, dispositivoID int64, pin registro.Secreto) (int64, error)
//		}
//		type PublicadorOutbox interface {
//			Publicar(ctx context.Context, tx db.Ejecutor, tipo string, payload any) (int64, error)
//			Despertar()
//		}
//		func NuevoCompleto(b *db.Base, repo Repositorio, turno VerificadorTurno, cat Catalogo,
//			clientes Clientes, cobros RegistradorCobros, pin VerificadorPIN, outbox PublicadorOutbox,
//			r reloj.Reloj, aud *auditoria.Servicio, agruparEscaneos, fiadoEnabled bool,
//			impresionModo, impresionDefault string) *Servicio
//		type CobrarPedido struct {
//			Tramos   []dominio.TramoCobro
//			Imprimir *bool
//			PIN      registro.Secreto
//		}
//		type ResultadoCobro struct {
//			Venta                    dominio.Venta
//			Pagos                    []PagoRegistrado
//			EfectivoRecibidoCentavos dinero.Centavos
//			VueltoCentavos           dinero.Centavos
//			Imprimir                 bool
//		}
//		func (s *Servicio) CobrarTicket(ctx context.Context, p CobrarPedido) (ResultadoCobro, error)
//		func (s *Servicio) CancelarTicket(ctx context.Context, motivo string) (dominio.Venta, error)
//
//	backend/internal/pos/adaptadores/contabilidad:
//		*Adaptador implementa servicio.RegistradorCobros (RegistrarCobroVenta)
//	backend/internal/pos/adaptadores/usuarios:
//		func Nuevo(svc *sharedusuarios.Servicio) *Adaptador // implementa servicio.VerificadorPIN
//	backend/internal/pos/adaptadores/falso:
//		func NuevoRegistradorCobros() *RegistradorCobros
//		func NuevoVerificadorPIN(duenoID int64, pinValido string) *VerificadorPIN
//		func NuevoPublicadorOutbox() *PublicadorOutbox
package servicio_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	catsqlite "pos/backend/internal/catalogo/adaptadores/sqlite"
	catdominio "pos/backend/internal/catalogo/dominio"
	catservicio "pos/backend/internal/catalogo/servicio"
	contsqlite "pos/backend/internal/contabilidad/adaptadores/sqlite"
	contdominio "pos/backend/internal/contabilidad/dominio"
	contservicio "pos/backend/internal/contabilidad/servicio"
	fiscalservicio "pos/backend/internal/fiscal/servicio"
	pagosfalso "pos/backend/internal/pagos/adaptadores/falso"
	pagosmanual "pos/backend/internal/pagos/adaptadores/manual"
	pagossqlite "pos/backend/internal/pagos/adaptadores/sqlite"
	pagosusuarios "pos/backend/internal/pagos/adaptadores/usuarios"
	pagosdominio "pos/backend/internal/pagos/dominio"
	pagosservicio "pos/backend/internal/pagos/servicio"
	poscat "pos/backend/internal/pos/adaptadores/catalogo"
	poscont "pos/backend/internal/pos/adaptadores/contabilidad"
	posfalso "pos/backend/internal/pos/adaptadores/falso"
	pospagos "pos/backend/internal/pos/adaptadores/pagos"
	possqlite "pos/backend/internal/pos/adaptadores/sqlite"
	posusuarios "pos/backend/internal/pos/adaptadores/usuarios"
	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/flags"
	"pos/backend/internal/shared/outbox"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/usuarios"
	"pos/backend/migrations"
)

const pinDuenoPrueba = "7391"

type entornoCobro struct {
	t      *testing.T
	base   *db.Base
	reloj  *reloj.Falso
	aud    *auditoria.Servicio
	usu    *usuarios.Servicio
	cat    *catservicio.Servicio
	cont   *contservicio.Servicio
	outbox *outbox.Outbox
	pos    *servicio.Servicio
	dueno  int64
	logBuf bytes.Buffer
}

type cfgEntornoCobro struct {
	fiadoEnabled     bool
	impresionModo    string
	impresionDefault string
	abrirTurno       bool
	turno            servicio.VerificadorTurno
	cobros           servicio.RegistradorCobros
	pin              servicio.VerificadorPIN
	outbox           servicio.PublicadorOutbox
}

type opcionCobro func(*cfgEntornoCobro)

func conFiado(v bool) opcionCobro {
	return func(c *cfgEntornoCobro) { c.fiadoEnabled = v }
}

func conModoImpresion(modo, porDefecto string) opcionCobro {
	return func(c *cfgEntornoCobro) {
		c.impresionModo = modo
		c.impresionDefault = porDefecto
	}
}

func sinTurnoAbierto() opcionCobro {
	return func(c *cfgEntornoCobro) { c.abrirTurno = false }
}

func conTurnoFalso(t *posfalso.Turno) opcionCobro {
	return func(c *cfgEntornoCobro) { c.turno = t }
}

func conCobrosFalso(cb servicio.RegistradorCobros) opcionCobro {
	return func(c *cfgEntornoCobro) { c.cobros = cb }
}

func conPINFalso(vp servicio.VerificadorPIN) opcionCobro {
	return func(c *cfgEntornoCobro) { c.pin = vp }
}

func conOutboxFalso(ob servicio.PublicadorOutbox) opcionCobro {
	return func(c *cfgEntornoCobro) { c.outbox = ob }
}

func nuevoEntornoCobro(t *testing.T, opts ...opcionCobro) *entornoCobro {
	t.Helper()
	cfg := cfgEntornoCobro{
		fiadoEnabled:     true,
		impresionModo:    "preguntar",
		impresionDefault: "no_imprimir",
		abrirTurno:       true,
	}
	for _, o := range opts {
		o(&cfg)
	}

	ruta := filepath.Join(t.TempDir(), "pos.db")
	b, err := db.Abrir(t.Context(), ruta, migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })

	e := &entornoCobro{
		t:     t,
		base:  b,
		reloj: reloj.NuevoFalso(fechaRef),
	}
	logger, err := registro.Nuevo(&e.logBuf, "json", slog.LevelDebug)
	if err != nil {
		t.Fatal(err)
	}

	acciones := append(append(append(append(catservicio.Acciones(), contservicio.Acciones()...), servicio.Acciones()...), usuarios.Acciones()...), fiscalservicio.Acciones()...)
	e.aud = auditoria.NuevoServicio(e.reloj, b, acciones...)
	hash := usuarios.NuevoHasheador(cifrado.ClaveAleatoria(), cifrado.ParametrosArgon2{MemoriaKiB: 64, Pasadas: 1, Hilos: 1})
	e.usu = usuarios.NuevoServicio(b, e.reloj, hash, e.aud)
	dueno, _, err := e.usu.AsegurarDueno(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	e.dueno = dueno.ID
	if err := e.usu.FijarPINDueno(t.Context(), registro.Secreto(pinDuenoPrueba), cajaPC.ID); err != nil {
		t.Fatal(err)
	}

	e.cat = catservicio.Nuevo(b, catsqlite.NuevoRepositorio(b), e.reloj, e.aud)
	e.cont, err = contservicio.Nuevo(b, contsqlite.NuevoRepositorio(b), contsqlite.NuevoVentas(), e.reloj, e.aud, flags.MasUsados{Cantidad: 16, Dias: 7})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.abrirTurno {
		if _, err := e.cont.AbrirTurno(conCaja(t), 2_000_000); err != nil {
			t.Fatal(err)
		}
	}
	e.outbox = outbox.Nuevo(b, e.reloj, logger)

	contAdapt := poscont.Nuevo(e.cont)
	turnoPort := cfg.turno
	if turnoPort == nil {
		turnoPort = contAdapt
	}
	cobrosPort := cfg.cobros
	if cobrosPort == nil {
		cobrosPort = contAdapt
	}
	pinPort := cfg.pin
	if pinPort == nil {
		pinPort = posusuarios.Nuevo(e.usu)
	}
	outPort := cfg.outbox
	if outPort == nil {
		outPort = e.outbox
	}

	e.pos = servicio.NuevoCompleto(
		b,
		possqlite.NuevoRepositorio(b),
		turnoPort,
		poscat.Nuevo(e.cat),
		contAdapt,
		cobrosPort,
		pinPort,
		outPort,
		e.reloj,
		e.aud,
		true,
		cfg.fiadoEnabled,
		cfg.impresionModo,
		cfg.impresionDefault,
	)
	return e
}

func (e *entornoCobro) categoriaGeneral() int64 {
	e.t.Helper()
	var id int64
	if err := e.base.Lector().QueryRowContext(e.t.Context(), `SELECT c.id FROM categoria c
		JOIN rubro r ON r.id = c.rubro_id
		WHERE r.nombre = 'Almacén' AND c.nombre = 'General' AND c.deleted_at IS NULL`).Scan(&id); err != nil {
		e.t.Fatalf("categoría Almacén/General: %v", err)
	}
	return id
}

func (e *entornoCobro) prepararProducto(nombre string, precio int64, cod string) catdominio.Producto {
	e.t.Helper()
	ctx := conCaja(e.t)
	pv := dinero.Centavos(precio)
	p, err := e.cat.CrearProducto(ctx, catdominio.DatosProducto{
		Nombre:              nombre,
		CategoriaID:         e.categoriaGeneral(),
		Tipo:                catdominio.TipoNormal,
		CostoCentavos:       dinero.Centavos(precio / 2),
		PrecioVentaCentavos: &pv,
	})
	if err != nil {
		e.t.Fatal(err)
	}
	if _, err := e.cat.AgregarCodigo(ctx, p.ID, cod, catdominio.DatosCodigoBarra{UnidadesPorPack: 1}); err != nil {
		e.t.Fatal(err)
	}
	return p
}

func (e *entornoCobro) crearCliente(nombre string, limite, saldoInicial int64) int64 {
	e.t.Helper()
	cli, err := e.cont.CrearCliente(conCaja(e.t), contdominio.DatosCliente{
		Nombre:               nombre,
		LimiteCentavos:       dinero.Centavos(limite),
		SaldoInicialCentavos: dinero.Centavos(saldoInicial),
	})
	if err != nil {
		e.t.Fatal(err)
	}
	return cli.ID
}

func (e *entornoCobro) escanear(cod string, mult int64) dominio.Venta {
	e.t.Helper()
	v, err := e.pos.EscanearCodigo(conCaja(e.t), servicio.EscanearPedido{
		Codigo:        cod,
		Origen:        dominio.OrigenLector,
		Multiplicador: mult,
	})
	if err != nil {
		e.t.Fatalf("escanear %q: %v", cod, err)
	}
	return v
}

func (e *entornoCobro) contar(q string, args ...any) int {
	e.t.Helper()
	var n int
	if err := e.base.Lector().QueryRowContext(e.t.Context(), q, args...).Scan(&n); err != nil {
		e.t.Fatalf("contar %q: %v", q, err)
	}
	return n
}

func TestServicioAcciones_IncluyeCanceladoYFiadoSobreLimite(t *testing.T) {
	acciones := servicio.Acciones()
	for _, quiere := range []string{servicio.AccionItemBorrado, servicio.AccionTicketCancelado, servicio.AccionFiadoSobreLimite} {
		if !slices.Contains(acciones, quiere) {
			t.Fatalf("servicio.Acciones() = %v; falta %q", acciones, quiere)
		}
	}
}

// RF-20, RF-06, HU-17 @PC-1: exige dispositivo, turno abierto y ticket con ítems activos.
func TestCobrarTicket_ExigeDispositivoTurnoYTicketNoVacio(t *testing.T) {
	t.Run("sin dispositivo rechaza con ErrSinDispositivo", func(t *testing.T) {
		e := nuevoEntornoCobro(t)
		_, err := e.pos.CobrarTicket(t.Context(), servicio.CobrarPedido{
			Tramos: []dominio.TramoCobro{{Medio: dominio.MedioEfectivo, MontoCentavos: 100_000, EfectivoRecibidoCentavos: cent(100_000)}},
		})
		if !errors.Is(err, servicio.ErrSinDispositivo) {
			t.Fatalf("err = %v; quiero ErrSinDispositivo", err)
		}
	})

	t.Run("sin turno abierto rechaza con ErrSinTurno (turno falso y base real)", func(t *testing.T) {
		tf := posfalso.NuevoTurno(0)
		tf.FallarCon(dominio.ErrSinTurno)
		eFalso := nuevoEntornoCobro(t, conTurnoFalso(tf))
		_, err := eFalso.pos.CobrarTicket(conCaja(t), servicio.CobrarPedido{
			Tramos: []dominio.TramoCobro{{Medio: dominio.MedioEfectivo, MontoCentavos: 100_000, EfectivoRecibidoCentavos: cent(100_000)}},
		})
		if !errors.Is(err, dominio.ErrSinTurno) {
			t.Fatalf("turno falso err = %v; quiero ErrSinTurno", err)
		}

		eReal := nuevoEntornoCobro(t, sinTurnoAbierto())
		_, err = eReal.pos.CobrarTicket(conCaja(t), servicio.CobrarPedido{
			Tramos: []dominio.TramoCobro{{Medio: dominio.MedioEfectivo, MontoCentavos: 100_000, EfectivoRecibidoCentavos: cent(100_000)}},
		})
		if !errors.Is(err, dominio.ErrSinTurno) {
			t.Fatalf("sin turno real err = %v; quiero ErrSinTurno", err)
		}
	})

	t.Run("sin ticket en curso o vaciado tras Supr rechaza con ticket_vacio", func(t *testing.T) {
		e := nuevoEntornoCobro(t)
		_, err := e.pos.CobrarTicket(conCaja(t), servicio.CobrarPedido{
			Tramos: []dominio.TramoCobro{{Medio: dominio.MedioEfectivo, MontoCentavos: 100_000, EfectivoRecibidoCentavos: cent(100_000)}},
		})
		if !errors.Is(err, dominio.ErrTicketVacioCobro) {
			t.Fatalf("sin ticket err = %v; quiero ErrTicketVacioCobro", err)
		}

		e.prepararProducto("Yerba", 250_000, "7790001000011")
		v := e.escanear("7790001000011", 1)
		if _, err := e.pos.SuprimirItem(conCaja(t), v.Items[0].ID); err != nil {
			t.Fatal(err)
		}
		_, err = e.pos.CobrarTicket(conCaja(t), servicio.CobrarPedido{
			Tramos: []dominio.TramoCobro{{Medio: dominio.MedioEfectivo, MontoCentavos: 250_000, EfectivoRecibidoCentavos: cent(250_000)}},
		})
		if !errors.Is(err, dominio.ErrTicketVacioCobro) {
			t.Fatalf("vaciado con Supr err = %v; quiero ErrTicketVacioCobro", err)
		}
	})
}

// RF-06, RF-40, RF-47, RF-67, RN-14, RN-22, CP-04, CP-31, CP-43, HU-04, HU-18 @PC-1:
// cobro en efectivo con vuelto exacto, persistencia de venta/pago/outbox, Despertar,
// efectivo esperado RN-22 y resolución de impresión RF-47.
func TestCobrarTicket_Efectivo_CP04_CP31_CP43_OutboxYModoImpresion(t *testing.T) {
	t.Run("CP-04 efectivo $4.950 con $5.000 -> Confirmada, pago, outbox VentaConfirmada y RN-22", func(t *testing.T) {
		e := nuevoEntornoCobro(t, conModoImpresion("preguntar", "no_imprimir"))
		e.prepararProducto("Aceite", 495_000, "7791111111111")
		v := e.escanear("7791111111111", 1)

		e.reloj.Avanzar(2 * time.Minute)
		res, err := e.pos.CobrarTicket(conCaja(t), servicio.CobrarPedido{
			Tramos: []dominio.TramoCobro{
				{Medio: dominio.MedioEfectivo, MontoCentavos: 495_000, EfectivoRecibidoCentavos: cent(500_000)},
			},
		})
		if err != nil {
			t.Fatalf("CobrarTicket: %v", err)
		}
		if res.Venta.ID != v.ID || res.Venta.Estado != dominio.VentaConfirmada {
			t.Fatalf("Venta = %+v; quiero ID=%d CONFIRMADA", res.Venta, v.ID)
		}
		if res.EfectivoRecibidoCentavos != 500_000 || res.VueltoCentavos != 5_000 || res.Imprimir {
			t.Fatalf("Resultado = %+v; quiero recibido=500000 vuelto=5000 imprimir=false", res)
		}
		if len(res.Pagos) != 1 || res.Pagos[0].Medio != dominio.MedioEfectivo ||
			res.Pagos[0].MontoCentavos != 495_000 || res.Pagos[0].VueltoCentavos != 5_000 ||
			res.Pagos[0].Estado != "APROBADO" || res.Pagos[0].AutorizadoPor != nil {
			t.Fatalf("Pagos = %+v", res.Pagos)
		}

		// No queda ticket en curso en la caja.
		enCurso, err := e.pos.TicketEnCurso(conCaja(t))
		if err != nil || enCurso != nil {
			t.Fatalf("TicketEnCurso tras cobrar = %+v, %v; quiero nil", enCurso, err)
		}

		// Sin movimiento_cc para efectivo puro.
		if n := e.contar("SELECT count(*) FROM movimiento_cc"); n != 0 {
			t.Fatalf("movimiento_cc = %d; quiero 0", n)
		}

		// RN-22: efectivo esperado suma $4.950 netos (no $5.000 entregados).
		esp, err := e.cont.EfectivoEsperadoTurnoAbierto(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if esp.PagosEfectivoVentasCentavos != 495_000 {
			t.Fatalf("PagosEfectivoVentasCentavos = %d; quiero 495000", esp.PagosEfectivoVentasCentavos)
		}

		// Outbox en la misma transacción con evento VentaConfirmada y estado PENDIENTE.
		var evTipo, evEstado, payloadStr string
		if err := e.base.Lector().QueryRowContext(t.Context(),
			"SELECT evento, estado, payload_json FROM outbox ORDER BY id DESC LIMIT 1").
			Scan(&evTipo, &evEstado, &payloadStr); err != nil {
			t.Fatal(err)
		}
		if evTipo != "VentaConfirmada" || evEstado != "PENDIENTE" {
			t.Fatalf("outbox = (%q, %q); quiero (VentaConfirmada, PENDIENTE)", evTipo, evEstado)
		}
		var payload struct {
			VentaID        int64 `json:"venta_id"`
			NumeroTicket   int64 `json:"numero_ticket"`
			TurnoID        int64 `json:"turno_id"`
			DispositivoID  int64 `json:"dispositivo_id"`
			Imprimir       bool  `json:"imprimir"`
			AbrirCajon     bool  `json:"abrir_cajon"`
			FacturarManual bool  `json:"facturar_manual"`
		}
		if err := json.Unmarshal([]byte(payloadStr), &payload); err != nil {
			t.Fatalf("payload_json %q: %v", payloadStr, err)
		}
		if payload.VentaID != v.ID || payload.NumeroTicket != v.NumeroTicket ||
			payload.TurnoID != v.TurnoID || payload.DispositivoID != cajaPC.ID ||
			payload.Imprimir != false || payload.AbrirCajon != true || payload.FacturarManual != false {
			t.Fatalf("payload outbox = %+v", payload)
		}
	})

	t.Run("CP-31 + CP-43 + RF-47 siempre/nunca + Despertares en outbox falso", func(t *testing.T) {
		outFalso := posfalso.NuevoPublicadorOutbox()
		e := nuevoEntornoCobro(t, conModoImpresion("siempre", "no_imprimir"), conOutboxFalso(outFalso))
		e.prepararProducto("Fideo", 113_000, "7792222222222") // $1.130 exacto sin redondeo (CP-43)
		e.escanear("7792222222222", 1)

		// Aunque pida imprimir=false, modo "siempre" fuerza imprimir=true.
		res, err := e.pos.CobrarTicket(conCaja(t), servicio.CobrarPedido{
			Tramos:   []dominio.TramoCobro{{Medio: dominio.MedioEfectivo, MontoCentavos: 113_000, EfectivoRecibidoCentavos: cent(113_000)}},
			Imprimir: ptr(false),
		})
		if err != nil {
			t.Fatalf("CobrarTicket siempre: %v", err)
		}
		if !res.Imprimir || res.Venta.TotalFinalCentavos != 113_000 {
			t.Fatalf("res = %+v; quiero Imprimir=true Total=113000", res)
		}
		pubs := outFalso.Publicados()
		if len(pubs) != 1 || pubs[0].Tipo != "VentaConfirmada" || outFalso.Despertares() != 1 {
			t.Fatalf("outbox falso publicados=%+v despertares=%d", pubs, outFalso.Despertares())
		}

		// Modo "nunca": incluso con Imprimir=true, resuelve Imprimir=false.
		eNunca := nuevoEntornoCobro(t, conModoImpresion("nunca", "imprimir"))
		eNunca.prepararProducto("Arroz", 730_000, "7793333333333") // CP-31: $7.300
		eNunca.escanear("7793333333333", 1)
		resNunca, err := eNunca.pos.CobrarTicket(conCaja(t), servicio.CobrarPedido{
			Tramos:   []dominio.TramoCobro{{Medio: dominio.MedioEfectivo, MontoCentavos: 730_000, EfectivoRecibidoCentavos: cent(1_000_000)}},
			Imprimir: ptr(true),
		})
		if err != nil {
			t.Fatalf("CobrarTicket nunca: %v", err)
		}
		if resNunca.Imprimir || resNunca.VueltoCentavos != 270_000 {
			t.Fatalf("CP-31/nunca = %+v; quiero Imprimir=false Vuelto=270000", resNunca)
		}
	})
}

// RN-08, CP-43 @PC-1: cuando el ticket tiene un ítem AJUSTE, valida contra total_final_centavos sin redondear.
func TestCobrarTicket_ConAjusteRN08_Y_RedondeoCero(t *testing.T) {
	e := nuevoEntornoCobro(t)
	e.prepararProducto("Queso", 500_000, "7794444444444") // $5.000
	v := e.escanear("7794444444444", 1)

	// Insertar ítem AJUSTE de -$50 (-5.000 centavos) y actualizar totales de la venta EnCurso.
	ahoraStr := db.Fecha(e.reloj.Ahora())
	if _, err := e.base.Escritor().ExecContext(t.Context(), `
		INSERT INTO item_venta (venta_id, tipo, descripcion, cantidad_milesimas, unidades_por_pack,
			precio_unitario_centavos, importe_centavos, created_at)
		VALUES (?, 'AJUSTE', 'Descuento promoción', 1000, 1, -5000, -5000, ?)`,
		v.ID, ahoraStr); err != nil {
		t.Fatal(err)
	}
	if _, err := e.base.Escritor().ExecContext(t.Context(), `
		UPDATE venta SET ajustes_centavos = -5000, total_final_centavos = 495000 WHERE id = ?`,
		v.ID); err != nil {
		t.Fatal(err)
	}

	res, err := e.pos.CobrarTicket(conCaja(t), servicio.CobrarPedido{
		Tramos: []dominio.TramoCobro{
			{Medio: dominio.MedioEfectivo, MontoCentavos: 495_000, EfectivoRecibidoCentavos: cent(500_000)},
		},
	})
	if err != nil {
		t.Fatalf("CobrarTicket con AJUSTE: %v", err)
	}
	if res.Venta.TotalBrutoCentavos != 500_000 || res.Venta.AjustesCentavos != -5_000 ||
		res.Venta.TotalFinalCentavos != 495_000 || res.VueltoCentavos != 5_000 {
		t.Fatalf("venta con AJUSTE = %+v", res.Venta)
	}
}

// RF-26, RF-32, RF-71, RN-09, RN-22, CP-29, HU-07 @PC-1: fiado puro, mixto efectivo+fiado,
// borde exacto == límite (sin PIN), cargo en CC y cajón cerrado cuando no hay efectivo.
func TestCobrarTicket_FiadoYMixto_CP29_RN22_Outbox(t *testing.T) {
	t.Run("CP-29 fiado puro: abre cargo CC, no suma RN-22, outbox abrir_cajon=false", func(t *testing.T) {
		pinFalso := posfalso.NuevoVerificadorPIN(1, pinDuenoPrueba)
		e := nuevoEntornoCobro(t, conPINFalso(pinFalso))
		cliID := e.crearCliente("Rosa Díaz", 2_000_000, 0)
		e.prepararProducto("Café", 200_000, "7795555555551")
		v := e.escanear("7795555555551", 1)
		if _, err := e.pos.AsignarCliente(conCaja(t), &cliID); err != nil {
			t.Fatal(err)
		}

		res, err := e.pos.CobrarTicket(conCaja(t), servicio.CobrarPedido{
			Tramos: []dominio.TramoCobro{{Medio: dominio.MedioFiado, MontoCentavos: 200_000}},
		})
		if err != nil {
			t.Fatalf("CobrarTicket fiado: %v", err)
		}
		if res.Venta.Estado != dominio.VentaConfirmada || len(res.Pagos) != 1 ||
			res.Pagos[0].Medio != dominio.MedioFiado || res.Pagos[0].AutorizadoPor != nil {
			t.Fatalf("resultado fiado = %+v", res)
		}
		if pinFalso.Llamadas() != 0 {
			t.Fatalf("pinFalso.Llamadas() = %d; quiero 0 dentro del límite", pinFalso.Llamadas())
		}

		cli, movs, err := e.cont.MovimientosCliente(t.Context(), cliID)
		if err != nil {
			t.Fatal(err)
		}
		if cli.SaldoCentavos != 200_000 || len(movs) != 1 || movs[0].Tipo != contdominio.MovCargo ||
			movs[0].VentaID == nil || *movs[0].VentaID != v.ID || movs[0].MontoCentavos != 200_000 {
			t.Fatalf("CC cliente=%+v movs=%+v", cli, movs)
		}

		esp, err := e.cont.EfectivoEsperadoTurnoAbierto(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if esp.PagosEfectivoVentasCentavos != 0 {
			t.Fatalf("RN-22 PagosEfectivoVentas = %d; quiero 0 para fiado", esp.PagosEfectivoVentasCentavos)
		}

		var payloadStr string
		if err := e.base.Lector().QueryRowContext(t.Context(),
			"SELECT payload_json FROM outbox ORDER BY id DESC LIMIT 1").Scan(&payloadStr); err != nil {
			t.Fatal(err)
		}
		var payload struct {
			AbrirCajon bool `json:"abrir_cajon"`
		}
		if err := json.Unmarshal([]byte(payloadStr), &payload); err != nil {
			t.Fatal(err)
		}
		if payload.AbrirCajon {
			t.Fatalf("fiado puro no debe abrir cajón (%s)", payloadStr)
		}
	})

	t.Run("RF-71 mixto efectivo + fiado en borde == límite no pide PIN y solo carga tramo fiado", func(t *testing.T) {
		pinFalso := posfalso.NuevoVerificadorPIN(1, pinDuenoPrueba)
		e := nuevoEntornoCobro(t, conPINFalso(pinFalso))
		// Saldo $15.000 + fiado $5.000 == límite $20.000 exacto.
		cliID := e.crearCliente("Carlos Paz", 2_000_000, 1_500_000)
		e.prepararProducto("Queso barra", 900_000, "7795555555552")
		e.escanear("7795555555552", 1)
		if _, err := e.pos.AsignarCliente(conCaja(t), &cliID); err != nil {
			t.Fatal(err)
		}

		res, err := e.pos.CobrarTicket(conCaja(t), servicio.CobrarPedido{
			Tramos: []dominio.TramoCobro{
				{Medio: dominio.MedioEfectivo, MontoCentavos: 400_000, EfectivoRecibidoCentavos: cent(500_000)},
				{Medio: dominio.MedioFiado, MontoCentavos: 500_000},
			},
		})
		if err != nil {
			t.Fatalf("CobrarTicket mixto borde: %v", err)
		}
		if res.VueltoCentavos != 100_000 || len(res.Pagos) != 2 || pinFalso.Llamadas() != 0 {
			t.Fatalf("res=%+v pinLlamadas=%d", res, pinFalso.Llamadas())
		}
		cli, err := e.cont.ObtenerCliente(t.Context(), cliID)
		if err != nil {
			t.Fatal(err)
		}
		if cli.SaldoCentavos != 2_000_000 || cli.EstadoDeuda != contdominio.EstadoLimiteSuperado {
			t.Fatalf("cliente borde = %+v", cli)
		}
		esp, err := e.cont.EfectivoEsperadoTurnoAbierto(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if esp.PagosEfectivoVentasCentavos != 400_000 {
			t.Fatalf("RN-22 mixto = %d; quiero 400000", esp.PagosEfectivoVentasCentavos)
		}
		if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = ?", servicio.AccionFiadoSobreLimite); n != 0 {
			t.Fatalf("FIADO_SOBRE_LIMITE = %d; quiero 0", n)
		}
	})

	t.Run("fiado_enabled=false rechaza tramo FIADO con ErrFiadoDeshabilitado", func(t *testing.T) {
		e := nuevoEntornoCobro(t, conFiado(false))
		// Sembrar cliente directo en BD para probar defensa en el servicio aunque fiado esté apagado.
		ahora := db.Fecha(fechaRef)
		rCli, err := e.base.Escritor().ExecContext(t.Context(), `
			INSERT INTO cliente (nombre, limite_centavos, activo, created_at, updated_at)
			VALUES ('Cliente viejo', 1000000, 1, ?, ?)`, ahora, ahora)
		if err != nil {
			t.Fatal(err)
		}
		cliID, _ := rCli.LastInsertId()
		e.prepararProducto("Pan", 100_000, "7795555555553")
		v := e.escanear("7795555555553", 1)
		if _, err := e.base.Escritor().ExecContext(t.Context(),
			"UPDATE venta SET cliente_id = ? WHERE id = ?", cliID, v.ID); err != nil {
			t.Fatal(err)
		}

		_, err = e.pos.CobrarTicket(conCaja(t), servicio.CobrarPedido{
			Tramos: []dominio.TramoCobro{{Medio: dominio.MedioFiado, MontoCentavos: 100_000}},
		})
		if !errors.Is(err, dominio.ErrFiadoDeshabilitado) {
			t.Fatalf("err = %v; quiero ErrFiadoDeshabilitado", err)
		}
	})
}

// CP-34, RN-21, RNF-04 @PC-1: fiado sobre el límite con adaptadores REALES (SQLite MaxOpenConns=1,
// Argon2id + usuarios.RequierePIN + contabilidad + outbox) prueba ausencia de deadlock,
// PIN_RECHAZADO en fallo, FIADO_SOBRE_LIMITE con autorizado_por en éxito y logs sin secretos.
func TestCobrarTicket_FiadoSobreLimite_CP34_SinDeadlock_Y_Auditoria(t *testing.T) {
	t.Run("CP-34 sin PIN -> pin_requerido; formato inválido -> pin_formato; PIN malo -> PIN_RECHAZADO; PIN válido -> confirma y audita", func(t *testing.T) {
		e := nuevoEntornoCobro(t)
		cliID := e.crearCliente("Luis Gómez", 2_000_000, 1_500_000) // disponible $5.000
		e.prepararProducto("Jamón", 600_000, "7796666666661")       // $6.000 > $5.000
		v := e.escanear("7796666666661", 1)
		if _, err := e.pos.AsignarCliente(conCaja(t), &cliID); err != nil {
			t.Fatal(err)
		}

		ctxLim, cancelar := context.WithTimeout(conCaja(t), 4*time.Second)
		defer cancelar()

		// 1) Sin PIN: no audita ni confirma.
		_, err := e.pos.CobrarTicket(ctxLim, servicio.CobrarPedido{
			Tramos: []dominio.TramoCobro{{Medio: dominio.MedioFiado, MontoCentavos: 600_000}},
		})
		if !errors.Is(err, dominio.ErrPINRequerido) {
			t.Fatalf("sin PIN err = %v; quiero ErrPINRequerido", err)
		}
		if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion IN ('PIN_RECHAZADO', 'FIADO_SOBRE_LIMITE')"); n != 0 {
			t.Fatalf("auditoría sin PIN = %d; quiero 0", n)
		}

		// 2) PIN con formato inválido ("12").
		_, err = e.pos.CobrarTicket(ctxLim, servicio.CobrarPedido{
			Tramos: []dominio.TramoCobro{{Medio: dominio.MedioFiado, MontoCentavos: 600_000}},
			PIN:    registro.Secreto("12"),
		})
		if !errors.Is(err, dominio.ErrPINFormato) {
			t.Fatalf("PIN formato err = %v; quiero ErrPINFormato", err)
		}

		// 3) PIN incorrecto ("9999"): audita PIN_RECHAZADO sin deadlock y mantiene EnCurso.
		_, err = e.pos.CobrarTicket(ctxLim, servicio.CobrarPedido{
			Tramos: []dominio.TramoCobro{{Medio: dominio.MedioFiado, MontoCentavos: 600_000}},
			PIN:    registro.Secreto("9999"),
		})
		if !errors.Is(err, dominio.ErrPINIncorrecto) {
			t.Fatalf("PIN malo err = %v; quiero ErrPINIncorrecto", err)
		}
		if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = 'PIN_RECHAZADO'"); n != 2 {
			t.Fatalf("PIN_RECHAZADO = %d; quiero 2", n)
		}
		if n := e.contar("SELECT count(*) FROM pago"); n != 0 {
			t.Fatalf("pagos tras PIN malo = %d; quiero 0", n)
		}

		// 4) PIN válido ("7391"): confirma venta, guarda autorizado_por, audita FIADO_SOBRE_LIMITE y mueve CC.
		res, err := e.pos.CobrarTicket(ctxLim, servicio.CobrarPedido{
			Tramos: []dominio.TramoCobro{{Medio: dominio.MedioFiado, MontoCentavos: 600_000}},
			PIN:    registro.Secreto(pinDuenoPrueba),
		})
		if err != nil {
			t.Fatalf("CP-34 con PIN válido: %v", err)
		}
		if res.Venta.Estado != dominio.VentaConfirmada || len(res.Pagos) != 1 ||
			res.Pagos[0].AutorizadoPor == nil || *res.Pagos[0].AutorizadoPor != e.dueno {
			t.Fatalf("res CP-34 = %+v; quiero AutorizadoPor=%d", res, e.dueno)
		}

		var audAut sql.NullInt64
		var audEntidad string
		var audEntidadID sql.NullInt64
		var detalleJSON string
		if err := e.base.Lector().QueryRowContext(t.Context(), `
			SELECT autorizado_por, entidad, entidad_id, detalle_json
			FROM log_auditoria WHERE accion = ?`, servicio.AccionFiadoSobreLimite).
			Scan(&audAut, &audEntidad, &audEntidadID, &detalleJSON); err != nil {
			t.Fatal(err)
		}
		if !audAut.Valid || audAut.Int64 != e.dueno || audEntidad != "venta" || !audEntidadID.Valid || audEntidadID.Int64 != v.ID {
			t.Fatalf("auditoría FIADO_SOBRE_LIMITE aut=%+v entidad=%s/%+v", audAut, audEntidad, audEntidadID)
		}

		// RNF-04: ningún log ni detalle_json ni outbox puede contener el PIN.
		for _, aguja := range []string{pinDuenoPrueba, "9999"} {
			if strings.Contains(e.logBuf.String(), aguja) || strings.Contains(detalleJSON, aguja) {
				t.Fatalf("secreto %q filtrado en log o auditoría", aguja)
			}
		}

		cli, err := e.cont.ObtenerCliente(t.Context(), cliID)
		if err != nil {
			t.Fatal(err)
		}
		if cli.SaldoCentavos != 2_100_000 || cli.EstadoDeuda != contdominio.EstadoLimiteSuperado {
			t.Fatalf("saldo post CP-34 = %+v; quiero 2100000 limite_superado", cli)
		}
	})

	t.Run("dueño sin PIN configurado rechaza con ErrFaltaDueno", func(t *testing.T) {
		e := nuevoEntornoCobro(t)
		cliID := e.crearCliente("Sin PIN", 100_000, 100_000)
		e.prepararProducto("Yerba", 50_000, "7796666666662")
		e.escanear("7796666666662", 1)
		if _, err := e.pos.AsignarCliente(conCaja(t), &cliID); err != nil {
			t.Fatal(err)
		}
		if _, err := e.base.Escritor().ExecContext(t.Context(), "UPDATE usuario SET pin_hash = NULL WHERE id = ?", e.dueno); err != nil {
			t.Fatal(err)
		}
		_, err := e.pos.CobrarTicket(conCaja(t), servicio.CobrarPedido{
			Tramos: []dominio.TramoCobro{{Medio: dominio.MedioFiado, MontoCentavos: 50_000}},
			PIN:    registro.Secreto(pinDuenoPrueba),
		})
		if !errors.Is(err, dominio.ErrFaltaDueno) {
			t.Fatalf("sin PIN en BD err = %v; quiero ErrFaltaDueno", err)
		}
	})
}

type pinConHookModificacion struct {
	duenoID int64
	antes   func()
}

func (p *pinConHookModificacion) VerificarDueno(_ context.Context, _ string, _, _ int64, _ registro.Secreto) (int64, error) {
	if p.antes != nil {
		p.antes()
	}
	return p.duenoID, nil
}

// Atomicidad en una transacción (pago + CC + venta + auditoría + outbox), detección
// de ticket modificado concurrentemente durante validación de PIN y rechazo de doble cobro.
func TestCobrarTicket_FallasYAtomicidadYConcurrencia(t *testing.T) {
	t.Run("falla RegistradorCobros -> rollback total (venta EnCurso, 0 outbox, 0 despertares)", func(t *testing.T) {
		cbFalso := posfalso.NuevoRegistradorCobros()
		cbFalso.FallarCon(errors.New("error simulado pago"))
		outFalso := posfalso.NuevoPublicadorOutbox()
		e := nuevoEntornoCobro(t, conCobrosFalso(cbFalso), conOutboxFalso(outFalso))
		e.prepararProducto("Leche", 150_000, "7797777777771")
		v := e.escanear("7797777777771", 1)

		_, err := e.pos.CobrarTicket(conCaja(t), servicio.CobrarPedido{
			Tramos: []dominio.TramoCobro{{Medio: dominio.MedioEfectivo, MontoCentavos: 150_000, EfectivoRecibidoCentavos: cent(200_000)}},
		})
		if err == nil {
			t.Fatal("esperaba error de RegistradorCobros")
		}
		if outFalso.Despertares() != 0 || len(outFalso.Publicados()) != 0 {
			t.Fatalf("outbox falso recibió evento/despertar tras rollback: pub=%d desp=%d",
				len(outFalso.Publicados()), outFalso.Despertares())
		}
		var estado string
		if err := e.base.Lector().QueryRowContext(t.Context(), "SELECT estado FROM venta WHERE id = ?", v.ID).Scan(&estado); err != nil {
			t.Fatal(err)
		}
		if estado != string(dominio.VentaEnCurso) {
			t.Fatalf("estado tras rollback = %q; quiero EnCurso", estado)
		}
	})

	t.Run("falla PublicadorOutbox -> rollback de pago real, movimiento_cc real y venta", func(t *testing.T) {
		outFalso := posfalso.NuevoPublicadorOutbox()
		outFalso.FallarCon(errors.New("error simulado outbox"))
		e := nuevoEntornoCobro(t, conOutboxFalso(outFalso))
		cliID := e.crearCliente("Cliente rollback", 1_000_000, 0)
		e.prepararProducto("Galletitas", 200_000, "7797777777772")
		v := e.escanear("7797777777772", 1)
		if _, err := e.pos.AsignarCliente(conCaja(t), &cliID); err != nil {
			t.Fatal(err)
		}

		_, err := e.pos.CobrarTicket(conCaja(t), servicio.CobrarPedido{
			Tramos: []dominio.TramoCobro{{Medio: dominio.MedioFiado, MontoCentavos: 200_000}},
		})
		if err == nil {
			t.Fatal("esperaba error de PublicadorOutbox")
		}
		if outFalso.Despertares() != 0 {
			t.Fatalf("despertares = %d; quiero 0", outFalso.Despertares())
		}
		if n := e.contar("SELECT count(*) FROM pago"); n != 0 {
			t.Fatalf("pago = %d tras rollback; quiero 0", n)
		}
		if n := e.contar("SELECT count(*) FROM movimiento_cc"); n != 0 {
			t.Fatalf("movimiento_cc = %d tras rollback; quiero 0", n)
		}
		var estado string
		if err := e.base.Lector().QueryRowContext(t.Context(), "SELECT estado FROM venta WHERE id = ?", v.ID).Scan(&estado); err != nil {
			t.Fatal(err)
		}
		if estado != string(dominio.VentaEnCurso) {
			t.Fatalf("estado tras rollback outbox = %q; quiero EnCurso", estado)
		}
	})

	t.Run("modificación concurrente durante verificación de PIN -> ErrTicketModificado", func(t *testing.T) {
		var e *entornoCobro
		hook := &pinConHookModificacion{
			duenoID: 1,
			antes: func() {
				// Mientras valida PIN fuera de tx, se escanea otro ítem al mismo ticket.
				e.escanear("7797777777773", 1)
			},
		}
		e = nuevoEntornoCobro(t, conPINFalso(hook))
		cliID := e.crearCliente("Cliente concurrencia", 2_000_000, 1_500_000)
		e.prepararProducto("Queso", 600_000, "7797777777773")
		v := e.escanear("7797777777773", 1)
		if _, err := e.pos.AsignarCliente(conCaja(t), &cliID); err != nil {
			t.Fatal(err)
		}

		_, err := e.pos.CobrarTicket(conCaja(t), servicio.CobrarPedido{
			Tramos: []dominio.TramoCobro{{Medio: dominio.MedioFiado, MontoCentavos: 600_000}},
			PIN:    registro.Secreto(pinDuenoPrueba),
		})
		if !errors.Is(err, dominio.ErrTicketModificado) {
			t.Fatalf("concurrencia err = %v; quiero ErrTicketModificado", err)
		}
		if n := e.contar("SELECT count(*) FROM pago"); n != 0 {
			t.Fatalf("pagos tras ErrTicketModificado = %d; quiero 0", n)
		}
		if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = ?", servicio.AccionFiadoSobreLimite); n != 0 {
			t.Fatalf("FIADO_SOBRE_LIMITE tras ErrTicketModificado = %d; quiero 0", n)
		}
		var totalFinal int64
		if err := e.base.Lector().QueryRowContext(t.Context(),
			"SELECT total_final_centavos FROM venta WHERE id = ?", v.ID).Scan(&totalFinal); err != nil {
			t.Fatal(err)
		}
		if totalFinal != 1_200_000 {
			t.Fatalf("total_final = %d; esperaba 1200000 en EnCurso", totalFinal)
		}
	})

	t.Run("doble cobro secuencial sobre venta ya confirmada -> ErrTicketVacioCobro sin duplicados", func(t *testing.T) {
		e := nuevoEntornoCobro(t)
		cliID := e.crearCliente("Secuencial", 2_000_000, 0)
		e.prepararProducto("Manteca", 300_000, "7797777777774")
		v := e.escanear("7797777777774", 1)
		if _, err := e.pos.AsignarCliente(conCaja(t), &cliID); err != nil {
			t.Fatal(err)
		}
		pedido := servicio.CobrarPedido{
			Tramos: []dominio.TramoCobro{{Medio: dominio.MedioFiado, MontoCentavos: 300_000}},
		}

		res, err := e.pos.CobrarTicket(conCaja(t), pedido)
		if err != nil {
			t.Fatalf("primer cobro: %v", err)
		}
		if res.Venta.ID != v.ID || res.Venta.Estado != dominio.VentaConfirmada {
			t.Fatalf("primera venta = %+v", res.Venta)
		}

		if _, err := e.pos.CobrarTicket(conCaja(t), pedido); !errors.Is(err, dominio.ErrTicketVacioCobro) {
			t.Fatalf("segundo cobro = %v; quiero ErrTicketVacioCobro", err)
		}

		if n := e.contar("SELECT count(*) FROM venta WHERE estado = 'Confirmada'"); n != 1 {
			t.Fatalf("ventas confirmadas = %d; quiero 1", n)
		}
		if n := e.contar("SELECT count(*) FROM pago"); n != 1 {
			t.Fatalf("pagos = %d; quiero 1", n)
		}
		if n := e.contar("SELECT count(*) FROM movimiento_cc WHERE tipo = 'CARGO'"); n != 1 {
			t.Fatalf("movimientos CARGO = %d; quiero 1", n)
		}
		if n := e.contar("SELECT count(*) FROM outbox WHERE evento = 'VentaConfirmada'"); n != 1 {
			t.Fatalf("outbox VentaConfirmada = %d; quiero 1", n)
		}
	})

	t.Run("doble cobro concurrente (dos goroutines) -> uno confirma y el otro rechaza sin duplicar", func(t *testing.T) {
		e := nuevoEntornoCobro(t)
		cliID := e.crearCliente("Concurrente", 2_000_000, 1_500_000)
		e.prepararProducto("Dulce", 600_000, "7797777777775")
		e.escanear("7797777777775", 1)
		if _, err := e.pos.AsignarCliente(conCaja(t), &cliID); err != nil {
			t.Fatal(err)
		}
		pedido := servicio.CobrarPedido{
			Tramos: []dominio.TramoCobro{{Medio: dominio.MedioFiado, MontoCentavos: 600_000}},
			PIN:    registro.Secreto(pinDuenoPrueba),
		}

		ctxLim, cancelar := context.WithTimeout(conCaja(t), 5*time.Second)
		defer cancelar()

		listo := make(chan struct{})
		var wg sync.WaitGroup
		errs := make([]error, 2)
		for i := range 2 {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				<-listo
				_, errs[idx] = e.pos.CobrarTicket(ctxLim, pedido)
			}(i)
		}
		close(listo)
		wg.Wait()

		okCount := 0
		rechazos := 0
		for _, err := range errs {
			if err == nil {
				okCount++
				continue
			}
			if errors.Is(err, dominio.ErrTicketModificado) || errors.Is(err, dominio.ErrTicketVacioCobro) {
				rechazos++
				continue
			}
			t.Fatalf("error concurrente inesperado: %v", err)
		}
		if okCount != 1 || rechazos != 1 {
			t.Fatalf("resultados concurrentes = %+v; quiero 1 éxito y 1 rechazo", errs)
		}
		if n := e.contar("SELECT count(*) FROM venta WHERE estado = 'Confirmada'"); n != 1 {
			t.Fatalf("ventas confirmadas = %d; quiero 1", n)
		}
		if n := e.contar("SELECT count(*) FROM pago"); n != 1 {
			t.Fatalf("pagos = %d; quiero 1", n)
		}
		if n := e.contar("SELECT count(*) FROM movimiento_cc WHERE tipo = 'CARGO'"); n != 1 {
			t.Fatalf("movimientos CARGO = %d; quiero 1", n)
		}
		if n := e.contar("SELECT count(*) FROM outbox WHERE evento = 'VentaConfirmada'"); n != 1 {
			t.Fatalf("outbox VentaConfirmada = %d; quiero 1", n)
		}
		if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = ?", servicio.AccionFiadoSobreLimite); n != 1 {
			t.Fatalf("FIADO_SOBRE_LIMITE = %d; quiero 1", n)
		}
	})
}

// HU-17, RN-17, RN-18, RN-21 @PC-1, Sec. 7.4: F11 cancela ticket con motivo obligatorio
// cuando tiene ítems (y auditoría TICKET_CANCELADO sin PIN), o cancela vacío sin motivo ni auditoría.
func TestCancelarTicket_F11_HU17_ConItemsYTrasVaciado(t *testing.T) {
	t.Run("exige dispositivo, turno y ticket en curso", func(t *testing.T) {
		e := nuevoEntornoCobro(t)
		if _, err := e.pos.CancelarTicket(t.Context(), "motivo"); !errors.Is(err, servicio.ErrSinDispositivo) {
			t.Fatalf("sin dispositivo = %v; quiero ErrSinDispositivo", err)
		}
		if _, err := e.pos.CancelarTicket(conCaja(t), "motivo"); !errors.Is(err, dominio.ErrTicketVacioCobro) {
			t.Fatalf("sin ticket = %v; quiero ErrTicketVacioCobro", err)
		}

		eSinTurno := nuevoEntornoCobro(t, sinTurnoAbierto())
		if _, err := eSinTurno.pos.CancelarTicket(conCaja(t), "motivo"); !errors.Is(err, dominio.ErrSinTurno) {
			t.Fatalf("sin turno = %v; quiero ErrSinTurno", err)
		}
	})

	t.Run("con ítems exige motivo 1..500, audita TICKET_CANCELADO sin PIN y no crea pagos/outbox", func(t *testing.T) {
		e := nuevoEntornoCobro(t)
		e.prepararProducto("Pan", 120_000, "7798888888881")
		v := e.escanear("7798888888881", 2) // $2.400

		for _, invalido := range []string{"", "   \n ", strings.Repeat("x", 501)} {
			_, err := e.pos.CancelarTicket(conCaja(t), invalido)
			var de *dominio.Error
			if !errors.As(err, &de) || de.Codigo != dominio.CodigoDatosInvalidos {
				t.Fatalf("motivo inválido (%d) = %v; quiero datos_invalidos", len([]rune(invalido)), err)
			}
		}

		cancelada, err := e.pos.CancelarTicket(conCaja(t), "  Cliente se olvidó la billetera  ")
		if err != nil {
			t.Fatalf("CancelarTicket: %v", err)
		}
		if cancelada.Estado != dominio.VentaCancelada ||
			cancelada.MotivoCancelacion == nil ||
			*cancelada.MotivoCancelacion != "Cliente se olvidó la billetera" {
			t.Fatalf("cancelada = %+v", cancelada)
		}
		if enCurso, err := e.pos.TicketEnCurso(conCaja(t)); err != nil || enCurso != nil {
			t.Fatalf("TicketEnCurso tras cancelar = %+v, %v", enCurso, err)
		}
		if n := e.contar("SELECT count(*) FROM pago"); n != 0 {
			t.Fatalf("pago = %d; quiero 0", n)
		}
		if n := e.contar("SELECT count(*) FROM outbox"); n != 0 {
			t.Fatalf("outbox = %d; quiero 0", n)
		}

		var aut sql.NullInt64
		var entidad string
		var entidadID sql.NullInt64
		var detalle string
		if err := e.base.Lector().QueryRowContext(t.Context(), `
			SELECT autorizado_por, entidad, entidad_id, detalle_json
			FROM log_auditoria WHERE accion = ?`, servicio.AccionTicketCancelado).
			Scan(&aut, &entidad, &entidadID, &detalle); err != nil {
			t.Fatal(err)
		}
		if aut.Valid || entidad != "venta" || !entidadID.Valid || entidadID.Int64 != v.ID ||
			!strings.Contains(detalle, "Cliente se olvidó la billetera") {
			t.Fatalf("auditoría TICKET_CANCELADO = aut=%+v ent=%s/%+v det=%s", aut, entidad, entidadID, detalle)
		}
	})

	t.Run("vaciado con Supr (0 ítems activos) cancela sin motivo ni auditoría TICKET_CANCELADO", func(t *testing.T) {
		e := nuevoEntornoCobro(t)
		e.prepararProducto("Leche", 180_000, "7798888888882")
		v := e.escanear("7798888888882", 1)
		if _, err := e.pos.SuprimirItem(conCaja(t), v.Items[0].ID); err != nil {
			t.Fatal(err)
		}

		cancelada, err := e.pos.CancelarTicket(conCaja(t), "")
		if err != nil {
			t.Fatalf("CancelarTicket vacía: %v", err)
		}
		if cancelada.Estado != dominio.VentaCancelada || cancelada.MotivoCancelacion != nil {
			t.Fatalf("cancelada vacía = %+v; quiero CANCELADA sin motivo", cancelada)
		}
		if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = ?", servicio.AccionTicketCancelado); n != 0 {
			t.Fatalf("TICKET_CANCELADO tras vacía = %d; quiero 0", n)
		}
	})
}

type entornoPagosManual struct {
	*entornoCobro
	pagos  *pagosservicio.Servicio
	cuenta func(nombre string, trans, qr, tarjeta bool) int64
}

func nuevoEntornoPagosManual(t *testing.T, term pagosdominio.TerminalTarjeta, opts ...opcionCobro) *entornoPagosManual {
	t.Helper()
	e := nuevoEntornoCobro(t, opts...)
	// Habilitamos las acciones de pagos y COBRO_DIGITAL_MANUAL en la auditoría compartida.
	acciones := append(append(append(append(
		catservicio.Acciones(), contservicio.Acciones()...),
		servicio.Acciones()...), usuarios.Acciones()...),
		pagosservicio.Acciones()...)
	e.aud = auditoria.NuevoServicio(e.reloj, e.base, acciones...)
	e.pos = servicio.NuevoCompleto(
		e.base,
		possqlite.NuevoRepositorio(e.base),
		poscont.Nuevo(e.cont),
		poscat.Nuevo(e.cat),
		poscont.Nuevo(e.cont),
		poscont.Nuevo(e.cont),
		posusuarios.Nuevo(e.usu),
		e.outbox,
		e.reloj,
		e.aud,
		true,
		true,
		"preguntar",
		"no_imprimir",
	)
	pagosSvc := pagosservicio.Nuevo(e.base, pagossqlite.NuevoRepositorio(e.base), pagosusuarios.Nuevo(e.usu), e.reloj, e.aud).ConTerminal(term)
	e.pos.ConPagos(pospagos.Nuevo(pagosSvc))

	// Sembrar CUIT válido para asociar cuentas.
	if _, err := pagosSvc.CrearCuit(conCaja(t), pagosdominio.DatosCuitMonotributo{
		CUIT:        "20123456786",
		RazonSocial: "Almacén Don José",
	}, registro.Secreto(pinDuenoPrueba)); err != nil {
		t.Fatalf("CrearCuit: %v", err)
	}

	return &entornoPagosManual{
		entornoCobro: e,
		pagos:        pagosSvc,
		cuenta: func(nombre string, trans, qr, tarjeta bool) int64 {
			t.Helper()
			c, err := pagosSvc.CrearCuenta(conCaja(t), pagosdominio.DatosCuentaCobro{
				CUIT:                "20123456786",
				Tipo:                pagosdominio.TipoCuentaManual,
				Nombre:              nombre,
				AdmiteTransferencia: trans,
				AdmiteQR:            qr,
				AdmiteTarjeta:       tarjeta,
			}, registro.Secreto(pinDuenoPrueba))
			if err != nil {
				t.Fatalf("CrearCuenta(%s): %v", nombre, err)
			}
			return c.ID
		},
	}
}

func ptrS(s string) *string { return &s }
func ptrI(i int) *int       { return &i }

// RF-06, RF-46, RF-77, RN-04, RN-21, CP-39, HU-16 @PC-1:
// transferencia manual (2) sin abrir cajón, mixto efectivo + QR (1 + 3) con
// cajón, auditoría COBRO_DIGITAL_MANUAL sin PIN, outbox y arqueo por cuenta offline.
func TestCobroManual_MixtoOutboxYOffline(t *testing.T) {
	if servicio.AccionCobroDigitalManual != "COBRO_DIGITAL_MANUAL" ||
		!slices.Contains(servicio.Acciones(), servicio.AccionCobroDigitalManual) {
		t.Fatalf("servicio.Acciones() = %v; falta COBRO_DIGITAL_MANUAL", servicio.Acciones())
	}

	t.Run("HU-16 CP-39: transferencia $13.000 sin PIN y sin abrir cajón", func(t *testing.T) {
		e := nuevoEntornoPagosManual(t, pagosmanual.NuevaTerminal())
		cuentaB := e.cuenta("MP Mostrador", true, true, false)
		e.prepararProducto("Compra almacén", 1_300_000, "7795000000011")
		v := e.escanear("7795000000011", 1)

		res, err := e.pos.CobrarTicket(conCaja(t), servicio.CobrarPedido{
			Tramos: []dominio.TramoCobro{{
				Medio:         dominio.MedioTransferencia,
				MontoCentavos: 1_300_000,
				CuentaCobroID: &cuentaB,
			}},
		})
		if err != nil {
			t.Fatalf("CobrarTicket transferencia: %v", err)
		}
		if res.Venta.ID != v.ID || res.Venta.Estado != dominio.VentaConfirmada || res.RecargoTarjetaCentavos != 0 {
			t.Fatalf("Venta/Recargo = %+v, %d", res.Venta, res.RecargoTarjetaCentavos)
		}
		if len(res.Pagos) != 1 || res.Pagos[0].Medio != dominio.MedioTransferencia ||
			res.Pagos[0].MontoCentavos != 1_300_000 || res.Pagos[0].VueltoCentavos != 0 {
			t.Fatalf("Pagos = %+v", res.Pagos)
		}

		// Outbox VentaConfirmada con abrir_cajon = false.
		var payload struct {
			AbrirCajon bool `json:"abrir_cajon"`
		}
		var raw string
		if err := e.base.Lector().QueryRowContext(t.Context(),
			"SELECT payload_json FROM outbox WHERE evento = 'VentaConfirmada' ORDER BY id DESC LIMIT 1").Scan(&raw); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal([]byte(raw), &payload); err != nil {
			t.Fatal(err)
		}
		if payload.AbrirCajon {
			t.Errorf("transferencia pura abrió cajón (abrir_cajon=true)")
		}

		// Pago persistido con cuenta_cobro_id y aprobado_manual=1.
		var cbID sql.NullInt64
		var apManual int
		if err := e.base.Lector().QueryRowContext(t.Context(),
			"SELECT cuenta_cobro_id, aprobado_manual FROM pago WHERE venta_id = ?", v.ID).Scan(&cbID, &apManual); err != nil {
			t.Fatal(err)
		}
		if !cbID.Valid || cbID.Int64 != cuentaB || apManual != 1 {
			t.Errorf("pago cuenta_cobro_id=%+v aprobado_manual=%d; quiero %d, 1", cbID, apManual, cuentaB)
		}

		// Auditoría COBRO_DIGITAL_MANUAL sin PIN (autorizado_por IS NULL).
		var aut sql.NullInt64
		if err := e.base.Lector().QueryRowContext(t.Context(),
			"SELECT autorizado_por FROM log_auditoria WHERE accion = ? AND entidad_id = ?",
			servicio.AccionCobroDigitalManual, v.ID).Scan(&aut); err != nil {
			t.Fatalf("falta auditoría COBRO_DIGITAL_MANUAL: %v", err)
		}
		if aut.Valid {
			t.Errorf("COBRO_DIGITAL_MANUAL en PC-1 no debe requerir PIN (autorizado_por=%+v)", aut)
		}
	})

	t.Run("HU-16 mixto $7.000 efectivo + $13.000 QR: abre cajón y suma al arqueo por cuenta", func(t *testing.T) {
		e := nuevoEntornoPagosManual(t, pagosmanual.NuevaTerminal())
		cuentaB := e.cuenta("Cuenta QR B", false, true, false)
		e.prepararProducto("Compra grande", 2_000_000, "7795000000028")
		v := e.escanear("7795000000028", 1)

		res, err := e.pos.CobrarTicket(conCaja(t), servicio.CobrarPedido{
			Tramos: []dominio.TramoCobro{
				{Medio: dominio.MedioEfectivo, MontoCentavos: 700_000, EfectivoRecibidoCentavos: cent(1_000_000)},
				{Medio: dominio.MedioQR, MontoCentavos: 1_300_000, CuentaCobroID: &cuentaB},
			},
		})
		if err != nil {
			t.Fatalf("CobrarTicket mixto 1+3: %v", err)
		}
		if res.VueltoCentavos != 300_000 || len(res.Pagos) != 2 {
			t.Fatalf("Vuelto=%d Pagos=%+v", res.VueltoCentavos, res.Pagos)
		}

		var raw string
		if err := e.base.Lector().QueryRowContext(t.Context(),
			"SELECT payload_json FROM outbox WHERE evento = 'VentaConfirmada' AND json_extract(payload_json,'$.venta_id') = ?", v.ID).Scan(&raw); err != nil {
			t.Fatal(err)
		}
		var payload struct {
			AbrirCajon bool `json:"abrir_cajon"`
		}
		_ = json.Unmarshal([]byte(raw), &payload)
		if !payload.AbrirCajon {
			t.Errorf("mixto con efectivo debe abrir cajón (abrir_cajon=false)")
		}

		resumen, err := e.cont.CierreX(conCaja(t), false, nil)
		if err != nil {
			t.Fatalf("CierreX: %v", err)
		}
		if len(resumen.VentasPorCuenta) != 1 || resumen.VentasPorCuenta[0].CuentaCobroID != cuentaB ||
			resumen.VentasPorCuenta[0].MontoCentavos != 1_300_000 {
			t.Errorf("VentasPorCuenta = %+v; quiero cuenta %d por 1300000", resumen.VentasPorCuenta, cuentaB)
		}
	})
}

// RF-53, RN-04, RN-12, RNF-13 @PC-1:
// tarjeta con recargo AJUSTE integrado en el pago, TerminalFalsa rechaza sin
// tocar tx, y 409 ErrCuponRepetido revierte todo incluido el ítem AJUSTE.
func TestTarjetaManual_CuponUnicoYRollback(t *testing.T) {
	t.Run("recargo en cuotas crea AJUSTE en ticket y suma en PAGO TARJETA", func(t *testing.T) {
		tf := pagosfalso.NuevaTerminal()
		e := nuevoEntornoPagosManual(t, tf)
		cuentaT := e.cuenta("Posnet Caja", false, false, true)
		e.prepararProducto("Queso horma", 1_000_000, "7795000000035")
		v := e.escanear("7795000000035", 1)

		res, err := e.pos.CobrarTicket(conCaja(t), servicio.CobrarPedido{
			Tramos: []dominio.TramoCobro{{
				Medio:         dominio.MedioTarjeta,
				MontoCentavos: 1_000_000,
				CuentaCobroID: &cuentaT,
				MarcaTarjeta:  ptrS("Visa"),
				Ultimos4:      ptrS("1234"),
				Cuotas:        ptrI(3),
				RecargoPB:     1000, // 10 % -> $1.000 (100_000)
				Lote:          ptrS("001"),
				Cupon:         ptrS("0042"),
			}},
		})
		if err != nil {
			t.Fatalf("CobrarTicket tarjeta: %v", err)
		}
		if res.RecargoTarjetaCentavos != 100_000 || res.Venta.TotalFinalCentavos != 1_100_000 || res.Venta.AjustesCentavos != 100_000 {
			t.Fatalf("Venta/Recargo = %+v, %d; quiero total=1100000 recargo=100000", res.Venta, res.RecargoTarjetaCentavos)
		}
		if len(res.Pagos) != 1 || res.Pagos[0].MontoCentavos != 1_100_000 {
			t.Fatalf("Pagos = %+v; quiero monto 1100000 (base+recargo)", res.Pagos)
		}
		if n := e.contar("SELECT count(*) FROM item_venta WHERE venta_id = ? AND tipo = 'AJUSTE' AND importe_centavos = 100000", v.ID); n != 1 {
			t.Errorf("items AJUSTE = %d; quiero 1", n)
		}
		if llamadas := tf.LlamadasCobro(); len(llamadas) != 1 || llamadas[0].MontoCentavos != 1_100_000 {
			t.Errorf("TerminalFalsa llamadas = %+v; quiero 1 por 1100000", llamadas)
		}
	})

	t.Run("TerminalFalsa rechaza o falla sin abrir tx ni agregar AJUSTE", func(t *testing.T) {
		tf := pagosfalso.NuevaTerminal()
		e := nuevoEntornoPagosManual(t, tf)
		cuentaT := e.cuenta("Posnet Caja", false, false, true)
		e.prepararProducto("Salame", 500_000, "7795000000042")
		v := e.escanear("7795000000042", 1)

		tramo := dominio.TramoCobro{
			Medio:         dominio.MedioTarjeta,
			MontoCentavos: 500_000,
			CuentaCobroID: &cuentaT,
			MarcaTarjeta:  ptrS("Visa"),
			Cuotas:        ptrI(3),
			RecargoPB:     1000,
			Lote:          ptrS("001"),
			Cupon:         ptrS("0077"),
		}

		tf.ProgramarRechazo("Fondos insuficientes")
		if _, err := e.pos.CobrarTicket(conCaja(t), servicio.CobrarPedido{Tramos: []dominio.TramoCobro{tramo}}); err == nil {
			t.Fatal("rechazo de terminal debía devolver error")
		}
		tf.FallarCon(pagosdominio.ErrTerminalNoDisponible)
		_, err := e.pos.CobrarTicket(conCaja(t), servicio.CobrarPedido{Tramos: []dominio.TramoCobro{tramo}})
		var domErr *dominio.Error
		if !errors.As(err, &domErr) || domErr.Codigo != dominio.CodigoNoDisponible {
			t.Fatalf("timeout terminal err = %v; quiero no_disponible", err)
		}

		// Venta intacta en EnCurso, sin AJUSTE ni pagos.
		enCurso, err := e.pos.TicketEnCurso(conCaja(t))
		if err != nil || enCurso == nil || enCurso.ID != v.ID || enCurso.TotalFinalCentavos != 500_000 || enCurso.AjustesCentavos != 0 {
			t.Fatalf("ticket modificado tras falla de terminal: %+v, %v", enCurso, err)
		}
		if n := e.contar("SELECT count(*) FROM item_venta WHERE venta_id = ? AND tipo = 'AJUSTE'", v.ID); n != 0 {
			t.Errorf("AJUSTE huérfano = %d; quiero 0", n)
		}
		if n := e.contar("SELECT count(*) FROM pago WHERE venta_id = ?", v.ID); n != 0 {
			t.Errorf("pagos = %d; quiero 0", n)
		}
	})

	t.Run("ErrCuponRepetido revierte todo incluido el AJUSTE y permite otra cuenta", func(t *testing.T) {
		tf := pagosfalso.NuevaTerminal()
		e := nuevoEntornoPagosManual(t, tf)
		cuentaA := e.cuenta("Posnet A", false, false, true)
		cuentaB := e.cuenta("Posnet B", false, false, true)
		e.prepararProducto("Dulce", 500_000, "7795000000059")

		// Primer cobro exitoso con (cuentaA, lote 001, cupón 0042).
		e.escanear("7795000000059", 1)
		if _, err := e.pos.CobrarTicket(conCaja(t), servicio.CobrarPedido{
			Tramos: []dominio.TramoCobro{{
				Medio:         dominio.MedioTarjeta,
				MontoCentavos: 500_000,
				CuentaCobroID: &cuentaA,
				MarcaTarjeta:  ptrS("Visa"),
				Cuotas:        ptrI(1),
				Lote:          ptrS("001"),
				Cupon:         ptrS("0042"),
			}},
		}); err != nil {
			t.Fatalf("primer cobro tarjeta: %v", err)
		}

		// Segundo cobro con el mismo (cuentaA, 001, 0042) y recargo 10% -> ErrCuponRepetido + rollback total.
		v2 := e.escanear("7795000000059", 1)
		_, err := e.pos.CobrarTicket(conCaja(t), servicio.CobrarPedido{
			Tramos: []dominio.TramoCobro{{
				Medio:         dominio.MedioTarjeta,
				MontoCentavos: 500_000,
				CuentaCobroID: &cuentaA,
				MarcaTarjeta:  ptrS("Visa"),
				Cuotas:        ptrI(3),
				RecargoPB:     1000,
				Lote:          ptrS("001"),
				Cupon:         ptrS("0042"),
			}},
		})
		if !errors.Is(err, dominio.ErrCuponRepetido) {
			t.Fatalf("cupón duplicado err = %v; quiero ErrCuponRepetido", err)
		}

		enCurso, err := e.pos.TicketEnCurso(conCaja(t))
		if err != nil || enCurso == nil || enCurso.ID != v2.ID || enCurso.Estado != dominio.VentaEnCurso ||
			enCurso.TotalFinalCentavos != 500_000 || enCurso.AjustesCentavos != 0 {
			t.Fatalf("rollback falló, ticket = %+v, %v", enCurso, err)
		}
		if n := e.contar("SELECT count(*) FROM item_venta WHERE venta_id = ? AND tipo = 'AJUSTE'", v2.ID); n != 0 {
			t.Errorf("quedó AJUSTE huérfano tras ErrCuponRepetido (%d)", n)
		}
		if n := e.contar("SELECT count(*) FROM pago WHERE venta_id = ?", v2.ID); n != 0 {
			t.Errorf("quedó pago tras ErrCuponRepetido (%d)", n)
		}
		if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = ? AND entidad_id = ?", servicio.AccionCobroDigitalManual, v2.ID); n != 0 {
			t.Errorf("quedó auditoría tras rollback (%d)", n)
		}

		// Mismo lote/cupón en otra cuenta (cuentaB) sí debe confirmarse.
		resOK, err := e.pos.CobrarTicket(conCaja(t), servicio.CobrarPedido{
			Tramos: []dominio.TramoCobro{{
				Medio:         dominio.MedioTarjeta,
				MontoCentavos: 500_000,
				CuentaCobroID: &cuentaB,
				MarcaTarjeta:  ptrS("Visa"),
				Cuotas:        ptrI(3),
				RecargoPB:     1000,
				Lote:          ptrS("001"),
				Cupon:         ptrS("0042"),
			}},
		})
		if err != nil || resOK.Venta.Estado != dominio.VentaConfirmada {
			t.Fatalf("mismo cupón en otra cuenta falló: %+v, %v", resOK, err)
		}
	})
}

// mpSinInternet responde mientras se conecta la cuenta; con cortado=true
// cualquier llamada hace fallar la prueba.
type mpSinInternet struct {
	t       *testing.T
	cortado bool
}

func (m *mpSinInternet) llamar() error {
	if m.cortado {
		m.t.Error("el cobro Manual consultó a Mercado Pago")
		return pagosdominio.ErrMPSinConexion
	}
	return nil
}

func (m *mpSinInternet) VerificarToken(context.Context, registro.Secreto) (pagosdominio.UsuarioMP, error) {
	return pagosdominio.UsuarioMP{ID: "100001"}, m.llamar()
}

func (m *mpSinInternet) ListarSucursales(context.Context, registro.Secreto, string) ([]pagosdominio.SucursalMP, error) {
	return nil, m.llamar()
}

func (m *mpSinInternet) ListarCajas(context.Context, registro.Secreto) ([]pagosdominio.CajaMP, error) {
	return nil, m.llamar()
}

func (m *mpSinInternet) ListarTerminales(context.Context, registro.Secreto) ([]pagosdominio.TerminalMP, error) {
	return nil, m.llamar()
}

// RF-77, CP-39, HU-16, T-PC2-02: transferencia, QR y tarjeta a mano con cuenta MP, sin
// internet, suman al arqueo de esa cuenta y no abren el cajón.
func TestCobroManual_CuentaMPSinInternet_RF77_CP39(t *testing.T) {
	for _, medio := range []dominio.MedioPago{dominio.MedioTransferencia, dominio.MedioQR, dominio.MedioTarjeta} {
		t.Run(fmt.Sprint(medio), func(t *testing.T) {
			e := nuevoEntornoPagosManual(t, pagosmanual.NuevaTerminal())
			cuenta := e.cuenta("MP Mostrador", true, true, true)

			cif, err := cifrado.NuevoCifrador(cifrado.ClaveAleatoria())
			if err != nil {
				t.Fatal(err)
			}
			mp := &mpSinInternet{t: t}
			svc := pagosservicio.Nuevo(e.base, pagossqlite.NuevoRepositorio(e.base).ConCifrador(cif),
				pagosusuarios.Nuevo(e.usu), e.reloj, e.aud).ConMercadoPago(mp).ConTerminal(pagosmanual.NuevaTerminal())
			e.pos.ConPagos(pospagos.Nuevo(svc))
			res, err := svc.ConectarMP(conCaja(t), cuenta, "TEST-centinela-cobro", registro.Secreto(pinDuenoPrueba))
			if err != nil || res.Cuenta.Tipo != pagosdominio.TipoCuentaMP {
				t.Fatalf("ConectarMP = %+v, %v", res, err)
			}
			mp.cortado = true

			e.prepararProducto("Compra almacén", 1_300_000, "7795000000042")
			v := e.escanear("7795000000042", 1)
			tramo := dominio.TramoCobro{Medio: medio, MontoCentavos: 1_300_000, CuentaCobroID: &cuenta}
			if medio == dominio.MedioTarjeta {
				tramo.MarcaTarjeta, tramo.Cuotas = ptrS("Visa"), ptrI(1)
				tramo.Lote, tramo.Cupon = ptrS("001"), ptrS("0042")
			}
			cobro, err := e.pos.CobrarTicket(conCaja(t), servicio.CobrarPedido{
				Tramos: []dominio.TramoCobro{tramo},
			})
			if err != nil {
				t.Fatalf("CobrarTicket con cuenta MP: %v", err)
			}
			if cobro.Venta.ID != v.ID || cobro.Venta.Estado != dominio.VentaConfirmada {
				t.Fatalf("venta = %+v", cobro.Venta)
			}
			var apManual int
			if err := e.base.Lector().QueryRowContext(t.Context(),
				"SELECT aprobado_manual FROM pago WHERE venta_id = ? AND cuenta_cobro_id = ?", v.ID, cuenta).Scan(&apManual); err != nil {
				t.Fatal(err)
			}
			if apManual != 1 {
				t.Errorf("aprobado_manual = %d; quiero 1", apManual)
			}
			if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = ? AND entidad_id = ?",
				servicio.AccionCobroDigitalManual, v.ID); n != 1 {
				t.Errorf("auditorías COBRO_DIGITAL_MANUAL = %d; quiero 1", n)
			}
			var raw string
			if err := e.base.Lector().QueryRowContext(t.Context(),
				"SELECT payload_json FROM outbox WHERE evento = 'VentaConfirmada' ORDER BY id DESC LIMIT 1").Scan(&raw); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(raw, `"abrir_cajon":false`) {
				t.Errorf("payload = %s; quiero abrir_cajon false", raw)
			}
			resumen, err := e.cont.CierreX(conCaja(t), false, nil)
			if err != nil {
				t.Fatal(err)
			}
			if len(resumen.VentasPorCuenta) != 1 || resumen.VentasPorCuenta[0].CuentaCobroID != cuenta ||
				resumen.VentasPorCuenta[0].MontoCentavos != 1_300_000 {
				t.Errorf("VentasPorCuenta = %+v", resumen.VentasPorCuenta)
			}
		})
	}
}

// RF-06, RF-33, 7.4 (T-PC2-07, tanda 2b): con un tramo ya cobrado (Aprobado) o un pago de Mercado Pago
// llegado y sin cerrar (D6), la caja no deja editar, quitar ítems, pausar ni cancelar, y explica cómo seguir.
func TestCobroParcial_BloqueosYMensajes(t *testing.T) {
	type accion struct {
		nombre string
		hacer  func(e *entornoQR, v dominio.Venta) error
	}
	acciones := []accion{
		{"escanear", func(e *entornoQR, _ dominio.Venta) error {
			_, err := e.pos.EscanearCodigo(conCaja(e.t), servicio.EscanearPedido{Codigo: "7791111111111", Origen: dominio.OrigenLector, Multiplicador: 1})
			return err
		}},
		{"quitar ítem (Supr)", func(e *entornoQR, v dominio.Venta) error {
			_, err := e.pos.SuprimirItem(conCaja(e.t), v.Items[0].ID)
			return err
		}},
		{"pausar", func(e *entornoQR, _ dominio.Venta) error {
			_, err := e.pos.PausarTicketEnCurso(conCaja(e.t))
			return err
		}},
		{"cancelar (F11)", func(e *entornoQR, _ dominio.Venta) error {
			_, err := e.pos.CancelarTicket(conCaja(e.t), "se fue")
			return err
		}},
	}
	intacta := func(e *entornoQR, v dominio.Venta, estados string) {
		e.t.Helper()
		e.quieroEstados(v.ID, estados)
		if e.contar("SELECT count(*) FROM venta") != 1 || e.contar("SELECT sum(cantidad_milesimas) FROM item_venta") != 1000 ||
			e.contar("SELECT count(*) FROM item_venta WHERE devuelto_milesimas > 0") != 0 {
			e.t.Fatal("el ticket cambió o se abrió otro")
		}
	}

	t.Run("tramo Aprobado: cobro_parcial con el mensaje exacto", func(t *testing.T) {
		e := nuevoEntornoQR(t)
		v := e.escanear("7791111111111", 1)
		e.iniciarQR(e.cuenta, 300_000)
		e.aprobarTramo("PAY1")
		e.quieroEstados(v.ID, "EsperandoPago/Aprobado")
		for _, a := range acciones {
			err := a.hacer(e, v)
			if codigoPos(err) != "cobro_parcial" || mensajePos(err) != msjCobroParcial {
				t.Errorf("%s: err = %v; quiero cobro_parcial «%s»", a.nombre, err, msjCobroParcial)
			}
		}
		intacta(e, v, "EsperandoPago/Aprobado")
		e.sinPagos()
	})

	t.Run("tramo Aprobado: se asigna cliente y el resto se cierra con Fiado (Nota 3)", func(t *testing.T) {
		e := nuevoEntornoQR(t)
		cli := e.crearCliente("Rosa Díaz", 1_000_000, 0)
		v := e.escanear("7791111111111", 1)
		e.iniciarQR(e.cuenta, 300_000)
		e.aprobarTramo("PAY1")
		if _, err := e.pos.AsignarCliente(conCaja(t), &cli); err != nil {
			t.Fatalf("asignar cliente con un tramo Aprobado: %v", err)
		}
		res := e.cobrar(dominio.TramoCobro{Medio: dominio.MedioFiado, MontoCentavos: 195_000})
		if res.Venta.Estado != dominio.VentaConfirmada {
			t.Fatalf("venta = %+v", res.Venta)
		}
		e.quieroEstados(v.ID, "Confirmada/Aprobado")
		if e.contar("SELECT count(*) FROM pago WHERE medio = 'QR' AND monto_centavos = 300000 AND id_externo = 'mp:PAY1'") != 1 ||
			e.contar("SELECT count(*) FROM pago WHERE medio = 'FIADO' AND monto_centavos = 195000") != 1 || e.contar("SELECT count(*) FROM pago") != 2 {
			t.Fatal("tienen que ser 2 PAGO: QR integrado + Fiado")
		}
		if e.contar("SELECT count(*) FROM movimiento_cc WHERE venta_id = ? AND monto_centavos = 195000", v.ID) != 1 {
			t.Fatal("el cargo de cuenta corriente tiene que ser por el restante")
		}
	})

	t.Run("pago de MP llegado sin cerrar (D6): pago_sin_cerrar con el monto", func(t *testing.T) {
		e := nuevoEntornoQR(t)
		v, _ := e.vender()
		e.sinRespuesta()
		e.vuelveMP("processed")
		e.seguir()
		e.quieroEstados(v.ID, "EnCurso/Timeout")
		for _, a := range acciones {
			err := a.hacer(e, v)
			if codigoPos(err) != "pago_sin_cerrar" || mensajePos(err) != msjPagoSinCerrar4950 {
				t.Errorf("%s: err = %v; quiero pago_sin_cerrar «%s»", a.nombre, err, msjPagoSinCerrar4950)
			}
		}
		intacta(e, v, "EnCurso/Timeout")
		e.sinPagos()
	})

	t.Run("Timeout pasado a mano sin pago llegado: la venta se edita igual (hoy)", func(t *testing.T) {
		e := nuevoEntornoQR(t)
		v, _ := e.vender()
		e.sinRespuesta()
		if _, err := e.pos.SuprimirItem(conCaja(t), v.Items[0].ID); err != nil {
			t.Fatalf("Supr con un Timeout sin pago: %v", err)
		}
	})

	t.Run("si falla el 2.º tramo la venta sigue EsperandoPago y se cierra con el resto", func(t *testing.T) {
		e := nuevoEntornoQR(t)
		cuentaB := e.segundaCuentaQR("MP B", "almacen.b")
		v := e.escanear("7791111111111", 1)
		e.iniciarQR(e.cuenta, 300_000)
		e.aprobarTramo("PAY1")
		e.mp.fijar(func() { e.mp.status = "created" })
		e.iniciarQR(cuentaB, 195_000)
		e.mp.fijar(func() { e.mp.status = "expired" })
		e.seguir()
		e.quieroEstados(v.ID, "EsperandoPago/Vencido") // no vuelve a EnCurso: hay un tramo cobrado
		e.sinPagos()
		for _, a := range acciones {
			if err := a.hacer(e, v); codigoPos(err) != "cobro_parcial" {
				t.Errorf("%s con el 2.º tramo vencido: err = %v; quiero cobro_parcial", a.nombre, err)
			}
		}
		e.cobrar(dominio.TramoCobro{Medio: dominio.MedioEfectivo, MontoCentavos: 195_000, EfectivoRecibidoCentavos: cent(195_000)})
		if e.contar("SELECT count(*) FROM pago") != 2 || e.contar("SELECT count(*) FROM pago WHERE medio = 'QR' AND id_externo = 'mp:PAY1'") != 1 ||
			e.contar("SELECT count(*) FROM outbox") != 1 {
			t.Fatal("tienen que ser 2 PAGO (QR + Efectivo) y 1 evento; el tramo vencido no cuenta")
		}
	})
}

// RN-04, RN-08, RF-53, CP-22 @PC-2 HU-16 "Dos tarjetas manuales con recargo distinto": hallazgo 1 de la
// ronda 1 de T-PC2-07. Cada PAGO lleva su base y su propio recargo; el AJUSTE suma los dos y los PAGO suman el total.
func TestCobroTarjetaManual_DosCuentasRecargoDistinto_Hallazgo1(t *testing.T) {
	tarjeta := func(cuenta int64, monto int64, pb dinero.PuntosBasicos, lote string) dominio.TramoCobro {
		return dominio.TramoCobro{
			Medio: dominio.MedioTarjeta, MontoCentavos: dinero.Centavos(monto), CuentaCobroID: &cuenta,
			MarcaTarjeta: ptrS("Visa"), Cuotas: ptrI(3), RecargoPB: pb, Lote: ptrS(lote), Cupon: ptrS("0042"),
		}
	}
	montoDe := func(e *entornoPagosManual, cuenta int64) int {
		return e.contar("SELECT monto_centavos FROM pago WHERE cuenta_cobro_id = ? AND medio = 'TARJETA'", cuenta)
	}

	t.Run("EnCurso: $5.000 al 3 % + $5.000 al 5 % -> $5.150 + $5.250, AJUSTE $400, total $10.400", func(t *testing.T) {
		e := nuevoEntornoPagosManual(t, pagosmanual.NuevaTerminal())
		cuentaA := e.cuenta("Posnet A", false, false, true)
		cuentaB := e.cuenta("Posnet B", false, false, true)
		e.prepararProducto("Queso horma", 1_000_000, "7795000000100")
		v := e.escanear("7795000000100", 1)

		res, err := e.pos.CobrarTicket(conCaja(t), servicio.CobrarPedido{Tramos: []dominio.TramoCobro{
			tarjeta(cuentaA, 500_000, 300, "1"), tarjeta(cuentaB, 500_000, 500, "2")}})
		if err != nil {
			t.Fatalf("CobrarTicket: %v", err)
		}
		if res.RecargoTarjetaCentavos != 40_000 || res.Venta.TotalFinalCentavos != 1_040_000 || res.Venta.AjustesCentavos != 40_000 {
			t.Fatalf("recargo=%d total=%d ajustes=%d; quiero 40000, 1040000, 40000",
				res.RecargoTarjetaCentavos, res.Venta.TotalFinalCentavos, res.Venta.AjustesCentavos)
		}
		if a, b := montoDe(e, cuentaA), montoDe(e, cuentaB); a != 515_000 || b != 525_000 {
			t.Fatalf("PAGO A=%d B=%d; quiero 515000 y 525000", a, b)
		}
		if s := e.contar("SELECT sum(monto_centavos) FROM pago WHERE venta_id = ?", v.ID); s != 1_040_000 {
			t.Fatalf("SUM(pagos) = %d; quiero 1040000", s)
		}
		if n := e.contar("SELECT sum(importe_centavos) FROM item_venta WHERE venta_id = ? AND tipo = 'AJUSTE'", v.ID); n != 40_000 {
			t.Fatalf("suma AJUSTE = %d; quiero 40000", n)
		}
		if e.contar("SELECT count(*) FROM pago") != 2 || e.contar("SELECT count(*) FROM outbox WHERE evento = 'VentaConfirmada'") != 1 {
			t.Fatal("quiero 2 PAGO y 1 VentaConfirmada")
		}
	})

	t.Run("EsperandoPago con QR Aprobado $1.950 + dos tarjetas $1.500 al 3 % y $1.500 al 5 %", func(t *testing.T) {
		q := nuevoEntornoQR(t)
		q.pagos.ConTerminal(pagosmanual.NuevaTerminal())
		ctx, pinD := conCaja(t), registro.Secreto(pinDuenoPrueba)
		nueva := func(nombre string) int64 {
			c, err := q.pagos.CrearCuenta(ctx, pagosdominio.DatosCuentaCobro{CUIT: "20123456786", Tipo: pagosdominio.TipoCuentaManual,
				Nombre: nombre, AdmiteTarjeta: true}, pinD)
			if err != nil {
				t.Fatal(err)
			}
			return c.ID
		}
		cuentaA, cuentaB := nueva("Posnet A"), nueva("Posnet B")
		v := q.escanear("7791111111111", 1) // $4.950
		q.iniciarQR(q.cuenta, 195_000)
		q.aprobarTramo("PAY1")
		q.quieroEstados(v.ID, "EsperandoPago/Aprobado")

		res, err := q.pos.CobrarTicket(ctx, servicio.CobrarPedido{Tramos: []dominio.TramoCobro{
			tarjeta(cuentaA, 150_000, 300, "1"), tarjeta(cuentaB, 150_000, 500, "2")}})
		if err != nil {
			t.Fatalf("CobrarTicket por el restante: %v", err)
		}
		// 3 % de $1.500 = $45; 5 % de $1.500 = $75.
		if res.RecargoTarjetaCentavos != 12_000 || res.Venta.TotalFinalCentavos != 507_000 {
			t.Fatalf("recargo=%d total=%d; quiero 12000 y 507000", res.RecargoTarjetaCentavos, res.Venta.TotalFinalCentavos)
		}
		if a, b := q.contar("SELECT monto_centavos FROM pago WHERE cuenta_cobro_id = ?", cuentaA),
			q.contar("SELECT monto_centavos FROM pago WHERE cuenta_cobro_id = ?", cuentaB); a != 154_500 || b != 157_500 {
			t.Fatalf("PAGO A=%d B=%d; quiero 154500 y 157500", a, b)
		}
		if s := q.contar("SELECT sum(monto_centavos) FROM pago WHERE venta_id = ?", v.ID); s != 507_000 {
			t.Fatalf("SUM(pagos) = %d; quiero 507000", s)
		}
		if n := q.contar("SELECT sum(importe_centavos) FROM item_venta WHERE venta_id = ? AND tipo = 'AJUSTE'", v.ID); n != 12_000 {
			t.Fatalf("suma AJUSTE = %d; quiero 12000", n)
		}
		if q.contar("SELECT count(*) FROM pago") != 3 || q.contar("SELECT count(*) FROM outbox WHERE evento = 'VentaConfirmada'") != 1 {
			t.Fatal("quiero 3 PAGO y 1 VentaConfirmada")
		}
	})
}

func (p *pinConHookModificacion) DuenoVerificado(context.Context) bool { return false }

// M6 (simulación 2026-12-29): el cobro dice qué total se veía. Si el ticket cambió en otra pestaña, no cobra y avisa con
// ticket_modificado, para que la pantalla lo relea; con el total nuevo, cobra.
func TestCobrarTicket_ElTotalQueSeVeia_M6(t *testing.T) {
	e := nuevoEntornoCobro(t, conModoImpresion("preguntar", "no_imprimir"))
	e.prepararProducto("Aceite", 495_000, "7791111111111")
	v := e.escanear("7791111111111", 1)
	e.escanear("7791111111111", 1) // la otra pestaña
	cobrar := func(visto, monto dinero.Centavos) error {
		_, err := e.pos.CobrarTicket(conCaja(t), servicio.CobrarPedido{VentaID: &v.ID, TotalVisto: &visto,
			Tramos: []dominio.TramoCobro{{Medio: dominio.MedioEfectivo, MontoCentavos: monto, EfectivoRecibidoCentavos: &monto}}})
		return err
	}
	if err := cobrar(495_000, 495_000); !errors.Is(err, dominio.ErrTicketModificado) {
		t.Fatalf("con el total viejo = %v; quiero ErrTicketModificado", err)
	}
	// Con el total bien visto, una suma mal hecha sigue siendo un dato inválido.
	if err := cobrar(990_000, 495_000); err == nil || errors.Is(err, dominio.ErrTicketModificado) {
		t.Fatalf("suma mal hecha = %v; quiero datos_invalidos", err)
	}
	if n := e.contar("SELECT count(*) FROM pago"); n != 0 {
		t.Fatalf("pagos = %d; quiero 0", n)
	}
	if err := cobrar(990_000, 990_000); err != nil {
		t.Fatalf("con el total nuevo: %v", err)
	}
}

// RN-22 (auditoría 2026-12-26, N-31): el pedido de cobro dice de qué venta es. Si llega demorado y en la caja ya hay
// otro ticket, aunque sea del mismo total, no cobra nada. Sin el dato (clientes viejos) sigue cobrando el ticket abierto.
func TestCobrarTicket_PedidoDeOtraVenta_N31(t *testing.T) {
	e := nuevoEntornoCobro(t, conModoImpresion("preguntar", "no_imprimir"))
	e.prepararProducto("Aceite", 495_000, "7791111111111")
	efectivo := func(ventaID *int64) (servicio.ResultadoCobro, error) {
		return e.pos.CobrarTicket(conCaja(t), servicio.CobrarPedido{
			VentaID: ventaID,
			Tramos:  []dominio.TramoCobro{{Medio: dominio.MedioEfectivo, MontoCentavos: 495_000, EfectivoRecibidoCentavos: cent(500_000)}},
		})
	}
	primera := e.escanear("7791111111111", 1)
	if res, err := efectivo(&primera.ID); err != nil || res.Venta.ID != primera.ID {
		t.Fatalf("cobro de la primera con su id: %+v, %v", res.Venta, err)
	}

	// Otro ticket del mismo total. Llega un pedido que era de la primera.
	segunda := e.escanear("7791111111111", 1)
	if segunda.ID == primera.ID {
		t.Fatal("la segunda venta tenía que ser otra")
	}
	if _, err := efectivo(&primera.ID); !errors.Is(err, dominio.ErrTicketModificado) {
		t.Fatalf("pedido de la venta anterior = %v; quiero ErrTicketModificado", err)
	}
	if n := e.contar("SELECT count(*) FROM pago WHERE venta_id = ?", segunda.ID); n != 0 {
		t.Fatalf("pagos de la segunda = %d; quiero 0", n)
	}
	enCurso, err := e.pos.TicketEnCurso(conCaja(t))
	if err != nil || enCurso == nil || enCurso.ID != segunda.ID {
		t.Fatalf("ticket en curso = %+v, %v; quiero la segunda sin cobrar", enCurso, err)
	}
	if res, err := efectivo(nil); err != nil || res.Venta.ID != segunda.ID {
		t.Fatalf("sin id cobra el ticket abierto: %+v, %v", res.Venta, err)
	}
}
