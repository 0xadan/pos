// RF-54 RN-09 RN-16 CP-08 CP-28 @PC-3 HU-08 (T-PC3-05, tanda 2b): GET /api/caja/ticket/aptitud-cobro, con sesión.
//
//	GET /api/caja/ticket/aptitud-cobro -> 200 {
//	  "tope_centavos":int64 (RN-09 vigente; 0 = sin tope),
//	  "rubros_ticket":[rubro_id…] (los de los ítems con rubro, sin repetir, ordenados),
//	  "cuentas":[{"id","apta":bool,"faltantes":[rubro_id…]}] (cuentas de cobro activas; apta = el CUIT de la cuenta tiene todos
//	             los rubros del ticket, o ninguna fila en cuit_rubro; faltantes siempre presente, [] si apta),
//	  "cuits":[{"cuit","razon_social"}] (los aptos para la C),
//	  "condiciones":[{"id","descripcion"}] (las del puerto; vacío = respaldo 1, 4, 5, 6),
//	  "receptor_precargado":null|{"doc_tipo","doc_nro","condicion_iva"} (del cliente del ticket, solo si valida como DNI o CUIT/CUIL; 5 por defecto),
//	  "receptor_fijado":null|{"doc_tipo","doc_nro","condicion_iva"} (el guardado en la venta)}
//	Sin ticket: 409 sin_ticket. Nunca consulta a ARCA.
package http_test

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"sync"
	"testing"

	posservicio "pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

type fiscalAptitud struct {
	mu     sync.Mutex
	rubros map[string][]int64
	conds  []int
}

func (f *fiscalAptitud) CuitsParaFacturar(context.Context, db.Ejecutor) ([]posservicio.CuitFacturable, error) {
	return []posservicio.CuitFacturable{{CUIT: cuitFacA, RazonSocial: "Almacén A"}, {CUIT: cuitFacB, RazonSocial: "Almacén B"}}, nil
}

func (f *fiscalAptitud) RubrosHabilitados(_ context.Context, _ db.Ejecutor, cuit string) ([]int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.rubros[cuit], nil
}

func (f *fiscalAptitud) CondicionesIVA(context.Context, db.Ejecutor) ([]int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.conds, nil
}

type docJSON struct {
	DocTipo      int    `json:"doc_tipo"`
	DocNro       string `json:"doc_nro"`
	CondicionIVA int    `json:"condicion_iva"`
}

type aptitudJSON struct {
	Tope    int64   `json:"tope_centavos"`
	Rubros  []int64 `json:"rubros_ticket"`
	Cuentas []struct {
		ID        int64   `json:"id"`
		Apta      bool    `json:"apta"`
		Faltantes []int64 `json:"faltantes"`
	} `json:"cuentas"`
	Cuits []struct {
		CUIT        string `json:"cuit"`
		RazonSocial string `json:"razon_social"`
	} `json:"cuits"`
	Condiciones []struct {
		ID          int    `json:"id"`
		Descripcion string `json:"descripcion"`
	} `json:"condiciones"`
	Precargado *docJSON `json:"receptor_precargado"`
	Fijado     *docJSON `json:"receptor_fijado"`
}

func (a *cobroAPI) aptitud() aptitudJSON {
	a.t.Helper()
	st, b := a.get("/api/caja/ticket/aptitud-cobro")
	if st != http.StatusOK {
		a.t.Fatalf("GET aptitud-cobro = %d %s; quiero 200", st, b)
	}
	var r aptitudJSON
	if err := json.Unmarshal(b, &r); err != nil {
		a.t.Fatalf("JSON %s: %v", b, err)
	}
	return r
}

func (a *cobroAPI) sql(q string, args ...any) {
	a.t.Helper()
	if _, err := a.base.Escritor().ExecContext(a.t.Context(), q, args...); err != nil {
		a.t.Fatalf("%s: %v", q, err)
	}
}

func (a *cobroAPI) idRubro(nombre string) int64 {
	a.t.Helper()
	var id int64
	if err := a.base.Lector().QueryRowContext(a.t.Context(), `SELECT id FROM rubro WHERE nombre = ?`, nombre).Scan(&id); err != nil {
		a.t.Fatal(err)
	}
	return id
}

