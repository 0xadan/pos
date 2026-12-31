// RF-46, RN-21 @PC-1, RNF-04: prueba integral de tabla contra el servidor
// completo (HTTP + SQLite temporal) recorriendo todas las acciones de RN-21
// implementadas hasta T-PC1-19:
//   - Con PIN: CONFIGURACION_CAMBIADA, FIADO_SOBRE_LIMITE, CAJON_ABIERTO (G),
//     DEVOLUCION_REGISTRADA, DESCUENTO_MANUAL (D).
//   - Sin PIN: PRECIO_PACK_CAMBIADO, TICKET_CANCELADO (F11), ITEM_BORRADO (Supr),
//     RETIRO_CAJA (R), PAGO_PROVEEDOR (Y), INGRESO_CAJA (Alt+I), CIERRE_X, CIERRE_Z,
//     PRECIO_CAMBIADO, COSTO_CAMBIADO, TICKET_REIMPRESO, CIERRE_REIMPRESO, RECARGO_MANUAL (E).
//
// Plan T-PC1-19 ("Tanda 2").
package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/shared/db"
)

// RF-46, RN-21 @PC-1
func TestRN21_TablaCompletaPC1_19(t *testing.T) {
	env, dir := envMigrada(t)
	fijarPINPrevio(t, env)
	e := arrancar(t, env)
	c := clienteAPI{t: t, addr: e.addr, client: &http.Client{Timeout: 5 * time.Second}, cookie: sembrarSesion(t, dir)}
	origin := map[string]string{"Origin": "http://" + e.addr}

	// Apertura de turno (TURNO_ABIERTO).
	sAp, bAp := c.pedir("POST", "/api/caja/turno/apertura", json.RawMessage(aperturaCuerpo), origin)
	if sAp != http.StatusCreated {
		t.Fatalf("apertura = %d %s", sAp, bAp)
	}
	var turnoResp struct {
		Turno struct {
			ID int64 `json:"id"`
		} `json:"turno"`
	}
	if err := json.Unmarshal(bAp, &turnoResp); err != nil || turnoResp.Turno.ID <= 0 {
		t.Fatalf("turnoID = %+v (%v)", turnoResp, err)
	}

	// Sembrar producto base, proveedor y cliente para recorrer todas las acciones.
	sCats, bCats := c.pedir("GET", "/api/categorias", nil, nil)
	if sCats != http.StatusOK {
		t.Fatalf("GET /api/categorias = %d %s", sCats, bCats)
	}
	var cats []struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(bCats, &cats); err != nil || len(cats) == 0 {
		t.Fatalf("categorias = %s (%v)", bCats, err)
	}
	catID := cats[0].ID

	prodBase := map[string]any{
		"referencia":            nil,
		"nombre":                "Producto RN21",
		"marca":                 nil,
		"categoria_id":          catID,
		"proveedor_id":          nil,
		"tipo":                  "NORMAL",
		"codigo_generico":       nil,
		"plu":                   nil,
		"costo_centavos":        150_000,
		"precio_venta_centavos": 300_000,
		"precio_kg_centavos":    nil,
		"margen_estimado_pb":    nil,
	}
	sProd, bProd := c.pedir("POST", "/api/productos", prodBase, origin)
	if sProd != http.StatusCreated {
		t.Fatalf("POST /api/productos = %d %s", sProd, bProd)
	}
	var prodResp struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(bProd, &prodResp); err != nil || prodResp.ID <= 0 {
		t.Fatalf("prodID = %+v (%v)", prodResp, err)
	}
	const codBarra = "7798889000011"
	if s, b := c.pedir("POST", fmt.Sprintf("/api/productos/%d/codigos", prodResp.ID), map[string]any{
		"codigo": codBarra, "unidades_por_pack": 1, "precio_pack_centavos": nil,
	}, origin); s != http.StatusCreated {
		t.Fatalf("agregar código = %d %s", s, b)
	}

	sProv, bProv := c.pedir("POST", "/api/proveedores", map[string]any{
		"nombre": "Proveedor RN21", "cuit": nil, "telefono": nil, "contacto": nil, "dias_visita": nil, "notas": nil,
	}, origin)
	if sProv != http.StatusCreated {
		t.Fatalf("POST /api/proveedores = %d %s", sProv, bProv)
	}
	var provResp struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(bProv, &provResp); err != nil || provResp.ID <= 0 {
		t.Fatalf("provID = %+v (%v)", provResp, err)
	}

	sCli, bCli := c.pedir("POST", "/api/clientes", map[string]any{
		"nombre":                 "Cliente RN21",
		"limite_centavos":        1_000_000,
		"saldo_inicial_centavos": 900_000, // disponible $1.000
	}, origin)
	if sCli != http.StatusCreated {
		t.Fatalf("POST /api/clientes = %d %s", sCli, bCli)
	}
	var cliResp struct {
		Cliente struct {
			ID int64 `json:"id"`
		} `json:"cliente"`
	}
	if err := json.Unmarshal(bCli, &cliResp); err != nil || cliResp.Cliente.ID <= 0 {
		t.Fatalf("cliID = %+v (%v)", cliResp, err)
	}

	escanear := func() int64 {
		t.Helper()
		s, b := c.pedir("POST", "/api/caja/ticket/escanear", map[string]any{
			"codigo": codBarra, "origen": "lector", "multiplicador": 1,
		}, origin)
		if s != http.StatusOK {
			t.Fatalf("escanear = %d %s", s, b)
		}
		var v struct {
			Venta struct {
				Items []struct {
					ID int64 `json:"id"`
				} `json:"items"`
			} `json:"venta"`
		}
		if err := json.Unmarshal(b, &v); err != nil || len(v.Venta.Items) == 0 {
			t.Fatalf("respuesta escanear = %s (%v)", b, err)
		}
		return v.Venta.Items[len(v.Venta.Items)-1].ID
	}

	// Venta confirmada en efectivo previa para DEVOLUCION_REGISTRADA y TICKET_REIMPRESO.
	escanear()
	sCobEf, bCobEf := c.pedir("POST", "/api/caja/ticket/cobrar", map[string]any{
		"pagos": []map[string]any{{"medio": "EFECTIVO", "monto_centavos": 300_000, "efectivo_recibido_centavos": 300_000}},
	}, origin)
	if sCobEf != http.StatusOK {
		t.Fatalf("cobro efectivo previo = %d %s", sCobEf, bCobEf)
	}
	var ventaEfResp struct {
		Venta struct {
			ID int64 `json:"id"`
		} `json:"venta"`
	}
	if err := json.Unmarshal(bCobEf, &ventaEfResp); err != nil || ventaEfResp.Venta.ID <= 0 {
		t.Fatalf("ventaEf = %+v (%v)", ventaEfResp, err)
	}

	type casoRN21 struct {
		accion       string
		requierePIN  bool
		omitirSinPIN bool
		preparar     func()
		ejecutar     func(pin string) (int, []byte)
		wantStatus   int
	}

	const claveIARN21 = "clave-rn21-no-log-9988"
	var itemSuprID, idReenviar, idDescartar, idDestrabar int64

	tabla := []casoRN21{
		{
			accion:       "CONFIGURACION_CAMBIADA",
			requierePIN:  true,
			omitirSinPIN: true, // PUT /api/ia/clave valida PIN vía RequierePIN (PIN vacío daría 400 pin_formato y auditaría un rechazo extra).
			ejecutar: func(pin string) (int, []byte) {
				return c.pedir("PUT", "/api/ia/clave", map[string]string{
					"clave": claveIARN21,
					"pin":   pin,
				}, origin)
			},
			wantStatus: http.StatusNoContent,
		},
		{
			accion:      "PRECIO_PACK_CAMBIADO",
			requierePIN: false,
			ejecutar: func(_ string) (int, []byte) {
				return c.pedir("POST", fmt.Sprintf("/api/productos/%d/codigos", prodResp.ID), map[string]any{
					"codigo": "7798889000028", "unidades_por_pack": 6, "precio_pack_centavos": 1_500_000,
				}, origin)
			},
			wantStatus: http.StatusCreated,
		},
		{
			accion:      "PRECIO_CAMBIADO",
			requierePIN: false,
			ejecutar: func(_ string) (int, []byte) {
				prodBase["precio_venta_centavos"] = 350_000
				return c.pedir("PUT", fmt.Sprintf("/api/productos/%d", prodResp.ID), prodBase, origin)
			},
			wantStatus: http.StatusOK,
		},
		{
			accion:      "COSTO_CAMBIADO",
			requierePIN: false,
			ejecutar: func(_ string) (int, []byte) {
				prodBase["costo_centavos"] = 180_000
				return c.pedir("PUT", fmt.Sprintf("/api/productos/%d", prodResp.ID), prodBase, origin)
			},
			wantStatus: http.StatusOK,
		},
		{
			accion:      "RECARGO_MANUAL",
			requierePIN: false,
			preparar:    func() { itemSuprID = escanear() },
			ejecutar: func(_ string) (int, []byte) {
				return c.pedir("POST", "/api/caja/ticket/ajustes", map[string]any{
					"tipo": "RECARGO", "alcance": "TOTAL", "modo": "IMPORTE", "valor": 50_000, "descripcion": "Recargo RN21",
				}, origin)
			},
			wantStatus: http.StatusOK,
		},
		{
			accion:      "DESCUENTO_MANUAL",
			requierePIN: true,
			ejecutar: func(pin string) (int, []byte) {
				body := map[string]any{
					"tipo": "DESCUENTO", "alcance": "TOTAL", "modo": "IMPORTE", "valor": 20_000, "descripcion": "Descuento RN21",
				}
				if pin != "" {
					body["pin"] = pin
				}
				return c.pedir("POST", "/api/caja/ticket/ajustes", body, origin)
			},
			wantStatus: http.StatusOK,
		},
		{
			accion:      "ITEM_BORRADO",
			requierePIN: false,
			ejecutar: func(_ string) (int, []byte) {
				return c.pedir("POST", fmt.Sprintf("/api/caja/ticket/items/%d/supr", itemSuprID), map[string]any{}, origin)
			},
			wantStatus: http.StatusOK,
		},
		{
			accion:      "TICKET_CANCELADO",
			requierePIN: false,
			preparar:    func() { escanear() },
			ejecutar: func(_ string) (int, []byte) {
				return c.pedir("POST", "/api/caja/ticket/cancelar", map[string]any{"motivo": "Cancelado RN21"}, origin)
			},
			wantStatus: http.StatusOK,
		},
		{
			accion:      "FIADO_SOBRE_LIMITE",
			requierePIN: true,
			preparar: func() {
				escanear() // $3.500 > disponible $1.000
				if s, b := c.pedir("POST", "/api/caja/ticket/cliente", map[string]any{"cliente_id": cliResp.Cliente.ID}, origin); s != http.StatusOK {
					t.Fatalf("asignar cliente = %d %s", s, b)
				}
			},
			ejecutar: func(pin string) (int, []byte) {
				body := map[string]any{
					"pagos": []map[string]any{{"medio": "FIADO", "monto_centavos": 350_000}},
				}
				if pin != "" {
					body["pin"] = pin
				}
				return c.pedir("POST", "/api/caja/ticket/cobrar", body, origin)
			},
			wantStatus: http.StatusOK,
		},
		{
			accion:      "TICKET_REIMPRESO",
			requierePIN: false,
			ejecutar: func(_ string) (int, []byte) {
				// El primer pedido es el ticket original (no audita); la reimpresión es el segundo.
				if s, b := c.pedir("POST", "/api/caja/ticket/reimprimir-ultimo", map[string]any{}, origin); s != http.StatusAccepted {
					return s, b
				}
				return c.pedir("POST", "/api/caja/ticket/reimprimir-ultimo", map[string]any{}, origin)
			},
			wantStatus: http.StatusAccepted,
		},
		{
			accion:      "DEVOLUCION_REGISTRADA",
			requierePIN: true,
			ejecutar: func(pin string) (int, []byte) {
				body := map[string]any{
					"clave_solicitud": "k-rn21", "motivo": "Devolución RN21", "total": true, "items": []any{},
				}
				if pin != "" {
					body["pin"] = pin
				}
				return c.pedir("POST", fmt.Sprintf("/api/ventas/%d/devoluciones", ventaEfResp.Venta.ID), body, origin)
			},
			wantStatus: http.StatusCreated,
		},
		{
			// RF-47: desde la consulta (Alt+T), sin PIN; la venta ya está anulada.
			accion:      "TICKET_REIMPRESO",
			requierePIN: false,
			ejecutar: func(_ string) (int, []byte) {
				return c.pedir("POST", fmt.Sprintf("/api/ventas/%d/reimprimir", ventaEfResp.Venta.ID), map[string]any{}, origin)
			},
			wantStatus: http.StatusAccepted,
		},
		{
			// RN-21 (propuesta 0033, T-PC3-08): reenviar un comprobante rechazado, con PIN y auditoría.
			accion:      "COMPROBANTE_REENVIADO",
			requierePIN: true,
			preparar:    func() { idReenviar = sembrarComprobante(t, dir, ventaEfResp.Venta.ID, "RechazadaARCA") },
			ejecutar: func(pin string) (int, []byte) {
				return c.pedir("POST", fmt.Sprintf("/api/fiscal/comprobantes/%d/reenviar", idReenviar), map[string]any{
					"pin": pin, "receptor": map[string]any{"doc_tipo": 96, "doc_nro": "30123456", "condicion_iva": 5},
				}, origin)
			},
			wantStatus: http.StatusOK,
		},
		{
			// RN-21 (propuesta 0033): descartar una factura rechazada, con motivo, PIN y auditoría.
			accion:      "COMPROBANTE_DESCARTADO",
			requierePIN: true,
			preparar:    func() { idDescartar = sembrarComprobante(t, dir, ventaEfResp.Venta.ID, "RechazadaARCA") },
			ejecutar: func(pin string) (int, []byte) {
				return c.pedir("POST", fmt.Sprintf("/api/fiscal/comprobantes/%d/descartar", idDescartar), map[string]any{
					"pin": pin, "motivo": "El cliente no quiso factura",
				}, origin)
			},
			wantStatus: http.StatusOK,
		},
		{
			// RN-21 (propuesta 0033): destrabar una serie fiscal (sin número y mismo punto de venta: se re-encola).
			accion:      "SERIE_DESTRABADA",
			requierePIN: true,
			preparar:    func() { idDestrabar = sembrarComprobante(t, dir, ventaEfResp.Venta.ID, "PendienteCAE") },
			ejecutar: func(pin string) (int, []byte) {
				return c.pedir("POST", fmt.Sprintf("/api/fiscal/comprobantes/%d/destrabar", idDestrabar), map[string]any{
					"pin": pin, "motivo": "Se trabó la serie",
				}, origin)
			},
			wantStatus: http.StatusOK,
		},
		{
			accion:      "CAJON_ABIERTO",
			requierePIN: true,
			ejecutar: func(pin string) (int, []byte) {
				body := map[string]any{}
				if pin != "" {
					body["pin"] = pin
				}
				return c.pedir("POST", "/api/caja/cajon/abrir", body, origin)
			},
			wantStatus: http.StatusAccepted,
		},
		{
			accion:      "RETIRO_CAJA",
			requierePIN: false,
			ejecutar: func(_ string) (int, []byte) {
				return c.pedir("POST", "/api/caja/movimientos", map[string]any{
					"clave_solicitud": "mov-1", "tipo": "RETIRO", "monto_centavos": 50_000, "concepto": "Retiro RN21",
				}, origin)
			},
			wantStatus: http.StatusCreated,
		},
		{
			accion:      "PAGO_PROVEEDOR",
			requierePIN: false,
			ejecutar: func(_ string) (int, []byte) {
				return c.pedir("POST", "/api/caja/movimientos", map[string]any{
					"clave_solicitud": "mov-2", "tipo": "PAGO_PROVEEDOR", "monto_centavos": 100_000, "proveedor_id": provResp.ID,
				}, origin)
			},
			wantStatus: http.StatusCreated,
		},
		{
			accion:      "INGRESO_CAJA",
			requierePIN: false,
			ejecutar: func(_ string) (int, []byte) {
				return c.pedir("POST", "/api/caja/movimientos", map[string]any{
					"clave_solicitud": "mov-3", "tipo": "INGRESO", "monto_centavos": 200_000, "concepto": "Ingreso RN21",
				}, origin)
			},
			wantStatus: http.StatusCreated,
		},
		{
			accion:      "CIERRE_X",
			requierePIN: false,
			ejecutar: func(_ string) (int, []byte) {
				return c.pedir("POST", "/api/caja/turno/cierre-x", map[string]any{"imprimir": false}, origin)
			},
			wantStatus: http.StatusOK,
		},
		{
			accion:      "CIERRE_Z",
			requierePIN: false,
			ejecutar: func(_ string) (int, []byte) {
				sP, bP := c.pedir("POST", "/api/caja/turno/cierre-z/previa", map[string]any{"contado_efectivo_centavos": 2_000_000}, origin)
				if sP != http.StatusOK {
					return sP, bP
				}
				var prev struct {
					Esperado int64 `json:"esperado_efectivo_centavos"`
				}
				if err := json.Unmarshal(bP, &prev); err != nil {
					t.Fatalf("previa Z JSON: %v", err)
				}
				return c.pedir("POST", "/api/caja/turno/cierre-z", map[string]any{
					"contado_efectivo_centavos": 2_000_000, "esperado_visto_centavos": prev.Esperado,
				}, origin)
			},
			wantStatus: http.StatusOK,
		},
		{
			accion:      "CIERRE_REIMPRESO",
			requierePIN: false,
			ejecutar: func(_ string) (int, []byte) {
				return c.pedir("POST", fmt.Sprintf("/api/caja/cierres/%d/reimprimir", turnoResp.Turno.ID), map[string]any{}, origin)
			},
			wantStatus: http.StatusAccepted,
		},
	}

	for _, caso := range tabla {
		t.Run(caso.accion, func(t *testing.T) {
			if caso.preparar != nil {
				caso.preparar()
			}
			if caso.requierePIN {
				// ADR 0133: el PIN bueno de la acción anterior dejó al Dueño verificado. La tabla prueba que cada
				// acción lo pide cuando no lo está, así que antes de cada una se sale.
				if s, b := c.pedir("POST", "/api/operador/salir", map[string]any{}, origin); s != http.StatusOK {
					t.Fatalf("salir = %d %s", s, b)
				}
				if !caso.omitirSinPIN {
					if s, b := caso.ejecutar(""); s != http.StatusConflict || decodificarCodigoErrorProceso(t, b) != "pin_requerido" {
						t.Fatalf("%s sin PIN = %d %s; quiero 409 pin_requerido", caso.accion, s, b)
					}
				}
				if s, b := caso.ejecutar(pinMalo); s != http.StatusForbidden || decodificarCodigoErrorProceso(t, b) != "pin_incorrecto" {
					t.Fatalf("%s PIN malo = %d %s; quiero 403 pin_incorrecto", caso.accion, s, b)
				}
				if s, b := caso.ejecutar(pinBueno); s != caso.wantStatus {
					t.Fatalf("%s PIN bueno = %d %s; quiero %d", caso.accion, s, b, caso.wantStatus)
				}
				return
			}
			if s, b := caso.ejecutar(""); s != caso.wantStatus {
				t.Fatalf("%s sin PIN = %d %s; quiero %d", caso.accion, s, b, caso.wantStatus)
			}
		})
	}

	apagar(t, e)

	// Verificar LOG_AUDITORIA en SQLite para toda la tabla RN-21 hasta T-PC1-19.
	base := abrirBase(t, dir)
	defer func() { _ = base.Cerrar() }()

	for _, caso := range tabla {
		var (
			usuarioID, dispID int64
			autorizadoPor     sql.NullInt64
			detalle           string
		)
		err := base.Lector().QueryRowContext(t.Context(), `
			SELECT usuario_id, autorizado_por, dispositivo_id, detalle_json
			FROM log_auditoria WHERE accion = ? ORDER BY id DESC LIMIT 1`, caso.accion).
			Scan(&usuarioID, &autorizadoPor, &dispID, &detalle)
		if err != nil {
			t.Fatalf("falta fila en log_auditoria para %s: %v", caso.accion, err)
		}
		if usuarioID <= 0 || dispID != 1 {
			t.Errorf("%s: usuario_id=%d dispositivo_id=%d; quiero >0 y 1", caso.accion, usuarioID, dispID)
		}
		if caso.requierePIN && (!autorizadoPor.Valid || autorizadoPor.Int64 <= 0) {
			t.Errorf("%s requiere PIN pero autorizado_por = %+v", caso.accion, autorizadoPor)
		}
		if !caso.requierePIN && autorizadoPor.Valid {
			t.Errorf("%s no requiere PIN pero autorizado_por = %+v", caso.accion, autorizadoPor)
		}
		if strings.TrimSpace(detalle) == "" || !json.Valid([]byte(detalle)) {
			t.Errorf("%s: detalle_json inválido %q", caso.accion, detalle)
		}
		for _, sec := range []string{pinBueno, pinMalo, claveIARN21} {
			if strings.Contains(detalle, sec) {
				t.Errorf("%s: detalle_json filtró el secreto %q: %s", caso.accion, sec, detalle)
			}
		}
	}

	filasAud, err := base.Lector().QueryContext(t.Context(), "SELECT accion, detalle_json FROM log_auditoria")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = filasAud.Close() }()
	for filasAud.Next() {
		var accion, detalle string
		if err := filasAud.Scan(&accion, &detalle); err != nil {
			t.Fatal(err)
		}
		for _, sec := range []string{pinBueno, pinMalo, claveIARN21} {
			if strings.Contains(detalle, sec) {
				t.Errorf("log_auditoria (%s) filtró secreto %q en detalle_json: %s", accion, sec, detalle)
			}
		}
	}
	if err := filasAud.Err(); err != nil {
		t.Fatal(err)
	}

	var rechazos int
	if err := base.Lector().QueryRowContext(t.Context(),
		"SELECT count(*) FROM log_auditoria WHERE accion = 'PIN_RECHAZADO'").Scan(&rechazos); err != nil {
		t.Fatal(err)
	}
	if rechazos != 8 {
		t.Errorf("PIN_RECHAZADO = %d; quiero 8 (uno por cada acción con PIN probada)", rechazos)
	}

	for _, sec := range []string{pinBueno, pinMalo, claveIARN21} {
		if exponeSecreto(e.stderr.String(), sec) {
			t.Fatalf("secreto %q filtrado en stderr del servidor", sec)
		}
	}
}

