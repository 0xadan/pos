// Un cobro que puede ser el pago de un fiado ya facturado (T-NUE-126, propuesta 0124, RN-23.3, CP-82). El fiado, la «C», la
// Nota de Crédito, el cobro de cuenta y el Cierre Z son los de verdad.
package servicio_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	contabilidaddominio "pos/backend/internal/contabilidad/dominio"
	fiscalsqlite "pos/backend/internal/fiscal/adaptadores/sqlite"
	fiscalusuarios "pos/backend/internal/fiscal/adaptadores/usuarios"
	fiscaldominio "pos/backend/internal/fiscal/dominio"
	fiscal "pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

const montoFiado = 400_000

func deMarta(saldoCompleto bool) dominio.FiadoPosible {
	return dominio.FiadoPosible{ClienteID: 1, Cliente: "Marta G.", Monto: montoFiado, SaldoCompleto: saldoCompleto}
}

func (e *entornoCierre) cliente(nombre string) int64 {
	e.t.Helper()
	c, err := e.cont.CrearCliente(e.ctx, contabilidaddominio.DatosCliente{Nombre: nombre})
	if err != nil {
		e.t.Fatal(err)
	}
	return c.ID
}

// fiar cierra una venta fiada; con conC sale con su Factura C. Los tramos de más la hacen mixta.
func (e *entornoCierre) fiar(cliente, venta, monto int64, conC bool, otros ...contabilidaddominio.TramoPagoVenta) {
	e.t.Helper()
	total := dinero.Centavos(monto)
	for _, o := range otros {
		total += o.MontoCentavos
	}
	e.ticket(venta, int64(total), "EsperandoPago")
	e.sql(`UPDATE venta SET receptor_tope_centavos = 0 WHERE id = ?`, venta)
	e.sql(`UPDATE venta SET estado = 'Confirmada' WHERE id = ?`, venta)
	if err := e.base.EnTransaccion(e.ctx, func(tx db.Ejecutor) error {
		if _, err := e.cont.RegistrarCobroVentaEnTx(e.ctx, tx, contabilidaddominio.PedidoCobroVentaTx{VentaID: venta, TurnoID: 1, UsuarioID: 1,
			ClienteID: &cliente, TotalFinalCentavos: total, FacturarManual: conC,
			Tramos: append(otros, contabilidaddominio.TramoPagoVenta{Medio: "FIADO", MontoCentavos: dinero.Centavos(monto)})}); err != nil {
			return err
		}
		if !conC {
			return nil
		}
		_, err := e.cola.Publicar(e.ctx, tx, fiscal.EventoVentaFacturacionPedida,
			map[string]any{"venta_id": venta, "politica": "digitales", "facturar_manual": true, "cuit_factura": cuit1})
		return err
	}); err != nil {
		e.t.Fatal(err)
	}
	e.reloj.Avanzar(time.Minute)
}

func (e *entornoCierre) pagarCuenta(cliente int64, p contabilidaddominio.PedidoCobroCC) contabilidaddominio.ResultadoCobroCC {
	e.t.Helper()
	clave := fmt.Sprintf("k-%d-%d", cliente, e.reloj.Ahora().UnixNano())
	p.ClaveSolicitud = &clave
	r, err := e.cont.CobrarCuentaCorriente(e.ctx, cliente, p)
	if err != nil {
		e.t.Fatal(err)
	}
	return r
}

func (e *entornoCierre) pagarEfectivo(cliente, monto int64) {
	e.t.Helper()
	m := dinero.Centavos(monto)
	e.pagarCuenta(cliente, contabilidaddominio.PedidoCobroCC{MontoCentavos: m, EfectivoRecibidoCentavos: &m})
}

// ponerCAE autoriza un comprobante como lo haría ARCA.
func (e *entornoCierre) ponerCAE(id int64, numero int) {
	e.t.Helper()
	e.sql(`UPDATE comprobante_fiscal SET numero = ?, fecha_cbte = ? WHERE id = ?`, numero, e.reloj.Ahora().Format("2006-01-02"), id)
	e.sql(`UPDATE comprobante_fiscal SET estado = 'FacturadaCAE', cae = ?, cae_vto = '2026-12-21' WHERE id = ?`,
		fmt.Sprintf("7012345678%04d", numero), id)
}