// ticket con una Yerba (rubro Almacén), dos CUIT con una cuenta cada uno: A solo habilita Fiambrería; B no tiene filas (todos).
func aptitudBase(t *testing.T, tope int64, f *fiscalAptitud) (*cobroAPI, int64, int64) {
	t.Helper()
	topeV := dinero.Centavos(tope)
	a := nuevaAPICobro(t, func(c *cfgAPICobro) {
		c.puertoFiscal = f
		c.pagos = cuentasDeTabla{}
		c.topeReceptor = func() dinero.Centavos { return topeV }
	})
	for _, c := range []string{cuitFacA, cuitFacB} {
		a.sql(`INSERT INTO cuit_monotributo (cuit, razon_social, activo, created_at, updated_at) VALUES (?, 'x', 1,
			'2026-12-11T15:00:00.000Z', '2026-12-11T15:00:00.000Z')`, c)
	}
	var cuentas [2]int64
	for i, c := range []string{cuitFacA, cuitFacB} {
		r, err := a.base.Escritor().ExecContext(a.t.Context(), `INSERT INTO cuenta_cobro (cuit, tipo, nombre, admite_transferencia, admite_qr,
			admite_tarjeta, created_at, updated_at) VALUES (?, 'MANUAL', ?, 1, 1, 1, '2026-12-11T15:00:00.000Z', '2026-12-11T15:00:00.000Z')`, c, "Cuenta "+c)
		if err != nil {
			t.Fatal(err)
		}
		cuentas[i], _ = r.LastInsertId()
	}
	f.rubros = map[string][]int64{cuitFacA: {a.idRubro("Fiambrería")}}
	a.sembrarProducto("Yerba", 250_000, "7790001000011")
	a.escanear("7790001000011")
	return a, cuentas[0], cuentas[1]
}

// CP-28: la cuenta del CUIT que no tiene el rubro del ticket no es apta y dice cuál falta.
func TestHTTP_AptitudCobro_CP28_RN09(t *testing.T) {
	a, cuentaA, cuentaB := aptitudBase(t, 1_000_000_000, &fiscalAptitud{})
	almacen := a.idRubro("Almacén")
	r := a.aptitud()
	if r.Tope != 1_000_000_000 || !slices.Equal(r.Rubros, []int64{almacen}) {
		t.Errorf("tope %d rubros %v; quiero 1000000000 y [%d]", r.Tope, r.Rubros, almacen)
	}
	if len(r.Cuentas) != 2 {
		t.Fatalf("cuentas = %+v; quiero 2", r.Cuentas)
	}
	for _, c := range r.Cuentas {
		switch c.ID {
		case cuentaA:
			if c.Apta || !slices.Equal(c.Faltantes, []int64{almacen}) {
				t.Errorf("cuenta del CUIT A = %+v; quiero no apta, faltante [%d]", c, almacen)
			}
		case cuentaB:
			if !c.Apta || c.Faltantes == nil || len(c.Faltantes) != 0 {
				t.Errorf("cuenta del CUIT B = %+v; quiero apta (sin filas = todos) y faltantes []", c)
			}
		default:
			t.Errorf("cuenta %d inesperada", c.ID)
		}
	}
	if len(r.Cuits) != 2 || r.Cuits[0].CUIT != cuitFacA || r.Cuits[1].CUIT != cuitFacB {
		t.Errorf("cuits = %+v; quiero A y B", r.Cuits)
	}
	if r.Precargado != nil || r.Fijado != nil {
		t.Errorf("receptor precargado %+v fijado %+v; quiero ninguno", r.Precargado, r.Fijado)
	}
}

// RN-09 CP-08: con tope 0 la API lo informa (nunca se exige); el cambio del tope se ve en la próxima consulta.
func TestHTTP_AptitudCobro_TopeCero(t *testing.T) {
	a, _, _ := aptitudBase(t, 0, &fiscalAptitud{})
	if r := a.aptitud(); r.Tope != 0 {
		t.Errorf("tope = %d; quiero 0", r.Tope)
	}
}