// sembrarComprobante inserta, en la base del servidor en marcha, un comprobante tipo 11 sin número del CUIT de prueba
// (punto de venta 2) sobre la venta dada: PendienteCAE o RechazadaARCA. Devuelve su id. (T-PC3-08, RN-21.)
func sembrarComprobante(t *testing.T, dir string, venta int64, estado string) int64 {
	t.Helper()
	base := abrirBase(t, dir)
	defer func() { _ = base.Cerrar() }()
	const cuit = "20123456786"
	f := time.Now().UTC().Format("2006-01-02T15:04:05.000Z")
	var id int64
	err := base.EnTransaccion(t.Context(), func(tx db.Ejecutor) error {
		var hay int
		if err := tx.QueryRowContext(t.Context(), `SELECT count(*) FROM cuit_monotributo WHERE cuit = ?`, cuit).Scan(&hay); err != nil {
			return err
		}
		if hay == 0 {
			if _, err := tx.ExecContext(t.Context(), `INSERT INTO cuit_monotributo (cuit, razon_social, activo, punto_venta, created_at, updated_at)
				VALUES (?, 'Almacén de prueba', 1, 2, ?, ?)`, cuit, f, f); err != nil {
				return err
			}
		}
		// Una venta propia por comprobante (la base permite una C manual por venta): copia de la dada.
		rv, err := tx.ExecContext(t.Context(), `INSERT INTO venta (numero_ticket, turno_id, usuario_id, dispositivo_id, fecha_hora,
			total_bruto_centavos, ajustes_centavos, total_final_centavos, estado, facturar_manual, created_at)
			SELECT (SELECT max(numero_ticket) + 1 FROM venta), turno_id, usuario_id, dispositivo_id, fecha_hora,
			total_bruto_centavos, ajustes_centavos, total_final_centavos, estado, facturar_manual, created_at FROM venta WHERE id = ?`, venta)
		if err != nil {
			return err
		}
		nueva, _ := rv.LastInsertId()
		r, err := tx.ExecContext(t.Context(), `INSERT INTO comprobante_fiscal (venta_id, cuit, punto_venta, tipo_cbte, doc_tipo, doc_nro,
			condicion_iva_receptor, monto_centavos, estado, intentos, created_at, updated_at)
			VALUES (?, ?, 2, 11, 99, '0', 5, 150000, 'PendienteCAE', 0, ?, ?)`, nueva, cuit, f, f)
		if err != nil {
			return err
		}
		if id, err = r.LastInsertId(); err != nil {
			return err
		}
		if estado == "PendienteCAE" {
			return nil
		}
		_, err = tx.ExecContext(t.Context(), `UPDATE comprobante_fiscal SET estado = ? WHERE id = ?`, estado, id)
		return err
	})
	if err != nil {
		t.Fatalf("sembrar comprobante %s: %v", estado, err)
	}
	return id
}
