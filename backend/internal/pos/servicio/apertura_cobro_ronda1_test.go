// RF-54 RN-09 RN-11 RN-16 CP-08 CP-28 dec. 11, 12, 18, 19 (T-PC3-05, ronda 1 de revisión): mutantes T1-T3, confirmación
// de rubro por cuenta o por CUIT (F1, F2, C5, P2), receptor solo si hace falta (P1) y dinero (P3).
//
// Contrato nuevo: CobrarPedido.RubrosConfirmados []int64 (ids de cuenta) y RubrosConfirmadosC []string (CUIT de la C)
// reemplazan al booleano global; los pedidos de QR, Point y Transferencia siguen con ConfirmoRubro, que vale solo para
// la cuenta que se abre. Error de rubro: rubro_no_habilitado (cuenta) y rubro_no_habilitado_c (CUIT de la C).
package servicio_test

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
)

// T1, dec. 12: el tope se congela en la primera apertura; la segunda (mixto de dos QR) usa el congelado aunque el vivo cambie.
func TestAperturaCobro_Ronda1_T1_SegundaAperturaUsaElTopeCongelado(t *testing.T) {
	e := nuevoEntornoTransf(t)
	_, tope := cablear(e.entornoCobro)
	e.productoDeRubro("Almacén", "Prueba", 2_100_000_000, codApert)
	v := e.escanear(codApert, 1)
	e.iniciarQRRec(e.cuenta, 100_000_000, nil) // congela 1.000.000.000
	e.aprobarTramo("PAY-A")
	e.mp.fijar(func() { e.mp.status = "created" })
	tope.Store(2_000_000_000) // con el vivo, 1.000.000.000 no pediría documento
	_, err := e.pos.IniciarCobroQR(conCaja(t), servicio.PedidoCobroQR{CuentaCobroID: e.cuentaT, MontoCentavos: 1_000_000_000})
	if got := codigoPos(err); got != "falta_receptor" {
		t.Fatalf("segunda apertura con el tope vivo subido: error = %q; quiero falta_receptor (manda el congelado)", got)
	}
	e.quieroTope(v.ID, topeRN09)
}

// T2, dec. 19: en EsperandoPago el receptor ya guardado se reutiliza sin revalidar su condición contra la caché,
// aunque el pedido lo repita o venga vacío.
func TestAperturaCobro_Ronda1_T2_FijadoFueraDeCacheAbreElTramoSiguiente(t *testing.T) {
	for nombre, pedido := range map[string]func() *servicio.ReceptorPedido{
		"sin receptor": func() *servicio.ReceptorPedido { return nil },
		"el mismo again": func() *servicio.ReceptorPedido {
			return &servicio.ReceptorPedido{DocTipo: 80, DocNro: cuitPruebaA, CondicionIVA: 6}
		},
	} {
		t.Run(nombre, func(t *testing.T) {
			e := nuevoEntornoTransf(t)
			fis, _ := cablear(e.entornoCobro)
			fis.fijarConds(5, 6)
			e.productoDeRubro("Almacén", "Prueba", 2_100_000_000, codApert)
			v := e.escanear(codApert, 1)
			e.iniciarQRRec(e.cuenta, 1_000_000_000, &servicio.ReceptorPedido{DocTipo: 80, DocNro: cuitPruebaA, CondicionIVA: 6})
			e.aprobarTramo("PAY-A")
			e.mp.fijar(func() { e.mp.status = "created" })
			fis.fijarConds(5) // la 6 sale de la caché
			_, err := e.pos.IniciarCobroQR(conCaja(t), servicio.PedidoCobroQR{CuentaCobroID: e.cuentaT, MontoCentavos: 1_000_000_000, Receptor: pedido()})
			if err != nil {
				t.Fatalf("tramo siguiente con el receptor fijado fuera de la caché: %v", err)
			}
			e.quieroReceptor(v.ID, 80, cuitPruebaA, 6)
		})
	}
}

