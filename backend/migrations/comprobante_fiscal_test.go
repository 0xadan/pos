// T-PC3-03 tanda T1: migración 0019_comprobante_fiscal.sql (tabla comprobante_fiscal, 7.2 sin error_codigo).
// Restricciones de datos: único número por serie (cuit, punto_venta, tipo_cbte), a lo sumo un número en vuelo
// por serie, solo agregado, grafo de 7.4, CHECK de origen y UNIQUE(pago_id) para tipo 11 no descartado.
// Supuesto de formato: fecha_cbte y cae_vto como 'AAAA-MM-DD' (tipo date de 7.2).
package migrations_test

import (
	"fmt"
	"strings"
	"testing"

	"pos/backend/internal/shared/db"
)

const (
	fecha  = "2026-11-29"
	fechaV = "2026-12-09"
	cuitA  = "20123456786"
	cuitB  = "20123456787"
)

type fixtureCF struct {
	t      *testing.T
	b      *db.Base
	turno  int64
	ventas []int64
	n      int64 // contador de pagos
	nNC    int   // contador de números de NC (serie 13)
}

func nuevoFixtureCF(t *testing.T) *fixtureCF {
	t.Helper()
	b := abrir(t)
	usuario := nuevoUsuario(t, b)
	caja := cajaPC(t, b)
	turno := nuevoTurno(t, b, usuario, caja, 0, ahora)
	f := &fixtureCF{t: t, b: b, turno: turno}
	for i := int64(1); i <= 3; i++ {
		f.ventas = append(f.ventas, nuevaVenta(t, b, i, turno, usuario, caja, "Confirmada"))
	}
	for _, c := range []string{cuitA, cuitB} {
		debeAndar(t, b, `INSERT INTO cuit_monotributo (cuit, razon_social, created_at, updated_at) VALUES (?, 'Almacén', ?, ?)`, c, ahora, ahora)
	}
	return f
}

// pago crea un pago digital nuevo (de la venta 0).
func (f *fixtureCF) pago() int64 {
	f.t.Helper()
	f.n++
	return debeAndar(f.t, f.b, `INSERT INTO pago (venta_id, turno_id, medio, monto_centavos, created_at)
		VALUES (?, ?, 'TRANSFERENCIA', 150000, ?)`, f.ventas[0], f.turno, ahora)
}

func (f *fixtureCF) cobroRecibido() int64 {
	f.t.Helper()
	f.n++
	cta := debeAndar(f.t, f.b, `INSERT INTO cuenta_cobro (cuit, tipo, nombre, token_cifrado, mp_user_id, admite_transferencia, created_at, updated_at)
		VALUES (?, 'MP', ?, 'v1:a', ?, 1, ?, ?)`, cuitA, fmt.Sprintf("MP %d", f.n), fmt.Sprintf("%d", 2000+f.n), ahora, ahora)
	return debeAndar(f.t, f.b, `INSERT INTO cobro_recibido (cuenta_cobro_id, id_externo, monto_centavos, fecha_pago, tipo, estado, created_at)
		VALUES (?, ?, 150000, ?, 'TRANSFERENCIA_CVU', 'Recibido', ?)`, cta, fmt.Sprintf("mp:%d", 9000+f.n), ahora, ahora)
}

// insertar arma un comprobante PendienteCAE válido (venta 0 + pago nuevo, serie cuitA/1/11) y pisa con cols.
func (f *fixtureCF) insertar(cols m) (int64, error) {
	f.t.Helper()
	datos := m{
		"venta_id": f.ventas[0], "pago_id": f.pago(), "cuit": cuitA, "punto_venta": 1, "tipo_cbte": 11,
		"doc_tipo": 99, "doc_nro": "0", "condicion_iva_receptor": 5, "monto_centavos": 150000,
		"estado": "PendienteCAE", "intentos": 0, "created_at": ahora, "updated_at": ahora,
	}
	for k, v := range cols {
		if v == nil {
			delete(datos, k)
		} else {
			datos[k] = v
		}
	}
	var nombres, marcas string
	var args []any
	for k, v := range datos {
		if nombres != "" {
			nombres += ", "
			marcas += ", "
		}
		nombres += k
		marcas += "?"
		args = append(args, v)
	}
	r, err := f.b.Escritor().ExecContext(f.t.Context(), "INSERT INTO comprobante_fiscal ("+nombres+") VALUES ("+marcas+")", args...)
	if err != nil {
		return 0, err
	}
	id, _ := r.LastInsertId()
	return id, nil
}

