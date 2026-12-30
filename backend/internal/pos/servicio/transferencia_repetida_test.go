// T-NUE-154, RN-03, RN-12, RN-23, RF-08, RF-77: una sola transferencia no puede dar por pagadas dos ventas del mismo
// monto y cuenta sin que alguien lo decida, ni facturarse dos veces sola. SQLite temporal, Mercado Pago y ARCA falsos.
package servicio_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/sesion"
)

// clavesParecidas exige el aviso y devuelve las claves de los cobros que muestra.
func clavesParecidas(t *testing.T, err error) []string {
	t.Helper()
	r, ok := errors.AsType[*dominio.TransferenciaRepetida](err)
	if !ok || len(r.Parecidas) == 0 {
		t.Fatalf("err = %v; quiero transferencia_repetida con los cobros parecidos", err)
	}
	out := make([]string, 0, len(r.Parecidas))
	for _, p := range r.Parecidas {
		out = append(out, p.Clave)
	}
	return out
}

func (e *entornoNC) aMano() (servicio.ResultadoCobro, error) {
	e.t.Helper()
	e.escanear(codTransf, 1)
	return e.cobrarAMano()
}

// cobrarAMano cobra el ticket que ya está abierto; vistas son los cobros de los que se dijo «es otra».
func (e *entornoNC) cobrarAMano(vistas ...string) (servicio.ResultadoCobro, error) {
	e.t.Helper()
	return e.pos.CobrarTicket(conCaja(e.t), servicio.CobrarPedido{
		Tramos: []dominio.TramoCobro{e.transfManual(totalTransf)}, TransferenciasVistas: vistas})
}

const auditoriasOtra = "SELECT count(*) FROM log_auditoria WHERE accion = 'COBRO_OTRA_TRANSFERENCIA'"

func (e *entornoNC) quieroVentasYFacturas(ventas, facturas int) {
	e.t.Helper()
	e.drenar()
	if n := e.contar("SELECT count(*) FROM venta WHERE estado = 'Confirmada'"); n != ventas {
		e.t.Errorf("ventas confirmadas = %d; quiero %d", n, ventas)
	}
	if n := e.contar("SELECT count(*) FROM comprobante_fiscal WHERE tipo_cbte = 11"); n != facturas {
		e.t.Errorf("facturas = %d; quiero %d", n, facturas)
	}
}

// Acepta: la primera se anotó a mano; la segunda encuentra esa misma transferencia en la espera.
func TestTransferenciaRepetida_AManoYDespuesEspera_TNUE154(t *testing.T) {
	e := nuevoEntornoNC(t, true)
	t0 := e.reloj.Ahora()
	e.mpp.agregar(e.pago(7001, t0, totalTransf))
	if _, err := e.aMano(); err != nil {
		t.Fatal(err)
	}
	e.reloj.Avanzar(time.Minute)
	e.entornoTransf.vender()
	e.reloj.Avanzar(5 * time.Second)
	e.seguir()
	quieroIDs(t, e.actual(), 7001)
	if _, err := e.confirmar(7001); codigoPos(err) != "transferencia_repetida" {
		t.Errorf("confirmar = %v; quiero transferencia_repetida", err)
	}
	e.quieroVentasYFacturas(1, 1)
}

// Acepta: las dos se anotan a mano.
func TestTransferenciaRepetida_LasDosAMano_TNUE154(t *testing.T) {
	e := nuevoEntornoNC(t, true)
	if _, err := e.aMano(); err != nil {
		t.Fatal(err)
	}
	e.reloj.Avanzar(time.Minute)
	if _, err := e.aMano(); codigoPos(err) != "transferencia_repetida" {
		t.Errorf("segunda a mano = %v; quiero transferencia_repetida", err)
	}
	e.quieroVentasYFacturas(1, 1)
}

// Acepta: la primera confirmó la transferencia en la espera; la segunda la anota a mano.
func TestTransferenciaRepetida_EsperaYDespuesAMano_TNUE154(t *testing.T) {
	e := nuevoEntornoNC(t, true)
	e.entornoTransf.vender()
	e.mpp.agregar(e.pago(7002, e.reloj.Ahora(), totalTransf))
	e.reloj.Avanzar(5 * time.Second)
	e.seguir()
	if _, err := e.confirmar(7002); err != nil {
		t.Fatal(err)
	}
	e.reloj.Avanzar(time.Minute)
	_, err := e.aMano()
	if r, ok := errors.AsType[*dominio.TransferenciaRepetida](err); !ok || len(r.Parecidas) != 1 || r.Parecidas[0].AMano {
		t.Errorf("a mano = %v; quiero transferencia_repetida con un cobro que no fue a mano", err)
	}
	e.quieroVentasYFacturas(1, 1)
}

