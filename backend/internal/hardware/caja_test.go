// T-PC1-18 tanda 2 (ADR 0019, propuesta 0009, 11.1, propuesta 0010, RF-50,
// RF-69, RF-20, RN-13, RNF-08): pos, contabilidad y hardware usan los mismos
// nombres de eventos; un retiro (R) con el servicio real de contabilidad, el
// outbox real, la fuente de caja real y la FakeImpresora deja el pulso y
// después el ticket interno; el Z deja el cierre sin pulso. Sin red.
//
// Contrato que asumen estas pruebas: ver
// contabilidad/servicio/caja_ayudas_test.go, hardware/servicio/manejadores_caja_test.go y
//
//	backend/internal/hardware/adaptadores/contabilidad:
//		func NuevaFuente(svc *contservicio.Servicio) *Fuente // implementa hwservicio.FuenteCaja
package hardware_test

import (
	"bytes"
	"testing"
	"time"

	contdominio "pos/backend/internal/contabilidad/dominio"
	contservicio "pos/backend/internal/contabilidad/servicio"
	hwdominio "pos/backend/internal/hardware/dominio"
	hwservicio "pos/backend/internal/hardware/servicio"
	posservicio "pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// ADR 0019: el pulso que publica contabilidad lo atiende el mismo manejador
// que el de pos; CajaImpresionPedida, el manejador de caja.
func TestEventos_NombresCoinciden_PosContabilidadHardware(t *testing.T) {
	cont, pos, hw := contservicio.EventoCajonAperturaPedida, posservicio.EventoCajonAperturaPedida, hwservicio.EventoCajonAperturaPedida
	if cont != pos || pos != hw {
		t.Fatalf("CajonAperturaPedida difiere: contabilidad %q, pos %q, hardware %q", cont, pos, hw)
	}
	if contservicio.EventoCajaImpresionPedida != hwservicio.EventoCajaImpresionPedida {
		t.Fatal("CajaImpresionPedida difiere entre contabilidad y hardware")
	}
	if contservicio.VentanaCajon != posservicio.VentanaCajon || contservicio.VentanaImpresion != posservicio.VentanaTicket {
		t.Fatal("las ventanas de contabilidad no son las de ADR 0018")
	}
}

// Propuesta 0009 11.1 RF-50 @PC-1 HU-06 (parcial): R $50.000 → pulso y
// ticket interno, en ese orden, con los datos reales del movimiento.
func TestFlujo_Retiro_PulsoYTicketInterno(t *testing.T) {
	f := nuevoFlujo(t)
	f.reloj.Avanzar(time.Minute)
	concepto := "Depósito en el banco"
	m, err := f.cont.RegistrarMovimiento(f.ctx(), contdominio.PedidoMovimiento{
		Tipo: contdominio.MovCajaRetiro, MontoCentavos: dinero.Centavos(5_000_000), Concepto: &concepto})
	if err != nil {
		t.Fatalf("RegistrarMovimiento: %v", err)
	}
	f.procesarTodo()

	pulso, err := hwdominio.PulsoCajon(hwdominio.ConfigImpresoraPorDefecto().CajonPin)
	if err != nil {
		t.Fatal(err)
	}
	quiero, err := hwdominio.ImpresoMovimiento(hwdominio.DatosMovimiento{
		Comercio: comercio, Tipo: "RETIRO", MontoCentavos: 5_000_000, Concepto: concepto,
		Operador: "Dueño", FechaHora: m.FechaHora,
	}, hwdominio.ConfigImpresoraPorDefecto().Columnas)
	if err != nil {
		t.Fatal(err)
	}
	env := f.imp.Envios()
	if len(env) != 2 || !bytes.Equal(env[0], pulso) || !bytes.Equal(env[1], quiero) {
		t.Fatalf("envíos = %d; quiero el pulso y después el ticket interno del retiro", len(env))
	}
	if len(f.avisos.avisos) != 0 {
		t.Fatalf("avisos = %+v", f.avisos.avisos)
	}
}

// RF-20 propuesta 0010 CP-45: el Z imprime el cierre (sin pulso) con los
// importes congelados; F6 lo reimprime con "REIMPRESIÓN".
func TestFlujo_CierreZ_YReimpresion(t *testing.T) {
	f := nuevoFlujo(t)
	f.reloj.Avanzar(time.Minute)
	turno, err := f.cont.TurnoAbierto(t.Context())
	if err != nil || turno == nil {
		t.Fatalf("turno = %v, %v", turno, err)
	}
	res, err := f.cont.CerrarZ(f.ctx(), dinero.Centavos(1_990_000), dinero.Centavos(2_000_000))
	if err != nil {
		t.Fatalf("CerrarZ: %v", err)
	}
	f.procesarTodo()
	env := f.imp.Envios()
	if len(env) != 1 {
		t.Fatalf("envíos = %d; quiero solo el Z", len(env))
	}
	if bytes.Contains(env[0], []byte{0x1b, 'p'}) {
		t.Fatal("el Z abrió el cajón")
	}
	quiero, err := hwdominio.ImpresoCierre(hwdominio.DatosCierre{
		Comercio: comercio, Tipo: hwdominio.CierreZ, TurnoID: turno.ID, Apertura: turno.Apertura, Hasta: res.Cierre,
		Operador: "Dueño", FondoFijoCentavos: 2_000_000, EsperadoCentavos: 2_000_000, ContadoCentavos: 1_990_000,
		DiferenciaCentavos: -10_000,
	}, hwdominio.ConfigImpresoraPorDefecto().Columnas)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(env[0], quiero) {
		t.Fatalf("Z impreso distinto del esperado:\n%q\nquiero\n%q", env[0], quiero)
	}

	f.reloj.Avanzar(time.Hour)
	if err := f.cont.ReimprimirCierre(f.ctx(), turno.ID); err != nil {
		t.Fatalf("ReimprimirCierre: %v", err)
	}
	f.procesarTodo()
	env = f.imp.Envios()
	if len(env) != 2 || !bytes.Contains(env[1], []byte("REIMPRESI\xe0N")) {
		t.Fatalf("envíos = %d; quiero la reimpresión con REIMPRESIÓN (PC858)", len(env))
	}
}

// RF-39, RF-21: un cobro de cuenta en efectivo manda el pulso a la impresora aunque no se imprima el comprobante.
func TestFlujo_CobroDeCuentaEnEfectivo_AbreElCajon(t *testing.T) {
	f := nuevoFlujo(t)
	cli, err := f.cont.CrearCliente(f.ctx(), contdominio.DatosCliente{Nombre: "Juan Pérez", LimiteCentavos: 1_000_000})
	if err != nil {
		t.Fatal(err)
	}
	fecha := db.Fecha(f.reloj.Ahora())
	if _, err := f.base.Escritor().ExecContext(t.Context(), `INSERT INTO movimiento_cc (cliente_id, turno_id, usuario_id, tipo,
		monto_centavos, facturado, fecha_hora, created_at) VALUES (?, (SELECT id FROM caja_turno WHERE estado = 'ABIERTO'),
		(SELECT id FROM usuario WHERE rol = 'DUENO'), 'CARGO', 500000, 0, ?, ?)`, cli.ID, fecha, fecha); err != nil {
		t.Fatal(err)
	}
	if _, err := f.cont.CobrarCuentaCorriente(f.ctx(), cli.ID, contdominio.PedidoCobroCC{MontoCentavos: 500_000}); err != nil {
		t.Fatalf("CobrarCuentaCorriente: %v", err)
	}
	f.procesarTodo()
	pulso, err := hwdominio.PulsoCajon(hwdominio.ConfigImpresoraPorDefecto().CajonPin)
	if err != nil {
		t.Fatal(err)
	}
	if env := f.imp.Envios(); len(env) != 1 || !bytes.Equal(env[0], pulso) {
		t.Fatalf("envíos = %q; quiero solo el pulso", env)
	}
}