// fiscal es el servicio que emite las Notas de Crédito, con la cola de la prueba.
func (e *entornoCierre) fiscal() *fiscal.Servicio {
	e.t.Helper()
	pol, err := fiscaldominio.NuevaPolitica("digitales")
	if err != nil {
		e.t.Fatal(err)
	}
	svc := fiscal.Nuevo(e.base, fiscalsqlite.NuevoRepositorio(e.base, nil), fiscalusuarios.Nuevo(e.usu), e.reloj,
		auditoria.NuevoServicio(e.reloj, e.base, fiscal.Acciones()...))
	svc.ConFacturacionNC(fiscal.NuevoManejadorFacturacion(e.base, pol, e.cola, e.reloj), e.cola)
	return svc
}

// anularC hace la Nota de Crédito sin devolución de la «C» de la venta: 0 = entera. La autoriza.
func (e *entornoCierre) anularC(venta, monto int64) *fiscal.Servicio {
	e.t.Helper()
	e.procesar()
	factura := int64(e.n(`SELECT max(id) FROM comprobante_fiscal WHERE venta_id = ? AND tipo_cbte = 11 AND pago_id IS NULL`, venta))
	e.ponerCAE(factura, 1)
	svc := e.fiscal()
	nc, err := svc.NotaCreditoVenta(e.ctx, venta, factura, fiscal.PedidoNCVenta{PIN: pin, MontoCentavos: dinero.Centavos(monto),
		Motivo: "mal hecha", Clave: "nc-1"})
	if err != nil {
		e.t.Fatal(err)
	}
	estado := "AnuladaConNC"
	if monto > 0 {
		estado = "ConNCParcial"
	}
	if n := e.pendientesFiado(); n != 1 {
		e.t.Fatalf("con la Nota de Crédito sin autorizar la factura vale: fiados = %d; quiero 1", n)
	}
	e.ponerCAE(nc.NCID, 1)
	e.sql(`UPDATE comprobante_fiscal SET estado = ? WHERE id = ?`, estado, factura)
	return svc
}

func (e *entornoCierre) pendientesFiado() int {
	e.t.Helper()
	l, err := e.repo.FiadosFacturadosSinPagar(e.ctx, e.base.Lector())
	if err != nil {
		e.t.Fatal(err)
	}
	return len(l)
}

func (e *entornoCierre) enLista(cobro int64) dominio.CobroRecibido {
	e.t.Helper()
	lista, _, err := e.svc.ListarCobrosRecibidos(e.ctx, 0, "", 100)
	if err != nil {
		e.t.Fatal(err)
	}
	i := slices.IndexFunc(lista, func(c dominio.CobroRecibido) bool { return c.ID == cobro })
	if i < 0 {
		e.t.Fatalf("no está el cobro %d", cobro)
	}
	return lista[i]
}