// «Es otra» al cargar a mano: se cobra, se factura cada una y queda quién lo dijo. Lo visto no sirve para uno nuevo.
func TestTransferenciaRepetida_EsOtraAMano_TNUE154(t *testing.T) {
	e := nuevoEntornoNC(t, true)
	primera, err := e.aMano()
	if err != nil {
		t.Fatal(err)
	}
	if n := e.contar(auditoriasOtra); n != 0 {
		t.Fatalf("sin duda no se audita: %d", n)
	}
	e.reloj.Avanzar(time.Minute)
	_, err = e.aMano()
	r, ok := errors.AsType[*dominio.TransferenciaRepetida](err)
	if !ok || len(r.Parecidas) != 1 {
		t.Fatalf("err = %v; quiero una parecida", err)
	}
	if p := r.Parecidas[0]; p.NumeroTicket == nil || *p.NumeroTicket != primera.Venta.NumeroTicket || !p.AMano || !p.CreadoEn.Equal(e.reloj.Ahora().Add(-time.Minute)) {
		t.Fatalf("parecida = %+v; quiero el ticket %d, a mano y de hace un minuto", p, primera.Venta.NumeroTicket)
	}
	vistas := clavesParecidas(t, err)
	if _, err := e.cobrarAMano("pago-999"); codigoPos(err) != "transferencia_repetida" {
		t.Fatalf("con otra clave = %v; quiero transferencia_repetida", err)
	}
	segunda, err := e.cobrarAMano(vistas...)
	if err != nil {
		t.Fatal(err)
	}
	e.quieroVentasYFacturas(2, 2)
	if n := e.contar(auditoriasOtra+" AND usuario_id = ? AND entidad_id = ? AND autorizado_por IS NULL AND detalle_json LIKE ?",
		e.dueno, segunda.Venta.ID, `%"parecidas":["`+vistas[0]+`"]%`); n != 1 || e.contar(auditoriasOtra) != 1 {
		t.Fatalf("auditorías = %d; quiero 1 con quién y qué cobro", n)
	}

	// La tercera vuelve a preguntar: la segunda no se había mostrado.
	e.reloj.Avanzar(time.Minute)
	e.escanear(codTransf, 1)
	_, err = e.cobrarAMano(vistas...)
	if c := clavesParecidas(t, err); len(c) != 2 || c[1] != vistas[0] {
		t.Fatalf("parecidas = %v; quiero las dos, la más nueva primero", c)
	}
	e.quieroVentasYFacturas(2, 2)
}

// «Es otra» en la espera. Repetir la confirmación no cobra ni audita de nuevo.
func TestTransferenciaRepetida_EsOtraEnLaEspera_TNUE154(t *testing.T) {
	e := nuevoEntornoNC(t, true)
	if _, err := e.aMano(); err != nil {
		t.Fatal(err)
	}
	e.reloj.Avanzar(time.Minute)
	v, _ := e.entornoTransf.vender()
	e.mpp.agregar(e.pago(7003, e.reloj.Ahora(), totalTransf))
	e.reloj.Avanzar(5 * time.Second)
	e.seguir()
	_, err := e.confirmar(7003)
	vistas := clavesParecidas(t, err)
	if s := e.estadoVenta(v.ID); s != "EsperandoPago" {
		t.Fatalf("la venta quedó %s; quiero EsperandoPago", s)
	}
	quieroIDs(t, e.actual(), 7003) // la espera sigue y se puede elegir de nuevo
	for range 2 {
		if _, err := e.pos.ConfirmarTransferencia(conCaja(t), servicio.PedidoConfirmarTransferencia{PagoID: 7003, TransferenciasVistas: vistas}); err != nil {
			t.Fatal(err)
		}
	}
	e.quieroVentasYFacturas(2, 2)
	if n := e.contar(auditoriasOtra); n != 1 {
		t.Fatalf("auditorías = %d; quiero 1", n)
	}
}

