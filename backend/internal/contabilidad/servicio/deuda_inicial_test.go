// RF-21 RF-86 RN-01 RN-21 CP-81 @PC-4 HU-07 (T-NUE-122, ADR 0120): corregir la deuda inicial agrega un AJUSTE por la
// diferencia, sin caja ni factura. Importes en centavos ($5.000 = 500.000).
package servicio_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"pos/backend/internal/contabilidad/adaptadores/sqlite"
	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/contabilidad/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/usuarios"
)

const motivoCuaderno = "Error al pasar el cuaderno"

func correccion(anterior, nueva int64, clave string) dominio.PedidoCorreccionDeuda {
	return dominio.PedidoCorreccionDeuda{CambioDeudaInicial: dominio.CambioDeudaInicial{
		AnteriorCentavos: dineroDe(anterior), NuevaCentavos: dineroDe(nueva)}, Motivo: motivoCuaderno, ClaveSolicitud: clave, PIN: "1234"}
}

// conInicial arma un cliente con esa deuda inicial (0 = se creó sin deuda) y el PIN del Dueño «1234».
func conInicial(t *testing.T, inicial int64) *ccDigital {
	t.Helper()
	e := nuevoCCDigital(t)
	e.svc.ConPIN(pinFijo{e.dueno})
	if inicial > 0 {
		cli, err := e.svc.CrearCliente(conCaja(t), dominio.DatosCliente{Nombre: "Juan", SaldoInicialCentavos: dineroDe(inicial)})
		if err != nil {
			t.Fatal(err)
		}
		e.cliente = cli.ID
	}
	return e
}

func (e *ccDigital) corregir(anterior, nueva int64) dominio.ResultadoCorreccionDeuda {
	e.t.Helper()
	e.avanzar()
	r, err := e.svc.CorregirDeudaInicial(conCaja(e.t), e.cliente, correccion(anterior, nueva, e.reloj.Ahora().Format(time.RFC3339Nano)))
	if err != nil {
		e.t.Fatalf("corregir de %d a %d: %v", anterior, nueva, err)
	}
	return r
}

func (e *ccDigital) inicial() int64 {
	e.t.Helper()
	return int64(e.contar(`SELECT id FROM movimiento_cc WHERE cliente_id = ? AND tipo = 'SALDO_INICIAL'`, e.cliente))
}

// cierran comprueba que el saldo, el saldo corrido y la antigüedad digan lo mismo.
func (e *ccDigital) cierran(saldo int64) dominio.Cliente {
	e.t.Helper()
	cli, movs, err := e.svc.MovimientosCliente(conCaja(e.t), e.cliente)
	if err != nil {
		e.t.Fatal(err)
	}
	if int64(cli.SaldoCentavos) != saldo || int64(movs[0].SaldoDespuesCentavos) != saldo {
		e.t.Errorf("saldo = %d (corrido %d); quiero %d", cli.SaldoCentavos, movs[0].SaldoDespuesCentavos, saldo)
	}
	a := cli.Antiguedad
	if got := int64(a.Tramo0a30Centavos + a.Tramo31a60Centavos + a.TramoMas60Centavos); got != max(saldo, 0) {
		e.t.Errorf("antigüedad = %d; quiero %d", got, max(saldo, 0))
	}
	return cli
}

type errorCod string

func quiereCodigo(t *testing.T, que string, err error, cod errorCod) {
	t.Helper()
	if e, ok := errors.AsType[*dominio.Error](err); !ok || e.Codigo != string(cod) {
		t.Errorf("%s = %v; quiero %s", que, err, cod)
	}
}