func (f *fixtureCF) debeInsertar(cols m) int64 {
	f.t.Helper()
	id, err := f.insertar(cols)
	if err != nil {
		f.t.Fatalf("insertar %v: %v", cols, err)
	}
	return id
}

func (f *fixtureCF) actualizar(id int64, cols m) error {
	f.t.Helper()
	var sets string
	var args []any
	for k, v := range cols {
		if sets != "" {
			sets += ", "
		}
		sets += k + " = ?"
		args = append(args, v)
	}
	return exec(f.t, f.b, "UPDATE comprobante_fiscal SET "+sets+" WHERE id = ?", append(args, id)...)
}

func (f *fixtureCF) debeActualizar(id int64, cols m) {
	f.t.Helper()
	if err := f.actualizar(id, cols); err != nil {
		f.t.Fatalf("actualizar %v: %v", cols, err)
	}
}

// numeroEnVuelo guarda el número antes de enviar (NULL→N, fecha congelada).
func (f *fixtureCF) numeroEnVuelo(id int64, n int) {
	f.t.Helper()
	f.debeActualizar(id, m{"numero": n, "fecha_cbte": fecha})
}

// facturar pasa a FacturadaCAE con número y CAE (número ya guardado o no).
func (f *fixtureCF) facturar(id int64, n int) {
	f.t.Helper()
	var guardado bool
	if err := f.b.Lector().QueryRowContext(f.t.Context(), "SELECT numero IS NOT NULL FROM comprobante_fiscal WHERE id = ?", id).Scan(&guardado); err != nil {
		f.t.Fatal(err)
	}
	if !guardado { // el número se guarda antes de enviar (PendienteCAE) y recién después se factura
		f.numeroEnVuelo(id, n)
	}
	f.debeActualizar(id, m{"estado": "FacturadaCAE", "numero": n, "fecha_cbte": fecha, "cae": fmt.Sprintf("7000000000%04d", n), "cae_vto": fechaV})
}

// llegarA lleva un comprobante nuevo al estado pedido por un camino válido de 7.4.
func (f *fixtureCF) llegarA(estado string, n int) int64 {
	f.t.Helper()
	id := f.debeInsertar(m{"cuit": cuitB, "punto_venta": 9})
	switch estado {
	case "PendienteCAE":
	case "FacturadaCAE":
		f.facturar(id, n)
	case "RechazadaARCA":
		f.debeActualizar(id, m{"estado": "RechazadaARCA"})
	case "Descartado":
		f.debeActualizar(id, m{"estado": "RechazadaARCA"})
		f.debeActualizar(id, m{"estado": "Descartado"})
	case "ConNCParcial": // 0025: pasa a ConNCParcial solo con NC con CAE por menos que el monto
		f.facturar(id, n)
		f.ncFacturada(id, 50000)
		f.debeActualizar(id, m{"estado": "ConNCParcial"})
	case "AnuladaConNC": // 0025: pasa a AnuladaConNC solo con NC con CAE que suman el monto
		f.facturar(id, n)
		f.ncFacturada(id, 150000)
		f.debeActualizar(id, m{"estado": "AnuladaConNC"})
	default:
		f.t.Fatalf("estado desconocido %s", estado)
	}
	return id
}

// nc inserta una Nota de Crédito (tipo 13) PendienteCAE contra la factura dada: copia CUIT, PV y venta del asociado
// y no lleva pago (T-PC3-07, 0025). cols pisa lo demás.
func (f *fixtureCF) nc(asociado int64, monto int, cols m) (int64, error) {
	f.t.Helper()
	var cuit string
	var pv, venta int64
	if err := f.b.Lector().QueryRowContext(f.t.Context(),
		"SELECT cuit, punto_venta, venta_id FROM comprobante_fiscal WHERE id = ?", asociado).Scan(&cuit, &pv, &venta); err != nil {
		f.t.Fatal(err)
	}
	datos := m{"tipo_cbte": 13, "pago_id": nil, "cbte_asociado_id": asociado, "cuit": cuit, "punto_venta": pv,
		"venta_id": venta, "monto_centavos": monto}
	for k, v := range cols {
		datos[k] = v
	}
	return f.insertar(datos)
}