// T3, dec. 7: bordes del documento (DNI 7 u 8 dígitos; CUIT/CUIL de 11).
func TestAperturaCobro_Ronda1_T3_BordesDelDocumento(t *testing.T) {
	casos := []struct {
		nombre string
		r      servicio.ReceptorPedido
		abre   bool
	}{
		{"DNI de 6 dígitos", servicio.ReceptorPedido{DocTipo: 96, DocNro: "123456", CondicionIVA: 5}, false},
		{"DNI de 7 dígitos", servicio.ReceptorPedido{DocTipo: 96, DocNro: "1234567", CondicionIVA: 5}, true},
		{"DNI de 8 dígitos", servicio.ReceptorPedido{DocTipo: 96, DocNro: "12345678", CondicionIVA: 5}, true},
		{"DNI de 9 dígitos", servicio.ReceptorPedido{DocTipo: 96, DocNro: "123456789", CondicionIVA: 5}, false},
		{"DNI con letra", servicio.ReceptorPedido{DocTipo: 96, DocNro: "1234567a", CondicionIVA: 5}, false},
		{"CUIT de 10 dígitos", servicio.ReceptorPedido{DocTipo: 80, DocNro: "2012345678", CondicionIVA: 6}, false},
		{"CUIT de 12 dígitos", servicio.ReceptorPedido{DocTipo: 80, DocNro: cuitPruebaA + "0", CondicionIVA: 6}, false},
		{"CUIT válido", servicio.ReceptorPedido{DocTipo: 80, DocNro: cuitPruebaA, CondicionIVA: 6}, true},
		{"CUIL de 12 dígitos", servicio.ReceptorPedido{DocTipo: 86, DocNro: cuitPruebaA + "0", CondicionIVA: 5}, false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			caso := casoQR(t, "Almacén", topeRN09)
			err := caso.abrir(&c.r, false)
			if c.abre && err != nil {
				t.Fatalf("debía abrir: %v", err)
			}
			if !c.abre {
				// El error tiene que venir de la validación del servicio (mensaje al cajero), no del trigger de la base.
				if got := codigoPos(err); got != dominio.CodigoDatosInvalidos {
					t.Fatalf("error = %q; quiero %s", got, dominio.CodigoDatosInvalidos)
				}
				caso.e.quieroNada(caso.venta)
			}
		})
	}
}

// Dec. 5, RN-09: borde del tope por comprobante, directo en pos/servicio (igual o superior pide; un centavo menos no).
func TestAperturaCobro_Ronda1_BordeDelTope(t *testing.T) {
	for _, c := range []struct {
		nombre string
		monto  int64
		quiero string
	}{{"tope - 1", topeRN09 - 1, ""}, {"tope", topeRN09, "falta_receptor"}, {"tope + 1", topeRN09 + 1, "falta_receptor"}} {
		t.Run(c.nombre, func(t *testing.T) {
			caso := casoTransferencia(t, "Almacén", c.monto)
			if got := codigoPos(caso.abrir(nil, false)); (c.quiero == "" && got != "<nil>") || (c.quiero != "" && got != c.quiero) {
				t.Fatalf("error = %q; quiero %q", got, c.quiero)
			}
		})
	}
	t.Run("tope 0 apagado: 50.000.000.000 abre sin documento", func(t *testing.T) {
		caso := casoTransferencia(t, "Almacén", 5_000_000_000)
		caso.tope.Store(0)
		if err := caso.abrir(nil, false); err != nil {
			t.Fatalf("tope apagado: %v", err)
		}
	})
}

// Dec. 2, RF-54: CUIT sin rubros cargados factura todo, directo en pos/servicio, también para la C.
func TestAperturaCobro_Ronda1_CuitSinRubrosFacturaTodo(t *testing.T) {
	for _, m := range mediosApertura {
		t.Run(m.nombre, func(t *testing.T) {
			c := m.nuevo(t, "Fiambrería", 495_000)
			c.fis.fijarRubros() // sin filas
			if err := c.abrir(nil, false); err != nil {
				t.Fatalf("CUIT sin rubros: %v", err)
			}
		})
	}
}