// CP-82 HU-08 RF-20 RF-81: el cierre y su vista previa dejan el cobro a revisar con quién lo debe.
func TestCierreZ_FiadoYaFacturado_CP82(t *testing.T) {
	for nombre, c := range map[string]struct {
		preparar func(*entornoCierre)
		quiero   []dominio.FiadoPosible // sin cliente: nil = se factura
	}{
		"el fiado entero": {func(e *entornoCierre) {
			e.fiar(e.cliente("Marta G."), 900, montoFiado, true)
		}, []dominio.FiadoPosible{deMarta(false)}},
		"la factura todavía no salió por falta de punto de venta": {func(e *entornoCierre) {
			e.sql(`UPDATE cuit_monotributo SET punto_venta = NULL`)
			e.fiar(e.cliente("Marta G."), 900, montoFiado, true)
			e.procesar()
			e.sql(`UPDATE cuit_monotributo SET punto_venta = 4`)
		}, []dominio.FiadoPosible{deMarta(false)}},
		"lo que falta tras un pago parcial": {func(e *entornoCierre) {
			m := e.cliente("Marta G.")
			e.fiar(m, 900, montoFiado+150_000, true)
			e.pagarEfectivo(m, 150_000)
			e.fiar(m, 901, 70_000, false)
		}, []dominio.FiadoPosible{deMarta(false)}},
		"todo el saldo, con un fiado con factura y otro sin": {func(e *entornoCierre) {
			m := e.cliente("Marta G.")
			e.fiar(m, 900, 150_000, true)
			e.fiar(m, 901, 250_000, false)
		}, []dominio.FiadoPosible{deMarta(true)}},
		"dos clientes": {func(e *entornoCierre) {
			e.fiar(e.cliente("Marta G."), 900, montoFiado, true)
			e.fiar(e.cliente("Juan P."), 901, montoFiado, true)
		}, []dominio.FiadoPosible{deMarta(false), {ClienteID: 2, Cliente: "Juan P.", Monto: montoFiado}}},
		"la «C» con una Nota de Crédito parcial": {func(e *entornoCierre) {
			e.fiar(e.cliente("Marta G."), 900, montoFiado, true)
			e.anularC(900, 100_000)
		}, []dominio.FiadoPosible{deMarta(false)}},
		"la «C» anulada y hecha de nuevo": {func(e *entornoCierre) {
			e.fiar(e.cliente("Marta G."), 900, montoFiado, true)
			if _, err := e.anularC(900, 0).FacturarDeNuevoVenta(e.ctx, 900, fiscal.PedidoFacturaDeNuevo{PIN: pin}); err != nil {
				e.t.Fatal(err)
			}
		}, []dominio.FiadoPosible{deMarta(false)}},

		"fiado sin factura": {func(e *entornoCierre) { e.fiar(e.cliente("Marta G."), 900, montoFiado, false) }, nil},
		"fiado ya pagado": {func(e *entornoCierre) {
			m := e.cliente("Marta G.")
			e.fiar(m, 900, montoFiado, true)
			e.pagarEfectivo(m, montoFiado)
		}, nil},
		"debe lo mismo pero lo facturado ya lo pagó": {func(e *entornoCierre) {
			m := e.cliente("Marta G.")
			e.fiar(m, 900, 90_000, true)
			e.fiar(m, 901, montoFiado, false)
			e.pagarEfectivo(m, 90_000)
		}, nil},
		"la «C» anulada entera": {func(e *entornoCierre) {
			e.fiar(e.cliente("Marta G."), 900, montoFiado, true)
			e.anularC(900, 0)
		}, nil},
		"mixta: la «C» anulada entera y la factura del QR vigente": {func(e *entornoCierre) {
			e.fiar(e.cliente("Marta G."), 900, montoFiado, true, contabilidaddominio.TramoPagoVenta{Medio: "QR", MontoCentavos: 150_000,
				CuentaCobroID: &e.cuentaMP, AprobadoManual: true})
			e.procesar()
			e.ponerCAE(int64(e.n(`SELECT id FROM comprobante_fiscal WHERE venta_id = 900 AND tipo_cbte = 11 AND pago_id IS NOT NULL`)), 2)
			e.anularC(900, 0)
			e.reloj.Avanzar(time.Hour) // lejos del QR a mano, que es otra duda
		}, nil},
		"la «C» rechazada y descartada": {func(e *entornoCierre) {
			e.fiar(e.cliente("Marta G."), 900, montoFiado, true)
			e.procesar()
			e.sql(`UPDATE comprobante_fiscal SET estado = 'RechazadaARCA' WHERE venta_id = 900`)
			e.sql(`UPDATE comprobante_fiscal SET estado = 'Descartado' WHERE venta_id = 900`)
		}, nil},
		"otro monto": {func(e *entornoCierre) { e.fiar(e.cliente("Marta G."), 900, montoFiado+1, true) }, nil},
	} {
		t.Run(nombre, func(t *testing.T) {
			e := nuevoEntornoCierre(t)
			c.preparar(e)
			cobro := e.cvu(101, montoFiado)
			v, err := e.svc.VistaPreviaCierre(e.ctx)
			if err != nil {
				t.Fatal(err)
			}
			z := e.cerrar()
			e.procesar()
			if c.quiero == nil {
				if v.SeFacturan.Cantidad != 1 || z.FacturasCobros != 1 || e.cbtes(cobro) != 1 {
					t.Fatalf("vista previa %+v, pedidas %d, facturas %d; quiero una", v, z.FacturasCobros, e.cbtes(cobro))
				}
				return
			}
			if v.SeFacturan.Cantidad != 0 || v.ARevisar.Cantidad != 1 || z.FacturasCobros != 0 || z.CobrosARevisar != 1 {
				t.Fatalf("vista previa %+v, cierre %d y %d", v, z.FacturasCobros, z.CobrosARevisar)
			}
			if p := v.ARevisar.Cuentas[0].Cobros[0].Cobro; p.MotivoARevisar != dominio.MotivoFiadoFacturado || !slices.Equal(p.Fiados, c.quiero) {
				t.Fatalf("vista previa = %s %+v; quiero %+v", p.MotivoARevisar, p.Fiados, c.quiero)
			}
			e.exigirRetenido(cobro, dominio.MotivoFiadoFacturado)
			if l := e.enLista(cobro); !slices.Equal(l.Fiados, c.quiero) {
				t.Fatalf("lista = %+v; quiero %+v", l.Fiados, c.quiero)
			}
			// Tampoco el cierre siguiente, y la vista previa lo sigue explicando.
			e.abrirTurno()
			e.cerrar()
			e.procesar()
			if v, err = e.svc.VistaPreviaCierre(e.ctx); err != nil || e.cbtes(cobro) != 0 ||
				!slices.Equal(v.ARevisar.Cuentas[0].Cobros[0].Cobro.Fiados, c.quiero) {
				t.Fatalf("segundo cierre: %v, facturas %d, %+v", err, e.cbtes(cobro), v.ARevisar)
			}
		})
	}
}