// ncFacturada inserta una NC y la lleva a FacturadaCAE (número propio de la serie 13).
func (f *fixtureCF) ncFacturada(asociado int64, monto int) int64 {
	f.t.Helper()
	id, err := f.nc(asociado, monto, nil)
	if err != nil {
		f.t.Fatalf("NC de %d por %d: %v", asociado, monto, err)
	}
	f.nNC++
	f.facturar(id, f.nNC)
	return id
}

// T-PC3-03 migración 0019 aplicada.
func TestComprobanteFiscal_Migracion0019(t *testing.T) {
	b := abrir(t)
	if n := contar(t, b, "SELECT count(*) FROM schema_migraciones WHERE version = 19 AND nombre = '0019_comprobante_fiscal.sql'"); n != 1 {
		t.Fatal("falta 0019_comprobante_fiscal.sql en schema_migraciones")
	}
	if n := contar(t, b, "SELECT count(*) FROM pragma_table_info('comprobante_fiscal') WHERE name = 'error_codigo'"); n != 0 {
		t.Error("comprobante_fiscal no lleva error_codigo (v2)")
	}
	for _, c := range []string{"id", "venta_id", "cobro_recibido_id", "pago_id", "cuit", "punto_venta", "tipo_cbte", "numero", "fecha_cbte",
		"doc_tipo", "doc_nro", "condicion_iva_receptor", "monto_centavos", "cae", "cae_vto", "cbte_asociado_id", "estado", "entrega",
		"intentos", "request_xml", "response_xml", "created_at", "updated_at"} {
		if n := contar(t, b, "SELECT count(*) FROM pragma_table_info('comprobante_fiscal') WHERE name = ?", c); n != 1 {
			t.Errorf("falta la columna %s", c)
		}
	}
}

// RN-10 CP-24 @PC-3: un número por serie (cuit, punto_venta, tipo_cbte), nunca repetido.
func TestComprobanteFiscal_UnicoNumeroPorSerie(t *testing.T) {
	f := nuevoFixtureCF(t)
	a := f.debeInsertar(m{})
	f.facturar(a, 5)

	t.Run("mismo número en la misma serie", func(t *testing.T) {
		otro := f.debeInsertar(m{})
		if err := f.actualizar(otro, m{"numero": 5, "fecha_cbte": fecha}); err == nil {
			t.Error("aceptó el número 5 repetido en la serie")
		}
	})
	t.Run("mismo número en otro punto de venta, otro CUIT u otro tipo", func(t *testing.T) {
		for nombre, cols := range map[string]m{
			"otro PV":   {"punto_venta": 2},
			"otro CUIT": {"cuit": cuitB},
			"otro tipo": {"tipo_cbte": 13},
		} {
			var id int64
			if cols["tipo_cbte"] == 13 { // 0025: la NC cuelga de una factura facturada
				id, _ = f.nc(a, 1000, nil)
			} else {
				id = f.debeInsertar(cols)
			}
			if err := f.actualizar(id, m{"numero": 5, "fecha_cbte": fecha}); err != nil {
				t.Errorf("%s: rechazó el número 5: %v", nombre, err)
			}
		}
	})
	t.Run("varios sin número conviven", func(t *testing.T) {
		f.debeInsertar(m{})
		f.debeInsertar(m{})
	})
	t.Run("insertar con número repetido", func(t *testing.T) {
		if _, err := f.insertar(m{"numero": 5, "fecha_cbte": fecha}); err == nil {
			t.Error("aceptó INSERT con el número 5 repetido")
		}
	})
	t.Run("números correlativos facturados", func(t *testing.T) {
		b := f.debeInsertar(m{})
		f.facturar(b, 6)
		c := f.debeInsertar(m{})
		f.facturar(c, 7)
	})
}