// Dos transferencias que Mercado Pago distingue por su ID son dos platas: no se pregunta.
func TestTransferenciaRepetida_DosConID_NoPregunta_TNUE154(t *testing.T) {
	e := nuevoEntornoNC(t, true)
	for _, id := range []int64{7004, 7005} {
		e.entornoTransf.vender()
		e.mpp.agregar(e.pago(id, e.reloj.Ahora(), totalTransf))
		e.reloj.Avanzar(5 * time.Second)
		e.seguir()
		if _, err := e.confirmar(id); err != nil {
			t.Fatalf("confirmar %d: %v", id, err)
		}
		e.reloj.Avanzar(time.Minute)
	}
	e.quieroVentasYFacturas(2, 2)
}

// Límites de «igual»: misma cuenta, mismo monto exacto y hasta 12 horas antes (el borde entra).
func TestTransferenciaRepetida_Limites_TNUE154(t *testing.T) {
	casos := map[string]struct {
		pasa     time.Duration
		monto    int64
		otra     bool // en la otra cuenta
		pregunta bool
	}{
		"a las 12 horas justas": {12 * time.Hour, totalTransf, false, true},
		"pasadas las 12 horas":  {12*time.Hour + time.Second, totalTransf, false, false},
		"un centavo menos":      {time.Minute, totalTransf - 1, false, false},
		"en otra cuenta":        {time.Minute, totalTransf, true, false},
		"igual, al minuto":      {time.Minute, totalTransf, false, true},
	}
	for nombre, c := range casos {
		t.Run(nombre, func(t *testing.T) {
			e := nuevoEntornoNC(t, true)
			if _, err := e.aMano(); err != nil {
				t.Fatal(err)
			}
			e.reloj.Avanzar(c.pasa)
			tramo := e.transfManual(c.monto)
			if c.otra {
				tramo = e.transfEn(e.cuenta2, c.monto)
			}
			tramos := []dominio.TramoCobro{tramo}
			if resto := totalTransf - c.monto; resto > 0 {
				tramos = append(tramos, dominio.TramoCobro{Medio: dominio.MedioEfectivo, MontoCentavos: dinero.Centavos(resto), EfectivoRecibidoCentavos: cent(resto)})
			}
			e.escanear(codTransf, 1)
			_, err := e.pos.CobrarTicket(conCaja(t), servicio.CobrarPedido{Tramos: tramos})
			if c.pregunta && codigoPos(err) != "transferencia_repetida" || !c.pregunta && err != nil {
				t.Fatalf("err = %v; ¿pregunta? %v", err, c.pregunta)
			}
		})
	}
}

// En la espera, las 12 horas se cuentan desde la transferencia y no desde ahora.
func TestTransferenciaRepetida_VentanaDesdeLaTransferencia_TNUE154(t *testing.T) {
	e := nuevoEntornoNC(t, true)
	if _, err := e.aMano(); err != nil {
		t.Fatal(err)
	}
	e.reloj.Avanzar(12*time.Hour - time.Second)
	e.entornoTransf.vender()
	e.mpp.agregar(e.pago(7006, e.reloj.Ahora(), totalTransf))
	e.reloj.Avanzar(5 * time.Second) // ahora ya pasaron más de 12 horas
	e.seguir()
	if _, err := e.confirmar(7006); codigoPos(err) != "transferencia_repetida" {
		t.Fatalf("confirmar = %v; quiero transferencia_repetida", err)
	}
}

// marta es una Cajera en la PC.
func (e *entornoNC) marta() (context.Context, int64) {
	e.t.Helper()
	id := e.dueno + 1000
	if _, err := e.base.Escritor().ExecContext(e.t.Context(), `INSERT INTO usuario (id, nombre, rol, created_at, updated_at)
		VALUES (?, 'Marta', 'CAJERO', '2026-12-01T12:00:00.000Z', '2026-12-01T12:00:00.000Z')`, id); err != nil {
		e.t.Fatal(err)
	}
	return operador.Con(conCaja(e.t), operador.Operador{UsuarioID: id, Rol: operador.RolCajero, DispositivoID: cajaPC.ID}), id
}