// HU-07 «Corregir una deuda inicial mal cargada»: dos movimientos, sin caja, sin factura y con auditoría.
func TestCorregirDeudaInicial_MalCargada(t *testing.T) {
	e := conInicial(t, 5_000_000)
	esperado, eventos := e.esperado(), e.contar(`SELECT count(*) FROM outbox`)
	r := e.corregir(5_000_000, 500_000)
	if r.Repetida || r.SaldoAnteriorCentavos != 5_000_000 || r.SaldoActualCentavos != 500_000 || r.Cliente.DeudaInicialCentavos != 500_000 ||
		r.Movimiento.Tipo != dominio.MovAjuste || r.Movimiento.MontoCentavos != -4_500_000 || r.Movimiento.TurnoID != nil {
		t.Errorf("resultado = %+v", r)
	}
	if cli := e.cierran(500_000); cli.DeudaInicialCentavos != 500_000 || cli.DeudaInicialPagadaCentavos != 0 {
		t.Errorf("deuda inicial = %d, pagada %d; quiero 500000 y 0", cli.DeudaInicialCentavos, cli.DeudaInicialPagadaCentavos)
	}
	_, movs, _ := e.svc.MovimientosCliente(conCaja(t), e.cliente)
	if len(movs) != 2 || movs[1].Correccion != nil || movs[0].Correccion == nil || movs[0].Correccion.AnteriorCentavos != 5_000_000 ||
		movs[0].Correccion.NuevaCentavos != 500_000 || movs[0].Nota == nil || *movs[0].Nota != motivoCuaderno {
		t.Errorf("movimientos = %+v", movs)
	}
	exigirImputaciones(t, e.imputaciones(), []imput{{r.Movimiento.ID, e.inicial(), 4_500_000, false}})
	if got := e.esperado(); got != esperado {
		t.Errorf("efectivo esperado = %d; quiero %d", got, esperado)
	}
	if n := e.contar(`SELECT count(*) FROM outbox`); n != eventos {
		t.Errorf("la corrección publicó %d eventos", n-eventos)
	}
	if n := e.contar(`SELECT count(*) FROM pago WHERE movimiento_cc_id IS NOT NULL`); n != 0 {
		t.Errorf("la corrección creó %d pagos", n)
	}
	a := e.auditorias(servicio.AccionDeudaInicialCorregida)
	if len(a) != 1 || !mismoJSONParcial(a[0].Detalle, "anterior_centavos", 5_000_000) || !mismoJSONParcial(a[0].Detalle, "nuevo_centavos", 500_000) ||
		!mismoJSONParcial(a[0].Detalle, "cliente_id", e.cliente) {
		t.Errorf("auditoría = %+v", a)
	}
}

// HU-07 «Cargar la deuda vieja de un cliente que ya existe»: pagando todo por transferencia se factura solo la compra.
func TestCorregirDeudaInicial_ClienteCreadoSinDeuda(t *testing.T) {
	e := conInicial(t, 0)
	compra := e.cargo(300_000, false, time.Second)
	r := e.corregir(0, 800_000)
	e.cierran(1_100_000)
	e.avanzar()
	c := e.cobrar(e.qr(1_100_000))
	if c.FacturableCentavos != 300_000 || !e.facturado(compra) {
		t.Errorf("facturable = %d, compra facturada %v; quiero 300000 y true", c.FacturableCentavos, e.facturado(compra))
	}
	exigirImputaciones(t, e.imputaciones(), []imput{{c.Movimiento.ID, compra, 300_000, true}, {c.Movimiento.ID, r.Movimiento.ID, 800_000, false}})
	e.cierran(0)
}

// CP-81: el ajuste baja solo la deuda inicial aunque la compra sea más vieja, y la compra sigue entera para facturar.
// RF-86: la compra de hace 70 días también sigue entera en la antigüedad, vencida.
func TestCorregirDeudaInicial_CP81(t *testing.T) {
	e := conInicial(t, 5_000_000)
	compra := e.cargo(300_000, false, -70*24*time.Hour)
	r := e.corregir(5_000_000, 500_000)
	exigirTramos(t, e.cierran(800_000).Antiguedad, 500_000, 0, 300_000, 300_000, 70)
	exigirImputaciones(t, e.imputaciones(), []imput{{r.Movimiento.ID, e.inicial(), 4_500_000, false}})
	e.avanzar()
	if c := e.cobrar(e.qr(800_000)); c.FacturableCentavos != 300_000 || !e.facturado(compra) {
		t.Errorf("facturable = %d; quiero 300000", c.FacturableCentavos)
	}
}

// A $0 y sin compras el cliente se puede dar de baja; de baja no se corrige.
func TestCorregirDeudaInicial_ACeroYBaja(t *testing.T) {
	e := conInicial(t, 5_000_000)
	e.corregir(5_000_000, 0)
	if err := e.svc.DarDeBajaCliente(conCaja(t), e.cliente); err != nil {
		t.Fatalf("baja con la deuda en $0: %v", err)
	}
	_, err := e.svc.CorregirDeudaInicial(conCaja(t), e.cliente, correccion(0, 100_000, "baja"))
	if !errors.Is(err, dominio.ErrClienteInactivo) {
		t.Errorf("cliente de baja = %v", err)
	}
}