// RN-10 CP-24 v2.5: a lo sumo un número en vuelo (numero NOT NULL, cae NULL, PendienteCAE) por serie.
func TestComprobanteFiscal_UnNumeroEnVueloPorSerie(t *testing.T) {
	f := nuevoFixtureCF(t)
	base := f.debeInsertar(m{}) // 0025: las NC de abajo cuelgan de una factura facturada
	f.facturar(base, 1)
	a := f.debeInsertar(m{})
	f.numeroEnVuelo(a, 10)

	otro := f.debeInsertar(m{})
	if err := f.actualizar(otro, m{"numero": 11, "fecha_cbte": fecha}); err == nil {
		t.Error("aceptó un segundo número en vuelo en la misma serie")
	}
	if _, err := f.insertar(m{"numero": 11, "fecha_cbte": fecha}); err == nil {
		t.Error("aceptó INSERT de un segundo número en vuelo en la misma serie")
	}
	// Otra serie en paralelo: permitido.
	for _, cols := range []m{{"punto_venta": 2}, {"cuit": cuitB}, {"tipo_cbte": 13}} {
		var id int64
		if cols["tipo_cbte"] == 13 {
			id, _ = f.nc(base, 1000, nil)
		} else {
			id = f.debeInsertar(cols)
		}
		if err := f.actualizar(id, m{"numero": 11, "fecha_cbte": fecha}); err != nil {
			t.Errorf("otra serie %v: %v", cols, err)
		}
	}
	// Al facturarse el primero, la serie se libera.
	f.facturar(a, 10)
	if err := f.actualizar(otro, m{"numero": 11, "fecha_cbte": fecha}); err != nil {
		t.Errorf("con el 10 facturado, el 11 en vuelo debería poder: %v", err)
	}
}

// RN-10 registros: solo agregado y columnas inmutables.
func TestComprobanteFiscal_SoloAgregado(t *testing.T) {
	f := nuevoFixtureCF(t)
	vuelo := f.debeInsertar(m{})
	f.numeroEnVuelo(vuelo, 20)
	fact := f.debeInsertar(m{"punto_venta": 2})
	f.facturar(fact, 30)

	t.Run("DELETE", func(t *testing.T) {
		for _, id := range []int64{vuelo, fact} {
			if exec(t, f.b, "DELETE FROM comprobante_fiscal WHERE id = ?", id) == nil {
				t.Errorf("borró el comprobante %d", id)
			}
		}
	})
	t.Run("INSERT OR REPLACE", func(t *testing.T) {
		err := exec(t, f.b, `INSERT OR REPLACE INTO comprobante_fiscal (id, venta_id, pago_id, cuit, punto_venta, tipo_cbte, doc_tipo, doc_nro,
			condicion_iva_receptor, monto_centavos, estado, intentos, created_at, updated_at)
			VALUES (?, ?, ?, ?, 2, 11, 99, '0', 5, 1, 'PendienteCAE', 0, ?, ?)`, fact, f.ventas[0], f.pago(), cuitA, ahora, ahora)
		if err == nil {
			t.Error("REPLACE aceptado")
		}
		if n := contar(t, f.b, "SELECT count(*) FROM comprobante_fiscal WHERE id = ? AND numero = 30 AND cae IS NOT NULL", fact); n != 1 {
			t.Error("el REPLACE pisó la fila")
		}
	})
	t.Run("cambiar un número ya guardado", func(t *testing.T) {
		if f.actualizar(vuelo, m{"numero": 21}) == nil {
			t.Error("cambió N→M en vuelo")
		}
		if f.actualizar(fact, m{"numero": 31}) == nil {
			t.Error("cambió N→M en un facturado")
		}
	})
	t.Run("cambiar cae o cae_vto", func(t *testing.T) {
		if f.actualizar(fact, m{"cae": "70000000009999"}) == nil {
			t.Error("cambió el CAE")
		}
		if f.actualizar(fact, m{"cae_vto": "2027-01-01"}) == nil {
			t.Error("cambió el vencimiento del CAE")
		}
		if f.actualizar(fact, m{"cae": nil}) == nil {
			t.Error("borró el CAE")
		}
	})
	t.Run("columnas de origen inmutables", func(t *testing.T) {
		a := f.debeInsertar(m{"venta_id": f.ventas[0]})
		c := f.debeInsertar(m{"venta_id": nil, "cobro_recibido_id": f.cobroRecibido()})
		cambios := []struct {
			nombre string
			id     int64
			cols   m
		}{
			{"venta_id", a, m{"venta_id": f.ventas[1]}},
			{"pago_id", a, m{"pago_id": f.pago()}},
			{"cuit", a, m{"cuit": cuitB}},
			{"punto_venta", a, m{"punto_venta": 3}},
			{"tipo_cbte", a, m{"tipo_cbte": 13}},
			{"cobro_recibido_id", c, m{"cobro_recibido_id": f.cobroRecibido()}},
		}
		for _, x := range cambios {
			if f.actualizar(x.id, x.cols) == nil {
				t.Errorf("cambió %s", x.nombre)
			}
		}
	})
	t.Run("lo que sí se actualiza", func(t *testing.T) {
		f.debeActualizar(vuelo, m{"intentos": 1, "request_xml": "<a/>", "response_xml": "<b/>", "updated_at": luego})
		f.debeActualizar(fact, m{"entrega": "DIGITAL", "updated_at": luego})
	})
}

