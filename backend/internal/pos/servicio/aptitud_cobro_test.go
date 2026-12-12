// RF-11 RF-70 RN-02 RN-16 CP-09 @PC-3 HU-21 (T-PC3-09, tanda 2): el cobro sugiere el CUIT con más margen frente al tope
// anual y el acumulado no cambia con una devolución sin NC. Pos real + fiscal real (puerto posfiscal) + WSFE falso
// (arnés de la NC, nota_credito_entorno_test.go). Nunca ARCA.
//
// Contrato fijado (pos/servicio, sin importar fiscal):
//
//	puerto CuitsFacturables suma SugerenciaTope(ctx, q db.Ejecutor) (SugerenciaTope, error)
//	servicio.SugerenciaTope{CuitSugerido string; Niveles []NivelTopeCuit}
//	servicio.NivelTopeCuit{CUIT string; Nivel string; PorcentajePB *int64}      // Nivel: sin_tope|normal|amarilla|roja|superado; PB nil sin tope
//	servicio.AptitudCobro suma CuitSugerido string ("" = sin sugerido) y TopesMonotributo []NivelTopeCuit (un elemento por CUIT apto)
//	servicio.CuentaAptitud suma CUIT string
//	pos/adaptadores/fiscal.(*Adaptador).SugerenciaTope delega en fiscal/servicio.(*Servicio).SugerenciaTope
//	AptitudCobro no cambia TopeCentavos (es el de RN-09) y nunca consulta ARCA.
package servicio_test

import (
	"fmt"
	"testing"

	fiscalsqlite "pos/backend/internal/fiscal/adaptadores/sqlite"
	"pos/backend/internal/fiscal/certprueba"
	fiscaldominio "pos/backend/internal/fiscal/dominio"
	posfiscal "pos/backend/internal/pos/adaptadores/fiscal"
	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
)

// conTopes cablea el puerto real de fiscal en el pos, categoría C en el CUIT A y un tope de $12.500 para C.
func (e *entornoNC) conTopes() {
	e.t.Helper()
	e.pos.ConFacturacion(posfiscal.Nuevo(e.fsvc), "digitales")
	if _, err := e.base.Escritor().ExecContext(e.t.Context(), `UPDATE cuit_monotributo SET categoria = 'C' WHERE cuit = ?`, cuitPruebaA); err != nil {
		e.t.Fatal(err)
	}
	_, err := e.fsvc.AltaTope(conCaja(e.t), fiscaldominio.TopeMonotributo{Categoria: "C", TopeAnualCentavos: 1_250_000, VigenciaDesde: "2000-01-01"},
		registro.Secreto(pinDuenoPrueba))
	if err != nil {
		e.t.Fatalf("AltaTope: %v", err)
	}
}

// cuitB da de alta el CUIT B (categoría C, PV 2, certificado vigente) con una cuenta de cobro Manual; devuelve su id.
func (e *entornoNC) cuitB() int64 {
	e.t.Helper()
	ctx, f := e.t.Context(), "2026-12-11T15:00:00.000Z"
	if _, err := e.base.Escritor().ExecContext(ctx, `INSERT INTO cuit_monotributo (cuit, razon_social, activo, categoria, punto_venta, created_at, updated_at)
		VALUES (?, 'Almacén B', 1, 'C', 2, ?, ?)`, cuitPruebaB, f, f); err != nil {
		e.t.Fatal(err)
	}
	cif, err := cifrado.NuevoCifrador(cifrado.ClaveAleatoria())
	if err != nil {
		e.t.Fatal(err)
	}
	par, err := certprueba.Generar(cuitPruebaB, e.reloj.Ahora().AddDate(0, 0, 200))
	if err != nil {
		e.t.Fatal(err)
	}
	repo := fiscalsqlite.NuevoRepositorio(e.base, cif)
	if err := e.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		return repo.GuardarCertificado(ctx, tx, cuitPruebaB, par.CertPEM, registro.Secreto(par.ClavePEM), par.NotAfter, e.reloj.Ahora())
	}); err != nil {
		e.t.Fatal(err)
	}
	r, err := e.base.Escritor().ExecContext(ctx, `INSERT INTO cuenta_cobro (cuit, tipo, nombre, admite_transferencia, admite_qr, admite_tarjeta, created_at, updated_at)
		VALUES (?, 'MANUAL', 'Cuenta B', 1, 1, 1, ?, ?)`, cuitPruebaB, f, f)
	if err != nil {
		e.t.Fatal(err)
	}
	id, _ := r.LastInsertId()
	return id
}