// F2, C5, P2: la confirmación de rubro vale solo para la cuenta (o el CUIT de la C) que nombra.
func TestAperturaCobro_Ronda1_F2_AlcanceDeLaConfirmacion(t *testing.T) {
	t.Run("tarjeta: confirmar otra cuenta o el CUIT de la C no la habilita", func(t *testing.T) {
		c := casoTarjetaManual(t, "Fiambrería", 495_000)
		c.fis.fijarRubros(c.e.rubroID("Almacén"))
		var cuenta int64
		if err := c.e.base.Lector().QueryRowContext(t.Context(), `SELECT id FROM cuenta_cobro ORDER BY id LIMIT 1`).Scan(&cuenta); err != nil {
			t.Fatal(err)
		}
		tr := dominio.TramoCobro{Medio: dominio.MedioTarjeta, MontoCentavos: 495_000, CuentaCobroID: &cuenta, MarcaTarjeta: ptrS("Visa"),
			Ultimos4: ptrS("1234"), Cuotas: ptrI(1), Lote: ptrS("001"), Cupon: ptrS("0042")}
		p := servicio.CobrarPedido{Tramos: []dominio.TramoCobro{tr}, RubrosConfirmados: []int64{*tr.CuentaCobroID + 99}, RubrosConfirmadosC: []string{cuitPruebaA}}
		_, err := c.e.pos.CobrarTicket(conCaja(t), p)
		if got := codigoPos(err); got != "rubro_no_habilitado" {
			t.Fatalf("error = %q; quiero rubro_no_habilitado", got)
		}
		c.e.quieroNada(c.venta)
		p.RubrosConfirmados = []int64{*tr.CuentaCobroID}
		if _, err := c.e.pos.CobrarTicket(conCaja(t), p); err != nil {
			t.Fatalf("confirmando su cuenta: %v", err)
		}
	})
	t.Run("C: confirmar cuentas no la habilita; el aviso habla del CUIT", func(t *testing.T) {
		c := casoEfectivoC(t, "Fiambrería", 495_000)
		c.fis.fijarRubros(c.e.rubroID("Almacén"))
		p := c.e.efectivoExacto(495_000)
		p.RubrosConfirmados = []int64{1, 2, 3}
		_, err := c.e.pos.CobrarTicket(conCaja(t), p)
		var de *dominio.Error
		if !errors.As(err, &de) || de.Codigo != "rubro_no_habilitado_c" {
			t.Fatalf("error = %v; quiero rubro_no_habilitado_c", err)
		}
		if !strings.Contains(de.Mensaje, "CUIT") || strings.Contains(strings.ToLower(de.Mensaje), "cuenta") {
			t.Fatalf("mensaje = %q; debe nombrar el CUIT y no la cuenta", de.Mensaje)
		}
		c.e.quieroNada(c.venta)
		p.RubrosConfirmadosC = []string{cuitPruebaA}
		if _, err := c.e.pos.CobrarTicket(conCaja(t), p); err != nil {
			t.Fatalf("confirmando el CUIT de la C: %v", err)
		}
	})
	t.Run("QR: ConfirmoRubro vale para esa cuenta y deja rastro en la auditoría sin documento", func(t *testing.T) {
		c := casoQR(t, "Fiambrería", 495_000)
		c.fis.fijarRubros(c.e.rubroID("Almacén"))
		if err := c.abrir(dni(), true); err != nil {
			t.Fatal(err)
		}
		var accion, detalle string
		if err := c.e.base.Lector().QueryRowContext(t.Context(),
			`SELECT accion, detalle_json FROM log_auditoria WHERE accion = 'RUBRO_CONFIRMADO'`).Scan(&accion, &detalle); err != nil {
			t.Fatalf("sin rastro de la confirmación: %v", err)
		}
		var d map[string]any
		if err := json.Unmarshal([]byte(detalle), &d); err != nil {
			t.Fatal(err)
		}
		if d["venta_id"] == nil || d["cuentas"] == nil || strings.Contains(detalle, prefijoDNI) {
			t.Fatalf("detalle = %s", detalle)
		}
	})
	t.Run("sin confirmar no deja rastro", func(t *testing.T) {
		c := casoQR(t, "Almacén", 495_000)
		if err := c.abrir(nil, false); err != nil {
			t.Fatal(err)
		}
		if n := c.e.contar(`SELECT count(*) FROM log_auditoria WHERE accion = 'RUBRO_CONFIRMADO'`); n != 0 {
			t.Fatalf("auditorías = %d; quiero 0", n)
		}
	})
}

// P1, dec. 11, cambiada por el ADR 0137 (auditoría 2026-12-26, B-001): un tramo bajo el tope también guarda el receptor
// que llega; el tramo siguiente no puede traer otro (receptor_fijado) y sin documento usa el guardado, aunque llegue al tope.
func TestAperturaCobro_Ronda1_P1_ReceptorDelPrimerTramoVale(t *testing.T) {
	e := nuevoEntornoTransf(t)
	cablear(e.entornoCobro)
	e.productoDeRubro("Almacén", "Prueba", 2_100_000_000, codApert)
	v := e.escanear(codApert, 1)
	e.iniciarQRRec(e.cuenta, 100_000_000, dni()) // bajo el tope: igual se guarda
	e.quieroReceptor(v.ID, 96, prefijoDNI, 5)
	e.aprobarTramo("PAY-A")
	e.mp.fijar(func() { e.mp.status = "created" })
	_, err := e.pos.IniciarCobroQR(conCaja(t), servicio.PedidoCobroQR{CuentaCobroID: e.cuentaT, MontoCentavos: 1_000_000_000, Receptor: otroDNI()})
	if got := codigoPos(err); got != "receptor_fijado" {
		t.Fatalf("receptor distinto en el tramo sobre el tope: error = %q; quiero receptor_fijado", got)
	}
	if _, err := e.pos.IniciarCobroQR(conCaja(t), servicio.PedidoCobroQR{CuentaCobroID: e.cuentaT, MontoCentavos: 1_000_000_000}); err != nil {
		t.Fatalf("tramo sobre el tope sin documento, con el del primero guardado: %v", err)
	}
	e.quieroReceptor(v.ID, 96, prefijoDNI, 5)
}

