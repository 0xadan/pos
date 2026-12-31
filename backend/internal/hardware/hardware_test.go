// CP-04 @PC-1 HU-04 "Venta en efectivo offline sin imprimir", RF-04 RF-39
// RF-47 RNF-08 (T-PC1-17): flujo de punta a punta con la base real, el
// servicio pos real, el outbox real (repartidor + manejadores de hardware) y
// la FakeImpresora. Lo que llega a la impresora se compara byte por byte con
// los golden de testdata/escpos (los mismos de hardware/dominio). Sin red.
//
// Contrato que asumen estas pruebas:
//
//	backend/internal/hardware/adaptadores/pos:
//		func NuevaFuente(svc *posservicio.Servicio) *Fuente // implementa hwservicio.FuenteTicket
//		(medios: EFECTIVO → "Efectivo", FIADO → "Fiado"; recibido = monto + vuelto)
//	backend/internal/hardware: Nuevo y Registrar (ver hardware/servicio/manejadores_test.go)
//	backend/internal/pos/servicio: NuevoRepartidor, eventos, ReimprimirUltimo y DatosTicket
package hardware_test

import (
	"bytes"
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	catsqlite "pos/backend/internal/catalogo/adaptadores/sqlite"
	catdominio "pos/backend/internal/catalogo/dominio"
	catservicio "pos/backend/internal/catalogo/servicio"
	contsqlite "pos/backend/internal/contabilidad/adaptadores/sqlite"
	contdominio "pos/backend/internal/contabilidad/dominio"
	contservicio "pos/backend/internal/contabilidad/servicio"
	"pos/backend/internal/hardware"
	hwcont "pos/backend/internal/hardware/adaptadores/contabilidad"
	"pos/backend/internal/hardware/adaptadores/falso"
	hwpos "pos/backend/internal/hardware/adaptadores/pos"
	hwdominio "pos/backend/internal/hardware/dominio"
	hwservicio "pos/backend/internal/hardware/servicio"
	poscat "pos/backend/internal/pos/adaptadores/catalogo"
	poscont "pos/backend/internal/pos/adaptadores/contabilidad"
	possqlite "pos/backend/internal/pos/adaptadores/sqlite"
	posusuarios "pos/backend/internal/pos/adaptadores/usuarios"
	posdominio "pos/backend/internal/pos/dominio"
	posservicio "pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/db/dbtest"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/flags"
	"pos/backend/internal/shared/outbox"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/usuarios"
)

var (
	// 14:30 en Buenos Aires, como en los golden.
	confirmada = time.Date(2026, 12, 5, 17, 30, 0, 0, time.UTC)
	cajaPC     = sesion.Dispositivo{ID: 1, Nombre: "Caja PC", Tipo: "CAJA"}
	comercio   = hwdominio.Comercio{
		NombreFantasia: "Almacén La Esquina",
		Direccion:      "Av. Siempre Viva 742",
		Telefono:       "11 4444-5555",
	}
)

func golden(t *testing.T, nombre string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "escpos", nombre+".bin"))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

type avisadorFalso struct {
	mu     sync.Mutex
	avisos []hwservicio.Aviso
}

func (a *avisadorFalso) Avisar(av hwservicio.Aviso) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.avisos = append(a.avisos, av)
}

type flujo struct {
	t      *testing.T
	base   *db.Base
	reloj  *reloj.Falso
	cat    *catservicio.Servicio
	cont   *contservicio.Servicio
	pos    *posservicio.Servicio
	outbox *outbox.Outbox
	imp    *falso.Impresora
	avisos *avisadorFalso
}