// Ya había pagado más que la deuda corregida: el resto queda a favor y sigue FIFO, sin facturar.
func TestCorregirDeudaInicial_YaPagoDeMas(t *testing.T) {
	e := conInicial(t, 5_000_000)
	e.avanzar()
	pago := e.cobrar(e.efectivo(1_000_000, 1_000_000))
	if cli := e.cierran(4_000_000); cli.DeudaInicialPagadaCentavos != 1_000_000 {
		t.Errorf("pagada = %d; quiero 1000000", cli.DeudaInicialPagadaCentavos)
	}
	r := e.corregir(5_000_000, 500_000)
	exigirImputaciones(t, e.imputaciones(), []imput{{pago.Movimiento.ID, e.inicial(), 1_000_000, false}, {r.Movimiento.ID, e.inicial(), 4_000_000, false}})
	if cli := e.cierran(-500_000); cli.DeudaInicialPagadaCentavos != 500_000 {
		t.Errorf("pagada después = %d; quiero 500000", cli.DeudaInicialPagadaCentavos)
	}
	// La compra siguiente usa lo que quedó a favor: solo se factura lo que falta.
	e.cargo(800_000, false, 2*time.Hour)
	e.reloj.Avanzar(3 * time.Hour)
	if c := e.cobrar(e.qr(300_000)); c.FacturableCentavos != 300_000 {
		t.Errorf("facturable = %d; quiero 300000", c.FacturableCentavos)
	}
	e.cierran(0)
}

// Bajar, subir y volver a bajar: cada una parte de la vigente, y lo que quedó a favor cubre primero lo que se agrega.
func TestCorregirDeudaInicial_VariasVeces(t *testing.T) {
	e := conInicial(t, 500_000)
	e.avanzar()
	e.cobrar(e.efectivo(500_000, 500_000))
	baja := e.corregir(500_000, 0)
	e.cierran(-500_000)
	sube := e.corregir(0, 800_000)
	if got := e.sinImputarDe(baja.Movimiento.ID); got != 0 {
		t.Errorf("lo que estaba a favor sin usar = %d; quiero 0", got)
	}
	if cli := e.cierran(300_000); cli.DeudaInicialCentavos != 800_000 || cli.DeudaInicialPagadaCentavos != 500_000 {
		t.Errorf("deuda inicial = %d, pagada %d", cli.DeudaInicialCentavos, cli.DeudaInicialPagadaCentavos)
	}
	otra := e.corregir(800_000, 200_000)
	if got := e.sinImputarDe(otra.Movimiento.ID); got != 300_000 {
		t.Errorf("a favor = %d; quiero 300000", got)
	}
	if n := e.contar(`SELECT COALESCE(SUM(monto_centavos), 0) FROM imputacion_cc WHERE cargo_movimiento_id = ?`, sube.Movimiento.ID); n != 800_000 {
		t.Errorf("imputado a la corrección que subió = %d", n)
	}
	e.cierran(-300_000)
}

// La clave repetida devuelve la primera, aunque la cuenta haya cambiado; con otros datos, 409. Un anterior viejo, 409.
func TestCorregirDeudaInicial_Repetida(t *testing.T) {
	e := conInicial(t, 5_000_000)
	p := correccion(5_000_000, 500_000, "k1")
	primera, err := e.svc.CorregirDeudaInicial(conCaja(t), e.cliente, p)
	if err != nil {
		t.Fatal(err)
	}
	e.avanzar()
	e.cobrar(e.efectivo(100_000, 100_000))
	p.Motivo = "  " + motivoCuaderno + " "
	segunda, err := e.svc.CorregirDeudaInicial(conCaja(t), e.cliente, p)
	if err != nil {
		t.Fatal(err)
	}
	if !segunda.Repetida || segunda.Movimiento.ID != primera.Movimiento.ID || segunda.Movimiento.MontoCentavos != -4_500_000 ||
		!segunda.Movimiento.FechaHora.Equal(primera.Movimiento.FechaHora) || segunda.SaldoAnteriorCentavos != 5_000_000 ||
		segunda.SaldoActualCentavos != 500_000 || segunda.Cliente.SaldoCentavos != 400_000 {
		t.Errorf("repetida = %+v", segunda)
	}
	otra := p
	otra.NuevaCentavos = 400_000
	_, err = e.svc.CorregirDeudaInicial(conCaja(t), e.cliente, otra)
	quiereCodigo(t, "misma clave, otro monto", err, "clave_repetida")
	otra = p
	otra.Motivo = "otro"
	_, err = e.svc.CorregirDeudaInicial(conCaja(t), e.cliente, otra)
	quiereCodigo(t, "misma clave, otro motivo", err, "clave_repetida")
	_, err = e.svc.CorregirDeudaInicial(conCaja(t), e.cliente, correccion(5_000_000, 400_000, "k2"))
	quiereCodigo(t, "anterior viejo", err, "deuda_inicial_cambio")
	if n := e.contar(`SELECT count(*) FROM correccion_deuda_inicial`); n != 1 {
		t.Errorf("correcciones = %d; quiero 1", n)
	}
	if n := len(e.auditorias(servicio.AccionDeudaInicialCorregida)); n != 1 {
		t.Errorf("auditorías = %d; quiero 1", n)
	}
}