// RN-21: al Cajero primero se le pregunta y después se le pide el PIN; con «es otra» el PIN sigue haciendo falta.
func TestTransferenciaRepetida_Cajero_TNUE154(t *testing.T) {
	e := nuevoEntornoNC(t, true)
	if _, err := e.aMano(); err != nil {
		t.Fatal(err)
	}
	e.reloj.Avanzar(time.Minute)
	ctx, marta := e.marta()
	e.escanear(codTransf, 1)
	p := servicio.CobrarPedido{Tramos: []dominio.TramoCobro{e.transfManual(totalTransf)}}
	_, err := e.pos.CobrarTicket(ctx, p)
	p.TransferenciasVistas = clavesParecidas(t, err)
	if _, err := e.pos.CobrarTicket(ctx, p); codigoPos(err) != "pin_requerido" {
		t.Fatalf("es otra, sin PIN = %v; quiero pin_requerido", err)
	}
	if n := e.contar(auditoriasOtra); n != 0 {
		t.Fatalf("sin cobrar no se audita: %d", n)
	}
	p.PIN = pinDuenoPrueba
	if _, err := e.pos.CobrarTicket(ctx, p); err != nil {
		t.Fatal(err)
	}
	if n := e.contar(auditoriasOtra+" AND usuario_id = ?", marta); n != 1 {
		t.Fatalf("auditorías de Marta = %d; quiero 1", n)
	}
	e.quieroVentasYFacturas(2, 2)
}

// Un tramo ya cobrado de una venta que sigue abierta también cuenta. Al cerrarse pasa a ser un pago y se vuelve a preguntar.
func TestTransferenciaRepetida_TramoSinCerrar_TNUE154(t *testing.T) {
	e := nuevoEntornoNC(t, true)
	e.agregarCelular()
	const parte = 800_000
	abierta := e.escanear(codTransf, 1)
	e.iniciarTransf(e.cuentaT, parte)
	e.mpp.agregar(e.pago(7008, e.reloj.Ahora(), parte))
	e.reloj.Avanzar(5 * time.Second)
	e.seguir()
	if _, err := e.confirmar(7008); err != nil {
		t.Fatal(err)
	}
	e.quieroEstados(abierta.ID, "EsperandoPago/Aprobado")

	otra := sesion.ConDispositivo(t.Context(), celular)
	if _, err := e.pos.EscanearCodigo(otra, servicio.EscanearPedido{Codigo: codTransf, Origen: dominio.OrigenLector, Multiplicador: 1}); err != nil {
		t.Fatal(err)
	}
	efectivo := dominio.TramoCobro{Medio: dominio.MedioEfectivo, MontoCentavos: totalTransf - parte, EfectivoRecibidoCentavos: cent(totalTransf - parte)}
	p := servicio.CobrarPedido{Tramos: []dominio.TramoCobro{e.transfManual(parte), efectivo}}
	_, err := e.pos.CobrarTicket(otra, p)
	antes := clavesParecidas(t, err)
	if len(antes) != 1 || !strings.HasPrefix(antes[0], "intento-") {
		t.Fatalf("parecidas = %v; quiero el tramo sin cerrar", antes)
	}

	e.cobrar(efectivo)
	p.TransferenciasVistas = antes
	_, err = e.pos.CobrarTicket(otra, p)
	despues := clavesParecidas(t, err)
	if len(despues) != 1 || !strings.HasPrefix(despues[0], "pago-") {
		t.Fatalf("parecidas = %v; quiero solo el pago", despues)
	}
	p.TransferenciasVistas = despues
	if _, err := e.pos.CobrarTicket(otra, p); err != nil {
		t.Fatal(err)
	}
	e.quieroVentasYFacturas(2, 2)
}

// El aviso no lleva nombres: ni el mensaje ni lo que se guarda en la auditoría.
func TestTransferenciaRepetida_SinNombres_TNUE154(t *testing.T) {
	e := nuevoEntornoNC(t, true)
	e.entornoTransf.vender()
	p := e.pago(7007, e.reloj.Ahora(), totalTransf)
	p.NombrePagador = "Zulema Q."
	e.mpp.agregar(p)
	e.reloj.Avanzar(5 * time.Second)
	e.seguir()
	if _, err := e.confirmar(7007); err != nil {
		t.Fatal(err)
	}
	e.reloj.Avanzar(time.Minute)
	_, err := e.aMano()
	if strings.Contains(err.Error(), "Zulema") {
		t.Errorf("el aviso nombra a quien pagó: %v", err)
	}
	if _, err := e.cobrarAMano(clavesParecidas(t, err)...); err != nil {
		t.Fatal(err)
	}
	if n := e.contar("SELECT count(*) FROM log_auditoria WHERE detalle_json LIKE '%Zulema%'"); n != 0 {
		t.Errorf("auditorías con el nombre = %d; quiero 0", n)
	}
}