// RN-10 v2.5: N→NULL solo si el mismo UPDATE pasa a RechazadaARCA con fecha_cbte NULL.
func TestComprobanteFiscal_LiberarNumeroSoloConRechazo(t *testing.T) {
	f := nuevoFixtureCF(t)

	t.Run("N→NULL suelto", func(t *testing.T) {
		id := f.debeInsertar(m{})
		f.numeroEnVuelo(id, 40)
		if f.actualizar(id, m{"numero": nil}) == nil {
			t.Error("liberó el número sin rechazo")
		}
		if f.actualizar(id, m{"numero": nil, "fecha_cbte": nil}) == nil {
			t.Error("liberó el número sin cambiar a RechazadaARCA")
		}
	})
	t.Run("rechazo que deja la fecha", func(t *testing.T) {
		id := f.debeInsertar(m{"punto_venta": 2})
		f.numeroEnVuelo(id, 41)
		if f.actualizar(id, m{"estado": "RechazadaARCA", "numero": nil}) == nil {
			t.Error("liberó el número y dejó fecha_cbte")
		}
	})
	t.Run("rechazo que libera número y fecha", func(t *testing.T) {
		id := f.debeInsertar(m{"punto_venta": 3})
		f.numeroEnVuelo(id, 42)
		f.debeActualizar(id, m{"estado": "RechazadaARCA", "numero": nil, "fecha_cbte": nil, "response_xml": "<r/>"})
		// El número liberado puede reusarse en la serie.
		otro := f.debeInsertar(m{"punto_venta": 3})
		f.facturar(otro, 42)
	})
	t.Run("facturado nunca libera", func(t *testing.T) {
		id := f.debeInsertar(m{"punto_venta": 4})
		f.facturar(id, 43)
		if f.actualizar(id, m{"estado": "RechazadaARCA", "numero": nil, "fecha_cbte": nil}) == nil {
			t.Error("liberó el número de un facturado")
		}
	})
}

// 7.4: FacturadaCAE exige numero y cae.
func TestComprobanteFiscal_FacturadaExigeNumeroYCAE(t *testing.T) {
	f := nuevoFixtureCF(t)
	for nombre, cols := range map[string]m{
		"sin número ni CAE": {"estado": "FacturadaCAE"},
		"sin CAE":           {"estado": "FacturadaCAE", "numero": 50, "fecha_cbte": fecha},
		"sin número":        {"estado": "FacturadaCAE", "cae": "70000000000050", "cae_vto": fechaV},
	} {
		id := f.debeInsertar(m{})
		if f.actualizar(id, cols) == nil {
			t.Errorf("%s: pasó a FacturadaCAE", nombre)
		}
		if n := contar(t, f.b, "SELECT count(*) FROM comprobante_fiscal WHERE id = ? AND estado = 'PendienteCAE'", id); n != 1 {
			t.Errorf("%s: el estado cambió", nombre)
		}
	}
	// El número ya guardado (en vuelo) + CAE alcanza.
	id := f.debeInsertar(m{"punto_venta": 2})
	f.numeroEnVuelo(id, 51)
	f.debeActualizar(id, m{"estado": "FacturadaCAE", "cae": "70000000000051", "cae_vto": fechaV})
	if _, err := f.insertar(m{"estado": "FacturadaCAE", "punto_venta": 3}); err == nil {
		t.Error("INSERT directo en FacturadaCAE sin número ni CAE")
	}
}