// facturaB deja una Factura C de B con CAE por el monto dado (cuelga de la venta dada, sin pago).
func (e *entornoNC) facturaB(venta int64, monto int64) {
	e.t.Helper()
	ctx, f := e.t.Context(), fiscaldominio.FechaCbte(e.reloj.Ahora())
	fecha := f[:4] + "-" + f[4:6] + "-" + f[6:]
	r, err := e.base.Escritor().ExecContext(ctx, `INSERT INTO comprobante_fiscal (venta_id, cuit, punto_venta, tipo_cbte, doc_tipo, doc_nro,
		condicion_iva_receptor, monto_centavos, estado, intentos, created_at, updated_at)
		SELECT ?, ?, 2, 11, 96, '30123456', 5, ?, 'PendienteCAE', 0, created_at, created_at FROM venta WHERE id = ?`, venta, cuitPruebaB, monto, venta)
	if err != nil {
		e.t.Fatal(err)
	}
	id, _ := r.LastInsertId()
	for _, q := range []string{
		fmt.Sprintf(`UPDATE comprobante_fiscal SET numero = 1, fecha_cbte = '%s' WHERE id = %d`, fecha, id),
		fmt.Sprintf(`UPDATE comprobante_fiscal SET estado = 'FacturadaCAE', cae = '70123456780001', cae_vto = '2027-01-10' WHERE id = %d`, id),
	} {
		if _, err := e.base.Escritor().ExecContext(ctx, q); err != nil {
			e.t.Fatal(err)
		}
	}
}

func topeDe(a servicio.AptitudCobro, cuit string) (servicio.NivelTopeCuit, bool) {
	for _, n := range a.TopesMonotributo {
		if n.CUIT == cuit {
			return n, true
		}
	}
	return servicio.NivelTopeCuit{}, false
}

// RF-11 RN-02 RN-16 CP-09: A al 80% ($10.000 de un tope de $12.500) → nivel amarilla; B al 30% → normal; el cobro sugiere B.
// Cada cuenta dice de qué CUIT es; sin topes cargados no hay sugerido; y nada de esto llama a ARCA.
func TestAptitudCobro_CuitSugerido(t *testing.T) { // CP-09
	t.Run("A al 80% y B al 30%: sugiere B", func(t *testing.T) {
		e := nuevoEntornoNC(t, true)
		cuentaB := e.cuitB()
		e.conTopes()
		v := e.ventaFacturada() // A: $10.000 con CAE = 80% de $12.500
		e.facturaB(v.ID, 375_000)
		e.escanear(e.codigo("Yerba", 100_000), 1)

		llamadas, llamadasWSAA := e.wsfe.Llamadas(), e.wsaa.Llamadas()
		a, err := e.pos.AptitudCobro(conCaja(t))
		if err != nil {
			t.Fatal(err)
		}
		if a.CuitSugerido != cuitPruebaB {
			t.Errorf("CuitSugerido = %q; quiero %s (30%%, más margen que A al 80%%)", a.CuitSugerido, cuitPruebaB)
		}
		na, okA := topeDe(a, cuitPruebaA)
		nb, okB := topeDe(a, cuitPruebaB)
		if !okA || na.Nivel != "amarilla" || na.PorcentajePB == nil || *na.PorcentajePB != 8000 {
			t.Errorf("tope de A = %+v (%v); quiero amarilla, 8000 pb", na, okA)
		}
		if !okB || nb.Nivel != "normal" || nb.PorcentajePB == nil || *nb.PorcentajePB != 3000 {
			t.Errorf("tope de B = %+v (%v); quiero normal, 3000 pb", nb, okB)
		}
		porCuenta := map[int64]string{}
		for _, c := range a.Cuentas {
			porCuenta[c.ID] = c.CUIT
			if !c.Apta {
				t.Errorf("cuenta %d no apta; quiero todas aptas (CP-28 sigue igual)", c.ID)
			}
		}
		if porCuenta[e.cuentaT] != cuitPruebaA || porCuenta[cuentaB] != cuitPruebaB {
			t.Errorf("cuentas = %v; quiero cuenta %d de A y cuenta %d de B", porCuenta, e.cuentaT, cuentaB)
		}
		if a.TopeCentavos != 0 {
			t.Errorf("TopeCentavos = %d; sigue siendo el de RN-09 (0 en este arnés)", a.TopeCentavos)
		}
		if n := e.wsfe.Llamadas(); n != llamadas {
			t.Errorf("llamadas al WSFE falso = %d → %d; AptitudCobro nunca consulta ARCA", llamadas, n)
		}
		if n := e.wsaa.Llamadas(); n != llamadasWSAA {
			t.Errorf("llamadas al WSAA falso = %d → %d; AptitudCobro nunca pide TA", llamadasWSAA, n)
		}
	})

	t.Run("sin topes cargados: sin sugerido y sin porcentaje", func(t *testing.T) {
		e := nuevoEntornoNC(t, true)
		e.cuitB()
		e.pos.ConFacturacion(posfiscal.Nuevo(e.fsvc), "digitales")
		e.escanear(e.codigo("Yerba", 100_000), 1)
		a, err := e.pos.AptitudCobro(conCaja(t))
		if err != nil {
			t.Fatal(err)
		}
		if a.CuitSugerido != "" {
			t.Errorf("CuitSugerido = %q; quiero vacío (vuelve el orden actual)", a.CuitSugerido)
		}
		for _, c := range []string{cuitPruebaA, cuitPruebaB} {
			if n, ok := topeDe(a, c); !ok || n.Nivel != "sin_tope" || n.PorcentajePB != nil {
				t.Errorf("tope de %s = %+v (%v); quiero sin_tope y sin porcentaje", c, n, ok)
			}
		}
	})
}