// P3: una cuenta ausente en el mapa del cierre corta con error, no saltea la validación de rubros.
func TestAperturaCobro_Ronda1_P3_CuentaInexistenteNoSaltea(t *testing.T) {
	c := casoQR(t, "Almacén", 495_000)
	_, err := c.e.pos.IniciarCobroQR(conCaja(t), servicio.PedidoCobroQR{CuentaCobroID: 9999, MontoCentavos: 495_000})
	if err == nil {
		t.Fatal("abrió con una cuenta que no existe")
	}
	c.e.quieroNada(c.venta)
}

// P5, dec. 18: confirmarIntegrado no resuelve CUIT de la C (parteSinPago == 0): la C no lleva cuit_factura del cierre.
func TestAperturaCobro_Ronda1_P5_ConfirmarIntegradoSinParteEfectivo(t *testing.T) {
	e := nuevoEntornoTransf(t)
	cablear(e.entornoCobro)
	e.productoDeRubro("Almacén", "Prueba", 495_000, codApert)
	v := e.escanear(codApert, 1)
	if _, err := e.pos.AlternarFactura(conCaja(t), true); err != nil {
		t.Fatal(err)
	}
	e.iniciarQRRec(e.cuenta, 495_000, nil)
	e.aprobarTramo("PAY-A")
	e.quieroEstados(v.ID, "Confirmada/Aprobado")
	fs := e.filasOutbox(servicio.EventoVentaConfirmada)
	if len(fs) != 1 {
		t.Fatalf("VentaConfirmada = %d; quiero 1", len(fs))
	}
	var p map[string]any
	if err := json.Unmarshal([]byte(fs[0].Payload), &p); err != nil {
		t.Fatal(err)
	}
	if got, ok := p["cuit_factura"]; ok {
		t.Fatalf("cuit_factura = %v; quiero ausente (no hay parte efectivo/fiado en un tramo integrado)", got)
	}
}

// Ronda 2, RN-09 dec. 11: con el tope apagado (0) el receptor es opcional pero, si viene, se valida y se guarda.
func TestAperturaCobro_Ronda2_TopeCeroConReceptorOpcional(t *testing.T) {
	t.Run("válido: se guarda", func(t *testing.T) {
		c := casoTransferencia(t, "Almacén", 5_000_000_000)
		c.tope.Store(0)
		if err := c.abrir(dni(), false); err != nil {
			t.Fatal(err)
		}
		c.e.quieroReceptor(c.venta, 96, prefijoDNI, 5)
	})
	t.Run("inválido: datos_invalidos y no se crea nada", func(t *testing.T) {
		c := casoTransferencia(t, "Almacén", 5_000_000_000)
		c.tope.Store(0)
		malo := &servicio.ReceptorPedido{DocTipo: 96, DocNro: "123", CondicionIVA: 5}
		if got := codigoPos(c.abrir(malo, false)); got != "datos_invalidos" {
			t.Fatalf("error = %q; quiero datos_invalidos", got)
		}
		c.e.quieroNada(c.venta)
	})
	t.Run("sin receptor: abre sin guardar", func(t *testing.T) {
		c := casoTransferencia(t, "Almacén", 5_000_000_000)
		c.tope.Store(0)
		if err := c.abrir(nil, false); err != nil {
			t.Fatal(err)
		}
		c.e.quieroSinReceptor(c.venta)
	})
}

// Ronda 2: confirmar la C con rubros_confirmados_c habilita el CUIT, pero otro CUIT no queda confirmado (F2).
func TestAperturaCobro_Ronda2_ConfirmadosCHabilitaLaC(t *testing.T) {
	c := casoEfectivoC(t, "Fiambrería", 495_000)
	c.fis.fijarRubros(c.e.rubroID("Almacén"))
	if got := codigoPos(c.abrir(nil, false)); got != "rubro_no_habilitado_c" {
		t.Fatalf("sin confirmar = %q; quiero rubro_no_habilitado_c", got)
	}
	p := c.e.efectivoExacto(495_000)
	p.RubrosConfirmadosC = []string{"20999999991"}
	if _, err := c.e.pos.CobrarTicket(conCaja(t), p); codigoPos(err) != "rubro_no_habilitado_c" {
		t.Fatalf("confirmando otro CUIT = %v; quiero rubro_no_habilitado_c", err)
	}
	if err := c.abrir(nil, true); err != nil {
		t.Fatalf("confirmando el CUIT de la C: %v", err)
	}
}