// RN-21: el Cajero necesita el PIN del Dueño; sin él, con uno malo, sin motivo o con el mismo monto no se guarda nada.
func TestCorregirDeudaInicial_PIN(t *testing.T) {
	e := conInicial(t, 5_000_000)
	cajero := e.cajero("Caro")
	ctx := operador.Con(conCaja(t), operador.Operador{UsuarioID: cajero, Rol: operador.RolCajero, DispositivoID: e.caja})
	probar := func(ctx context.Context, cambia func(*dominio.PedidoCorreccionDeuda)) error {
		p := correccion(5_000_000, 500_000, "k")
		cambia(&p)
		_, err := e.svc.CorregirDeudaInicial(ctx, e.cliente, p)
		return err
	}
	quiereCodigo(t, "cajero sin PIN", probar(ctx, func(p *dominio.PedidoCorreccionDeuda) { p.PIN = "" }), "pin_requerido")
	quiereCodigo(t, "Dueño sin verificar y sin PIN", probar(conCaja(t), func(p *dominio.PedidoCorreccionDeuda) { p.PIN = "" }), "pin_requerido")
	quiereCodigo(t, "PIN malo", probar(ctx, func(p *dominio.PedidoCorreccionDeuda) { p.PIN = "9999" }), "pin_incorrecto")
	quiereCodigo(t, "sin motivo", probar(ctx, func(p *dominio.PedidoCorreccionDeuda) { p.Motivo = " " }), "datos_invalidos")
	quiereCodigo(t, "mismo monto", probar(ctx, func(p *dominio.PedidoCorreccionDeuda) { p.NuevaCentavos = p.AnteriorCentavos }), "datos_invalidos")
	if n := e.contar(`SELECT count(*) FROM movimiento_cc WHERE tipo = 'AJUSTE'`) + e.contar(`SELECT count(*) FROM correccion_deuda_inicial`) +
		len(e.auditorias(servicio.AccionDeudaInicialCorregida)); n != 0 {
		t.Fatalf("un rechazo dejó %d filas", n)
	}
	if err := probar(ctx, func(*dominio.PedidoCorreccionDeuda) {}); err != nil {
		t.Fatal(err)
	}
	if n := e.contar(`SELECT count(*) FROM correccion_deuda_inicial WHERE usuario_id = ? AND autorizado_por = ?`, cajero, e.dueno); n != 1 {
		t.Error("la corrección no quedó a nombre del Cajero con la autorización del Dueño")
	}
	if n := e.contar(`SELECT count(*) FROM log_auditoria WHERE accion = 'DEUDA_INICIAL_CORREGIDA' AND usuario_id = ? AND autorizado_por = ?`, cajero, e.dueno); n != 1 {
		t.Error("la auditoría no dice quién la hizo y quién la autorizó")
	}
}

type pinVerificado struct{ pinFijo }

func (pinVerificado) Exento(context.Context) bool { return true }

func (pinVerificado) RequierePIN(context.Context, usuarios.Solicitud) (usuarios.Autorizacion, error) {
	return usuarios.Autorizacion{}, errors.New("no se pide el PIN de nuevo")
}

// El Dueño ya verificado no escribe el PIN otra vez.
func TestCorregirDeudaInicial_DuenoVerificado(t *testing.T) {
	e := conInicial(t, 5_000_000)
	e.svc.ConPIN(pinVerificado{pinFijo{e.dueno}})
	p := correccion(5_000_000, 500_000, "k")
	p.PIN = ""
	if _, err := e.svc.CorregirDeudaInicial(conCaja(t), e.cliente, p); err != nil {
		t.Fatal(err)
	}
	if n := e.contar(`SELECT count(*) FROM correccion_deuda_inicial WHERE usuario_id = ?1 AND autorizado_por = ?1`, e.dueno); n != 1 {
		t.Error("la corrección no quedó autorizada por el Dueño")
	}
}

// RF-21: con el fiado apagado se corrige para abajo pero no se carga ni se sube; no hace falta la caja abierta.
func TestCorregirDeudaInicial_FiadoApagadoYSinTurno(t *testing.T) {
	e := conInicial(t, 5_000_000)
	e.cerrar(int64(e.contar(`SELECT id FROM caja_turno WHERE estado = 'ABIERTO'`)))
	var err error
	if e.svc, err = servicio.NuevoConFlags(e.base, sqlite.NuevoRepositorio(e.base), e.ventas, e.reloj,
		auditoria.NuevoServicio(e.reloj, e.base, servicio.Acciones()...), porDefecto, false); err != nil {
		t.Fatal(err)
	}
	e.svc.ConPIN(pinFijo{e.dueno})
	_, err = e.svc.CorregirDeudaInicial(conCaja(t), e.cliente, correccion(5_000_000, 6_000_000, "sube"))
	if !errors.Is(err, dominio.ErrFiadoDeshabilitado) {
		t.Errorf("subir con el fiado apagado = %v", err)
	}
	e.corregir(5_000_000, 500_000)
	e.cierran(500_000)
}