func nuevoFlujo(t *testing.T) *flujo {
	t.Helper()
	b, err := dbtest.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	var logBuf bytes.Buffer
	logger, err := registro.Nuevo(&logBuf, "json", slog.LevelDebug)
	if err != nil {
		t.Fatal(err)
	}
	f := &flujo{t: t, base: b, reloj: reloj.NuevoFalso(confirmada), imp: falso.NuevaImpresora(""), avisos: &avisadorFalso{}}

	acciones := append(append(append(catservicio.Acciones(), contservicio.Acciones()...), posservicio.Acciones()...), usuarios.Acciones()...)
	aud := auditoria.NuevoServicio(f.reloj, b, acciones...)
	hash := usuarios.NuevoHasheador(cifrado.ClaveAleatoria(), cifrado.ParametrosArgon2{MemoriaKiB: 64, Pasadas: 1, Hilos: 1})
	usu := usuarios.NuevoServicio(b, f.reloj, hash, aud)
	if _, _, err := usu.AsegurarDueno(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := usu.FijarPINDueno(t.Context(), registro.Secreto("7391"), cajaPC.ID); err != nil {
		t.Fatal(err)
	}
	f.cat = catservicio.Nuevo(b, catsqlite.NuevoRepositorio(b), f.reloj, aud)
	f.cont, err = contservicio.Nuevo(b, contsqlite.NuevoRepositorio(b), contsqlite.NuevoVentas(), f.reloj, aud, flags.MasUsados{Cantidad: 16, Dias: 7})
	if err != nil {
		t.Fatal(err)
	}
	tu, err := f.cont.AbrirTurno(f.ctx(), 2_000_000)
	if err != nil {
		t.Fatal(err)
	}
	// Ventas anteriores: la próxima es la Nº 123, como en el golden.
	if _, err := b.Escritor().ExecContext(t.Context(), `INSERT INTO venta (numero_ticket, turno_id, usuario_id,
		dispositivo_id, fecha_hora, estado, motivo_cancelacion, created_at)
		VALUES (122, ?, (SELECT id FROM usuario WHERE rol = 'DUENO'), ?, ?, 'Cancelada', 'prueba', ?)`,
		tu.ID, cajaPC.ID, db.Fecha(confirmada.Add(-time.Hour)), db.Fecha(confirmada.Add(-time.Hour))); err != nil {
		t.Fatal(err)
	}

	f.outbox = outbox.Nuevo(b, f.reloj, logger)
	contAdapt := poscont.Nuevo(f.cont)
	f.pos = posservicio.NuevoCompleto(b, possqlite.NuevoRepositorio(b), contAdapt, poscat.Nuevo(f.cat), contAdapt,
		contAdapt, posusuarios.Nuevo(usu), f.outbox, f.reloj, aud, true, true, "preguntar", "no_imprimir")

	f.outbox.Registrar(posservicio.EventoVentaConfirmada, posservicio.NuevoRepartidor(f.outbox, f.reloj, logger), outbox.Politica{})
	// T-PC1-18: contabilidad publica en el mismo outbox y hardware lee la caja.
	f.cont.ConOutbox(f.outbox)
	mod, err := hardware.Nuevo(hwservicio.Dependencias{
		Impresora:  f.imp,
		Fuente:     hwpos.NuevaFuente(f.pos),
		FuenteCaja: hwcont.NuevaFuente(f.cont),
		Avisador:   f.avisos,
		Comercio:   comercio,
		Config:     hwdominio.ConfigImpresoraPorDefecto(),
		Reloj:      f.reloj,
		Log:        logger,
	})
	if err != nil {
		t.Fatal(err)
	}
	mod.Registrar(f.outbox)
	return f
}

func (f *flujo) ctx() context.Context { return sesion.ConDispositivo(f.t.Context(), cajaPC) }

func (f *flujo) producto(nombre string, precio int64, cod string) {
	f.t.Helper()
	pv := dinero.Centavos(precio)
	var catID int64
	if err := f.base.Lector().QueryRowContext(f.t.Context(), `SELECT c.id FROM categoria c JOIN rubro r ON r.id = c.rubro_id
		WHERE r.nombre = 'Almacén' AND c.nombre = 'General' AND c.deleted_at IS NULL`).Scan(&catID); err != nil {
		f.t.Fatal(err)
	}
	p, err := f.cat.CrearProducto(f.ctx(), catdominio.DatosProducto{Nombre: nombre, CategoriaID: catID,
		Tipo: catdominio.TipoNormal, CostoCentavos: dinero.Centavos(precio / 2), PrecioVentaCentavos: &pv})
	if err != nil {
		f.t.Fatal(err)
	}
	if _, err := f.cat.AgregarCodigo(f.ctx(), p.ID, cod, catdominio.DatosCodigoBarra{UnidadesPorPack: 1}); err != nil {
		f.t.Fatal(err)
	}
}

func (f *flujo) escanear(cod string, mult int64) {
	f.t.Helper()
	if _, err := f.pos.EscanearCodigo(f.ctx(), posservicio.EscanearPedido{Codigo: cod, Origen: posdominio.OrigenLector, Multiplicador: mult}); err != nil {
		f.t.Fatal(err)
	}
}

// procesarTodo corre el outbox hasta que no quede nada vencido (sin fallas no hace falta adelantar el reloj).
func (f *flujo) procesarTodo() {
	f.t.Helper()
	for range 20 {
		hubo, err := f.outbox.ProcesarUno(f.t.Context())
		if err != nil {
			f.t.Fatal(err)
		}
		if !hubo {
			return
		}
	}
	f.t.Fatal("el outbox no se vació en 20 pasadas")
}

func (f *flujo) cp04(imprimir bool) posservicio.ResultadoCobro {
	f.t.Helper()
	f.producto("Leche La Serenísima 1 L", 100_000, "7790742000011")
	f.producto("Galletitas Criollitas", 195_000, "7790040000012")
	f.escanear("7790742000011", 3)
	f.escanear("7790040000012", 1)
	recibido := dinero.Centavos(500_000)
	res, err := f.pos.CobrarTicket(f.ctx(), posservicio.CobrarPedido{
		Tramos:   []posdominio.TramoCobro{{Medio: posdominio.MedioEfectivo, MontoCentavos: 495_000, EfectivoRecibidoCentavos: &recibido}},
		Imprimir: &imprimir,
	})
	if err != nil {
		f.t.Fatal(err)
	}
	if res.Venta.NumeroTicket != 123 {
		f.t.Fatalf("NumeroTicket = %d; quiero 123", res.Venta.NumeroTicket)
	}
	return res
}

func TestEventos_IgualesEnPosYHardware(t *testing.T) {
	// ADR 0018: pos publica y hardware registra los mismos nombres.
	if posservicio.EventoCajonAperturaPedida != hwservicio.EventoCajonAperturaPedida ||
		posservicio.EventoTicketImpresionPedida != hwservicio.EventoTicketImpresionPedida {
		t.Fatal("los nombres de los eventos derivados no coinciden entre pos y hardware")
	}
}

// CP-04 @PC-1 HU-04 RF-04 RF-39 RF-47 RNF-08
func TestFlujo_CP04_Golden(t *testing.T) {
	t.Run("CP-04 con P: primero el pulso y después el ticket, byte por byte", func(t *testing.T) {
		f := nuevoFlujo(t)
		f.cp04(true)
		f.procesarTodo()
		env := f.imp.Envios()
		if len(env) != 2 || !bytes.Equal(env[0], golden(t, "solo-pulso")) || !bytes.Equal(env[1], golden(t, "efectivo-vuelto")) {
			t.Fatalf("envíos = %d; quiero [solo-pulso, efectivo-vuelto] byte por byte", len(env))
		}
		if len(f.avisos.avisos) != 0 {
			t.Fatalf("avisos = %+v; quiero ninguno", f.avisos.avisos)
		}
	})

	t.Run("HU-04 sin imprimir (offline): solo abre el cajón", func(t *testing.T) {
		f := nuevoFlujo(t)
		f.cp04(false)
		f.procesarTodo()
		env := f.imp.Envios()
		if len(env) != 1 || !bytes.Equal(env[0], golden(t, "solo-pulso")) {
			t.Fatalf("envíos = %q; quiero solo el pulso", env)
		}
	})

	t.Run("RF-47 P reimprime con la línea REIMPRESIÓN y sin pulso", func(t *testing.T) {
		f := nuevoFlujo(t)
		f.cp04(false)
		f.procesarTodo()
		for range 2 { // el primer pedido es el original; el segundo, la reimpresión
			f.reloj.Avanzar(5 * time.Minute)
			if _, err := f.pos.ReimprimirUltimo(f.ctx()); err != nil {
				t.Fatal(err)
			}
			f.procesarTodo()
		}
		env := f.imp.Envios()
		if len(env) != 3 || !bytes.Equal(env[1], golden(t, "efectivo-vuelto")) || !bytes.Equal(env[2], golden(t, "reimpresion")) {
			t.Fatalf("envíos = %d; quiero [solo-pulso, efectivo-vuelto, reimpresion]", len(env))
		}
	})

	t.Run("mixto efectivo + fiado: pulso y ticket con Fiado, cliente y saldo", func(t *testing.T) {
		f := nuevoFlujo(t)
		cli, err := f.cont.CrearCliente(f.ctx(), contdominio.DatosCliente{Nombre: "Juan Pérez", LimiteCentavos: 2_000_000})
		if err != nil {
			t.Fatal(err)
		}
		f.producto("Aceite Natura 1,5 L", 450_000, "7790060000016")
		f.escanear("7790060000016", 1)
		if _, err := f.pos.AsignarCliente(f.ctx(), &cli.ID); err != nil {
			t.Fatal(err)
		}
		recibido := dinero.Centavos(300_000)
		imprimir := true
		if _, err := f.pos.CobrarTicket(f.ctx(), posservicio.CobrarPedido{
			Tramos: []posdominio.TramoCobro{
				{Medio: posdominio.MedioEfectivo, MontoCentavos: 300_000, EfectivoRecibidoCentavos: &recibido},
				{Medio: posdominio.MedioFiado, MontoCentavos: 150_000},
			},
			Imprimir: &imprimir,
		}); err != nil {
			t.Fatal(err)
		}
		f.procesarTodo()
		env := f.imp.Envios()
		if len(env) != 2 || !bytes.Equal(env[0], golden(t, "solo-pulso")) {
			t.Fatalf("envíos = %d; quiero pulso y ticket", len(env))
		}
		for _, linea := range []string{"Efectivo", "Fiado", "Cliente: Juan Pérez", "Saldo", "$1.500,00", "Documento no válido como factura"} {
			if !bytes.Contains(env[1], hwdominio.CodificarPC858(linea)) {
				t.Errorf("el ticket no tiene %q", linea)
			}
		}
	})
}