// 7.4: grafo de transiciones del comprobante.
func TestComprobanteFiscal_TransicionesEstado(t *testing.T) {
	estados := []string{"PendienteCAE", "FacturadaCAE", "RechazadaARCA", "Descartado", "ConNCParcial", "AnuladaConNC"}
	permitidas := map[[2]string]bool{
		{"PendienteCAE", "FacturadaCAE"}:  true,
		{"PendienteCAE", "RechazadaARCA"}: true,
		{"RechazadaARCA", "PendienteCAE"}: true,
		{"RechazadaARCA", "Descartado"}:   true,
		{"FacturadaCAE", "ConNCParcial"}:  true,
		{"ConNCParcial", "ConNCParcial"}:  true,
		{"FacturadaCAE", "AnuladaConNC"}:  true,
		{"ConNCParcial", "AnuladaConNC"}:  true,
	}
	f := nuevoFixtureCF(t)
	n := 100
	for _, desde := range estados {
		for _, hasta := range estados {
			if desde == hasta && !permitidas[[2]string{desde, hasta}] {
				continue
			}
			n++
			t.Run(desde+"->"+hasta, func(t *testing.T) {
				id := f.llegarA(desde, n)
				cols := m{"estado": hasta}
				// 0025: la factura solo pasa a ConNCParcial/AnuladaConNC si sus NC con CAE lo justifican.
				if (desde == "FacturadaCAE" || desde == "ConNCParcial") && desde != hasta {
					switch {
					case hasta == "ConNCParcial":
						f.ncFacturada(id, 50000)
					case hasta == "AnuladaConNC" && desde == "FacturadaCAE":
						f.ncFacturada(id, 150000)
					case hasta == "AnuladaConNC":
						f.ncFacturada(id, 100000)
					}
				}
				if desde == "PendienteCAE" && hasta == "FacturadaCAE" {
					f.numeroEnVuelo(id, n) // el número se guarda antes de enviar
					cols = m{"estado": hasta, "cae": "70000000000100", "cae_vto": fechaV}
				}
				err := f.actualizar(id, cols)
				if permitidas[[2]string{desde, hasta}] && err != nil {
					t.Errorf("rechazó una transición válida: %v", err)
				}
				if !permitidas[[2]string{desde, hasta}] && err == nil {
					t.Errorf("aceptó %s -> %s, que no está en 7.4", desde, hasta)
				}
			})
		}
	}
	t.Run("estado inexistente", func(t *testing.T) {
		if _, err := f.insertar(m{"estado": "Inventado"}); err == nil {
			t.Error("aceptó un estado inexistente")
		}
		if f.actualizar(f.llegarA("PendienteCAE", 0), m{"estado": "Inventado"}) == nil {
			t.Error("aceptó pasar a un estado inexistente")
		}
	})
}

// 7.2 CHECK de origen (v2.1): no ambos venta_id y cobro_recibido_id; al menos uno de venta_id, cobro_recibido_id o pago_id.
func TestComprobanteFiscal_Origen(t *testing.T) {
	f := nuevoFixtureCF(t)
	cobro := f.cobroRecibido()
	casos := []struct {
		nombre string
		cols   m
		ok     bool
	}{
		{"venta y pago", m{}, true},
		{"solo venta", m{"pago_id": nil}, true}, // efectivo facturado con C: pago_id NULL
		{"cobro recibido y pago", m{"venta_id": nil, "cobro_recibido_id": cobro}, true},
		{"solo pago (cuenta corriente, CP-47)", m{"venta_id": nil}, true},
		{"venta y cobro recibido a la vez", m{"cobro_recibido_id": cobro}, false},
		{"ni venta, ni cobro, ni pago", m{"venta_id": nil, "pago_id": nil}, false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			_, err := f.insertar(c.cols)
			if c.ok && err != nil {
				t.Errorf("rechazó un origen válido: %v", err)
			}
			if !c.ok && err == nil {
				t.Error("aceptó un origen inválido")
			}
		})
	}
	t.Run("FK inexistentes", func(t *testing.T) {
		if _, err := f.insertar(m{"venta_id": 99999}); err == nil {
			t.Error("aceptó una venta inexistente")
		}
		if _, err := f.insertar(m{"pago_id": 99999}); err == nil {
			t.Error("aceptó un pago inexistente")
		}
		if _, err := f.insertar(m{"cuit": "20999999990"}); err == nil {
			t.Error("aceptó un CUIT inexistente")
		}
	})
}