// Dec. 8: condiciones del puerto o, vacío, el respaldo {1, 4, 5, 6}; siempre con descripción.
func TestHTTP_AptitudCobro_Condiciones(t *testing.T) {
	for nombre, c := range map[string]struct {
		conds  []int
		quiero []int
	}{"respaldo": {nil, []int{1, 4, 5, 6}}, "las del puerto": {[]int{5, 13}, []int{5, 13}}} {
		t.Run(nombre, func(t *testing.T) {
			a, _, _ := aptitudBase(t, 1_000_000_000, &fiscalAptitud{conds: c.conds})
			var ids []int
			for _, x := range a.aptitud().Condiciones {
				if x.Descripcion == "" {
					t.Errorf("condición %d sin descripción", x.ID)
				}
				ids = append(ids, x.ID)
			}
			slices.Sort(ids)
			if !slices.Equal(ids, c.quiero) {
				t.Errorf("condiciones = %v; quiero %v", ids, c.quiero)
			}
		})
	}
}

// Dec. 10: se precarga del cliente solo si valida como DNI o CUIT/CUIL; si no, null y 200 (nunca frena el cobro).
func TestHTTP_AptitudCobro_PrecargaInvalida(t *testing.T) {
	casos := []struct {
		nombre, doc string
		quiero      *docJSON
	}{
		{"DNI de 8 dígitos", "30123456", &docJSON{96, "30123456", 5}},
		{"DNI de 7 dígitos", "1234567", &docJSON{96, "1234567", 5}},
		{"CUIT válido", cuitFacA, &docJSON{80, cuitFacA, 5}},
		{"CUIT con dígito verificador malo", "20123456780", nil},
		{"CUIT de 11 dígitos inventado", "99999999999", nil},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			a, _, _ := aptitudBase(t, 1_000_000_000, &fiscalAptitud{})
			id := a.crearCliente("Ana", 0, 0)
			a.sql(`UPDATE cliente SET doc_nro = ? WHERE id = ?`, c.doc, id)
			a.asignarCliente(id)
			got := a.aptitud().Precargado
			if (got == nil) != (c.quiero == nil) || got != nil && *got != *c.quiero {
				t.Fatalf("receptor_precargado = %+v; quiero %+v", got, c.quiero)
			}
		})
	}
	t.Run("cliente sin documento", func(t *testing.T) {
		a, _, _ := aptitudBase(t, 1_000_000_000, &fiscalAptitud{})
		a.asignarCliente(a.crearCliente("Ana", 0, 0))
		if got := a.aptitud().Precargado; got != nil {
			t.Fatalf("receptor_precargado = %+v; quiero null", got)
		}
	})
}

// Dec. 11: el receptor ya guardado en la venta se informa como solo lectura.
func TestHTTP_AptitudCobro_ReceptorFijado(t *testing.T) {
	a, _, _ := aptitudBase(t, 1_000_000_000, &fiscalAptitud{})
	a.sql(`UPDATE venta SET receptor_doc_tipo = 96, receptor_doc_nro = '27999888', receptor_condicion_iva = 5 WHERE estado = 'EnCurso'`)
	if got := a.aptitud().Fijado; got == nil || *got != (docJSON{96, "27999888", 5}) {
		t.Fatalf("receptor_fijado = %+v; quiero 96/27999888/5", got)
	}
}

// Sesión, método y ticket.
func TestHTTP_AptitudCobro_Errores(t *testing.T) {
	a := nuevaAPICobro(t, func(c *cfgAPICobro) { c.puertoFiscal = &fiscalAptitud{} })
	if st, _ := a.hacer("GET", "/api/caja/ticket/aptitud-cobro", nil, nil, false); st != http.StatusUnauthorized {
		t.Errorf("sin sesión = %d; quiero 401", st)
	}
	if st, b := a.get("/api/caja/ticket/aptitud-cobro"); st != http.StatusConflict || a.codigoErr(b) != "sin_ticket" {
		t.Errorf("sin ticket = %d %s; quiero 409 sin_ticket", st, b)
	}
	if st, _ := a.post("/api/caja/ticket/aptitud-cobro", `{}`); st != http.StatusMethodNotAllowed {
		t.Errorf("POST = %d; quiero 405", st)
	}
}

// SugerenciaTope: sin topes en este falso (T-PC3-09).
func (*fiscalAptitud) SugerenciaTope(context.Context, db.Ejecutor) (posservicio.SugerenciaTope, error) {
	return posservicio.SugerenciaTope{}, nil
}