// RN-02 y arrastre de T-PC3-07: una devolución con sin_nota_credito no cambia el acumulado (ese pago no tenía factura con
// CAE); una devolución con NC lo baja recién con el CAE de la NC.
func TestDevolucionSinNC_NoCambiaAcumulado(t *testing.T) {
	e := nuevoEntornoNC(t, true)
	e.conTopes()
	acumulado := func() (facturado, enTramite dinero.Centavos) {
		t.Helper()
		r, err := e.fsvc.ResumenTopes(conCaja(t))
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range r.Cuits {
			if c.CUIT == cuitPruebaA {
				return c.Facturado, c.EnTramite
			}
		}
		t.Fatal("el resumen no trae el CUIT A")
		return 0, 0
	}

	a, b := itemNC{"Aceite", 600_000}, itemNC{"Yerba", 400_000}
	v := e.vender([]itemNC{a, b}, e.transfEn(e.cuentaT, 600_000), e.transfEn(e.cuenta2, 400_000))
	// El pago de $4.000 quedó sin factura: su comprobante se descartó (RechazadaARCA → Descartado).
	pago2 := int64(e.contar(`SELECT id FROM pago WHERE venta_id = ? AND cuenta_cobro_id = ?`, v.ID, e.cuenta2))
	for _, q := range []string{
		`INSERT INTO comprobante_fiscal (venta_id, pago_id, cuit, punto_venta, tipo_cbte, doc_tipo, doc_nro, condicion_iva_receptor, monto_centavos,
			estado, intentos, created_at, updated_at) SELECT venta_id, id, '20123456786', 1, 11, 96, '30123456', 5, 400000, 'PendienteCAE', 0, created_at, created_at
			FROM pago WHERE id = ?`,
		`UPDATE comprobante_fiscal SET estado = 'RechazadaARCA' WHERE pago_id = ?`,
		`UPDATE comprobante_fiscal SET estado = 'Descartado' WHERE pago_id = ?`,
	} {
		if _, err := e.base.Escritor().ExecContext(t.Context(), q, pago2); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	e.drenar()
	if f, p := acumulado(); f != 600_000 || p != 0 {
		t.Fatalf("antes de devolver: facturado %d, en trámite %d; quiero 600000 y 0 (la descartada no cuenta)", f, p)
	}

	res := e.debeDevolver(servicio.DevolverVentaPedido{VentaID: v.ID, Items: item(v.Items[1]),
		Tramos: []dominio.TramoDevolucion{{Medio: dominio.MedioTransferencia, MontoCentavos: 400_000, SinNotaCredito: true}}})
	if len(res.NotasCredito) != 0 {
		t.Fatalf("NC = %+v; quiero ninguna", res.NotasCredito)
	}
	e.drenar()
	if f, p := acumulado(); f != 600_000 || p != 0 {
		t.Errorf("tras devolver sin NC: facturado %d, en trámite %d; quiero 600000 y 0 (sin cambios)", f, p)
	}

	// Con NC: la reserva no resta mientras la NC está pendiente; con el CAE sí.
	e.debeDevolver(servicio.DevolverVentaPedido{VentaID: v.ID, Items: item(v.Items[0])})
	if f, _ := acumulado(); f != 600_000 {
		t.Errorf("con la NC pendiente: facturado %d; quiero 600000 (resta recién con el CAE)", f)
	}
	e.drenar()
	if f, p := acumulado(); f != 0 || p != 0 {
		t.Errorf("con la NC con CAE: facturado %d, en trámite %d; quiero 0 y 0", f, p)
	}
}