// RN-23 ADR 0114: el fiado se facturó entre el cierre y la emisión; lo ve el worker.
func TestCierreZ_FiadoFacturadoDespuesDelCierre(t *testing.T) {
	e := nuevoEntornoCierre(t)
	cobro := e.cvu(101, montoFiado)
	if z := e.cerrar(); z.FacturasCobros != 1 {
		t.Fatalf("pedidas = %d; quiero 1", z.FacturasCobros)
	}
	e.abrirTurno()
	e.fiar(e.cliente("Marta G."), 900, montoFiado, true)
	e.procesar()
	if l := e.enLista(cobro); e.cbtes(cobro) != 0 || l.Estado != dominio.CobroRecibidoARevisar || l.MotivoARevisar != dominio.MotivoFiadoFacturado {
		t.Fatalf("facturas %d, estado %s, motivo %s", e.cbtes(cobro), l.Estado, l.MotivoARevisar)
	}
}

// HU-08 RF-21: si después se anota el pago en la cuenta del cliente no sale otra factura.
func TestFiadoFacturado_AnotarElPagoDespues(t *testing.T) {
	e := nuevoEntornoCierre(t)
	e.svc.ConVentanaVinculo(ventanaRN03)
	e.cont.ConVinculoCobros(func(ctx context.Context, tx db.Ejecutor, pagoID int64) error {
		_, err := e.svc.VincularTransferenciaManual(ctx, tx, pagoID)
		return err
	})
	e.cont.ConReceptorCC(func() dinero.Centavos { return 0 }, fiscaldominio.ExigeIdentificacion,
		func(context.Context, db.Ejecutor, contabilidaddominio.ReceptorCC) error { return nil })
	m := e.cliente("Marta G.")
	e.fiar(m, 900, montoFiado, true)
	cobro := e.cvu(101, montoFiado)
	e.cerrar()
	e.exigirRetenido(cobro, dominio.MotivoFiadoFacturado)
	e.reloj.Avanzar(10 * time.Hour)
	e.abrirTurno()
	e.pagarCuenta(m, contabilidaddominio.PedidoCobroCC{MontoCentavos: montoFiado, Medio: "TRANSFERENCIA", CuentaCobroID: &e.cuentaMP})
	e.cerrar()
	e.procesar()
	if n := e.totalCbtes(); n != 1 {
		t.Fatalf("facturas = %d; quiero solo la «C»", n)
	}
	if l := e.enLista(cobro); len(l.Fiados) != 0 {
		t.Fatalf("ya no debe nada: %+v", l.Fiados)
	}
}

// RF-81 RN-21 RN-23: «Facturar» avisa quién lo debe y pide confirmar; el rastro queda sin el nombre.
func TestFacturarAMano_FiadoYaFacturado(t *testing.T) {
	e := nuevoEntornoCierre(t)
	e.fiar(e.cliente("Marta G."), 900, montoFiado, true)
	cobro := e.cvu(101, montoFiado)
	err := e.svc.FacturarCobroAMano(e.ctx, cobro, false, pin)
	aviso, ok := errors.AsType[*dominio.PagoAnotadoError](err)
	if !ok || len(aviso.Dudas) != 1 || aviso.Dudas[0].Motivo != dominio.MotivoFiadoFacturado || e.eventos() != 0 ||
		!slices.Equal(aviso.Dudas[0].Fiados, []dominio.FiadoPosible{deMarta(false)}) || len(aviso.Candidatos) != 0 {
		t.Fatalf("err = %v, aviso = %+v", err, aviso)
	}
	if err := e.svc.FacturarCobroAMano(e.ctx, cobro, true, pin); err != nil || e.eventos() != 1 {
		t.Fatalf("confirmado: %v, eventos %d", err, e.eventos())
	}
	if n := e.n(`SELECT count(*) FROM log_auditoria WHERE accion = 'COBRO_FACTURADO_MANUAL'
		AND detalle_json LIKE '%fiado_facturado%' AND detalle_json NOT LIKE '%Marta%'`); n != 1 {
		t.Fatalf("auditorías = %d; quiero 1", n)
	}
}