// 7.2: tipo 11 (Factura C) o 13 (NC C) y monto positivo.
func TestComprobanteFiscal_TipoYMonto(t *testing.T) {
	f := nuevoFixtureCF(t)
	base := f.debeInsertar(m{}) // 0025: la NC cuelga de una factura facturada
	f.facturar(base, 1)
	if _, err := f.insertar(m{"tipo_cbte": 11}); err != nil {
		t.Errorf("tipo 11 rechazado: %v", err)
	}
	if _, err := f.nc(base, 1000, nil); err != nil {
		t.Errorf("tipo 13 rechazado: %v", err)
	}
	for _, tipo := range []int{0, 1, 6, 12, 15} {
		if _, err := f.insertar(m{"tipo_cbte": tipo}); err == nil {
			t.Errorf("aceptó el tipo %d", tipo)
		}
	}
	if _, err := f.insertar(m{"monto_centavos": 1}); err != nil {
		t.Errorf("monto 1 centavo rechazado: %v", err)
	}
	for _, monto := range []int{0, -1, -150000} {
		if _, err := f.insertar(m{"monto_centavos": monto}); err == nil {
			t.Errorf("aceptó monto %d", monto)
		}
	}
}

// RN-04 (solo restricción de datos, v2.7): un pago, una factura tipo 11 no descartada.
func TestComprobanteFiscal_UnPagoUnaFactura(t *testing.T) {
	f := nuevoFixtureCF(t)
	pago := f.pago()
	primera := f.debeInsertar(m{"pago_id": pago})

	t.Run("segunda factura del mismo pago", func(t *testing.T) {
		if _, err := f.insertar(m{"pago_id": pago}); err == nil {
			t.Error("aceptó dos facturas tipo 11 para el mismo pago")
		}
		if _, err := f.insertar(m{"pago_id": pago, "punto_venta": 2}); err == nil {
			t.Error("aceptó otra factura del mismo pago en otro punto de venta")
		}
	})
	t.Run("la NC de esa factura sí (0025: sin pago_id, cuelga de la venta)", func(t *testing.T) {
		base := f.debeInsertar(m{})
		f.facturar(base, 70)
		if _, err := f.nc(base, 1000, nil); err != nil {
			t.Errorf("rechazó la NC de la factura: %v", err)
		}
	})
	t.Run("sin pago (efectivo con C) una por venta (índice de 0020, T-PC3-04)", func(t *testing.T) {
		f.debeInsertar(m{"pago_id": nil})
		f.debeInsertar(m{"pago_id": nil, "venta_id": f.ventas[1]})
	})
	t.Run("descartada libera el pago", func(t *testing.T) {
		f.debeActualizar(primera, m{"estado": "RechazadaARCA"})
		f.debeActualizar(primera, m{"estado": "Descartado"})
		if _, err := f.insertar(m{"pago_id": pago}); err != nil {
			t.Errorf("con la primera descartada, rechazó la nueva factura: %v", err)
		}
	})
	t.Run("rechazada sigue ocupando el pago", func(t *testing.T) {
		p := f.pago()
		id := f.debeInsertar(m{"pago_id": p})
		f.debeActualizar(id, m{"estado": "RechazadaARCA"})
		if _, err := f.insertar(m{"pago_id": p}); err == nil {
			t.Error("aceptó una segunda factura con la primera rechazada (no descartada)")
		}
	})
}

// RN-10, 7.2 (revisión F4): con número o CAE, lo que se envió a ARCA no cambia.
func TestComprobanteFiscal_DatosEnviadosInmutables(t *testing.T) {
	f := nuevoFixtureCF(t)
	cambios := m{"monto_centavos": 999, "doc_tipo": 80, "doc_nro": "20111111112", "condicion_iva_receptor": 1}
	t.Run("sin número ni CAE se pueden corregir", func(t *testing.T) {
		id := f.debeInsertar(m{"punto_venta": 5})
		for k, v := range cambios {
			f.debeActualizar(id, m{k: v})
		}
	})
	t.Run("con número en vuelo no cambian", func(t *testing.T) {
		id := f.debeInsertar(m{"punto_venta": 6})
		f.numeroEnVuelo(id, 50)
		for k, v := range cambios {
			if f.actualizar(id, m{k: v}) == nil {
				t.Errorf("cambió %s con número guardado", k)
			}
		}
	})
	t.Run("con CAE no cambian", func(t *testing.T) {
		id := f.debeInsertar(m{"punto_venta": 7})
		f.facturar(id, 51)
		for k, v := range cambios {
			if f.actualizar(id, m{k: v}) == nil {
				t.Errorf("cambió %s con CAE", k)
			}
		}
	})
	t.Run("cbte_asociado_id con número no cambia", func(t *testing.T) {
		base := f.debeInsertar(m{"punto_venta": 8})
		f.facturar(base, 52)
		id, _ := f.nc(base, 1000, nil)
		f.debeActualizar(id, m{"cbte_asociado_id": base}) // sin número: se puede
		f.numeroEnVuelo(id, 1)
		if f.actualizar(id, m{"cbte_asociado_id": nil}) == nil {
			t.Error("cambió cbte_asociado_id con número guardado")
		}
	})
}

// RN-10 (revisión F4): el número se asigna solo a un PendienteCAE, y un rechazado no conserva número.
func TestComprobanteFiscal_NumeroSoloEnPendiente(t *testing.T) {
	f := nuevoFixtureCF(t)
	t.Run("NULL→N junto con FacturadaCAE", func(t *testing.T) {
		id := f.debeInsertar(m{"punto_venta": 10})
		if f.actualizar(id, m{"estado": "FacturadaCAE", "numero": 1, "fecha_cbte": fecha, "cae": "70000000000001", "cae_vto": fechaV}) == nil {
			t.Error("asignó el número saltando PendienteCAE")
		}
	})
	t.Run("NULL→N junto con RechazadaARCA", func(t *testing.T) {
		id := f.debeInsertar(m{"punto_venta": 11})
		if f.actualizar(id, m{"estado": "RechazadaARCA", "numero": 1, "fecha_cbte": fecha}) == nil {
			t.Error("dejó un rechazado con número")
		}
	})
	t.Run("RechazadaARCA con número", func(t *testing.T) {
		if _, err := f.insertar(m{"punto_venta": 12, "estado": "RechazadaARCA", "numero": 1, "fecha_cbte": fecha}); err == nil {
			t.Error("insertó un rechazado con número")
		}
	})
}

// RN-10: el CHECK `estado <> 'RechazadaARCA' OR numero IS NULL` frena un rechazado con número,
// por INSERT directo o por UPDATE (se prueba que el error sea del CHECK y no de otro trigger).
func TestComprobanteFiscal_CheckRechazadaSinNumero(t *testing.T) {
	f := nuevoFixtureCF(t)
	chequeo := func(t *testing.T, err error) {
		t.Helper()
		if err == nil {
			t.Fatal("aceptó una RechazadaARCA con número")
		}
		if !strings.Contains(strings.ToUpper(err.Error()), "CHECK") {
			t.Errorf("error = %v; quiero error de CHECK", err)
		}
	}
	t.Run("INSERT (lo frena antes el trigger de alta; igual se rechaza)", func(t *testing.T) {
		if _, err := f.insertar(m{"punto_venta": 20, "estado": "RechazadaARCA", "numero": 5}); err == nil {
			t.Fatal("aceptó una RechazadaARCA con número")
		}
	})
	t.Run("UPDATE sin pasar por la liberación", func(t *testing.T) {
		id := f.debeInsertar(m{"punto_venta": 21})
		f.numeroEnVuelo(id, 6)
		chequeo(t, f.actualizar(id, m{"estado": "RechazadaARCA"}))
	})
}

// T-PC3-08 camino de corrección: número en vuelo, rechazo que libera, se corrigen doc y monto
// y vuelve a PendienteCAE sin datos de envío.
func TestComprobanteFiscal_CorregirTrasRechazo_TPC308(t *testing.T) {
	f := nuevoFixtureCF(t)
	id := f.debeInsertar(m{"punto_venta": 22})
	f.numeroEnVuelo(id, 50)
	f.debeActualizar(id, m{"estado": "RechazadaARCA", "numero": nil, "fecha_cbte": nil, "response_xml": "<r/>"})
	f.debeActualizar(id, m{"doc_tipo": 96, "doc_nro": "30111222", "monto_centavos": 160000})
	f.debeActualizar(id, m{"estado": "PendienteCAE"})
	var estado string
	var numero, fechaCbte any
	var doc string
	var monto int64
	err := f.b.Lector().QueryRowContext(t.Context(),
		"SELECT estado, numero, fecha_cbte, doc_nro, monto_centavos FROM comprobante_fiscal WHERE id = ?", id).
		Scan(&estado, &numero, &fechaCbte, &doc, &monto)
	if err != nil {
		t.Fatal(err)
	}
	if estado != "PendienteCAE" || numero != nil || fechaCbte != nil || doc != "30111222" || monto != 160000 {
		t.Errorf("quedó %s num=%v fecha=%v doc=%s monto=%d", estado, numero, fechaCbte, doc, monto)
	}
	// Y puede tomar un número nuevo.
	f.numeroEnVuelo(id, 50)
}
