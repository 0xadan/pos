// T-PC6-06: consulta del tablero de auditoría (RF-46, RN-21, HU-15 @PC-6).
package auditoria_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
)

var catalogoPrueba = []string{accionPrueba, accionOtra}

func consulta(t *testing.T, q string) (auditoria.FiltroConsulta, error) {
	t.Helper()
	v, err := url.ParseQuery(q)
	if err != nil {
		t.Fatal(err)
	}
	return auditoria.LeerFiltro(v, catalogoPrueba)
}

func filtroOK(t *testing.T, q string) auditoria.FiltroConsulta {
	t.Helper()
	f, err := consulta(t, q)
	if err != nil {
		t.Fatalf("LeerFiltro(%q) = %v", q, err)
	}
	return f
}

// insertar escribe una fila por SQL con una fecha dada (el servicio usa el reloj).
func (e *entorno) insertar(fecha time.Time, usuario int64, aut *int64, accion string, entidadID *int64, detalle string) int64 {
	e.t.Helper()
	f := db.Fecha(fecha)
	r, err := e.base.Escritor().ExecContext(e.t.Context(), `INSERT INTO log_auditoria
		(usuario_id, autorizado_por, dispositivo_id, accion, entidad, entidad_id, detalle_json, fecha_hora, created_at)
		VALUES (?, ?, ?, ?, 'venta', ?, ?, ?, ?)`, usuario, aut, e.caja, accion, entidadID, detalle, f, f)
	if err != nil {
		e.t.Fatal(err)
	}
	id, _ := r.LastInsertId()
	return id
}

func ids(p auditoria.PaginaConsulta) []int64 {
	out := []int64{}
	for _, x := range p.Entradas {
		out = append(out, x.ID)
	}
	return out
}

// RF-46: validación pura del filtro, con los mensajes exactos del contrato.
func TestLeerFiltro_Validacion(t *testing.T) {
	const (
		msjFechas = "Elegí desde y hasta qué fecha."
		msjFecha  = "Esa fecha no es válida."
	)
	casos := []struct {
		nombre, query, msj string
	}{
		{"sin nada", "", msjFechas},
		{"falta hasta", "desde=2026-12-01", msjFechas},
		{"falta desde", "hasta=2026-12-01", msjFechas},
		{"fecha inválida", "desde=2026-13-01&hasta=2026-12-01", msjFecha},
		{"fecha con formato raro", "desde=01/12/2026&hasta=2026-12-01", msjFecha},
		{"año fuera de rango", "desde=1999-12-31&hasta=2026-12-01", msjFecha},
		{"desde posterior a hasta", "desde=2026-12-10&hasta=2026-12-09", "La fecha desde no puede ser posterior a la fecha hasta."},
		{"367 días", "desde=2025-12-01&hasta=2026-12-02", "Elegí un período de hasta un año."},
		{"acción fuera del catálogo", "desde=2026-12-01&hasta=2026-12-02&accion=INVENTADA", "Esa acción no existe."},
		{"usuario cero", "desde=2026-12-01&hasta=2026-12-02&usuario_id=0", "Ese usuario no es válido."},
		{"usuario negativo", "desde=2026-12-01&hasta=2026-12-02&usuario_id=-3", "Ese usuario no es válido."},
		{"usuario texto", "desde=2026-12-01&hasta=2026-12-02&usuario_id=x", "Ese usuario no es válido."},
		{"límite cero", "desde=2026-12-01&hasta=2026-12-02&limite=0", "El límite tiene que ser de 1 a 500."},
		{"límite 501", "desde=2026-12-01&hasta=2026-12-02&limite=501", "El límite tiene que ser de 1 a 500."},
		{"límite texto", "desde=2026-12-01&hasta=2026-12-02&limite=x", "El límite tiene que ser de 1 a 500."},
		{"antes_de cero", "desde=2026-12-01&hasta=2026-12-02&antes_de=0", "Esa página no es válida."},
		{"antes_de negativo", "desde=2026-12-01&hasta=2026-12-02&antes_de=-1", "Esa página no es válida."},
		{"antes_de texto", "desde=2026-12-01&hasta=2026-12-02&antes_de=x", "Esa página no es válida."},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			_, err := consulta(t, c.query)
			if err == nil {
				t.Fatalf("LeerFiltro(%q): quiero error %q", c.query, c.msj)
			}
			if !errors.Is(err, auditoria.ErrFiltroInvalido) || err.Error() != c.msj {
				t.Errorf("error = %v; quiero ErrFiltroInvalido con mensaje %q", err, c.msj)
			}
		})
	}

	t.Run("366 días y valores por defecto", func(t *testing.T) {
		f := filtroOK(t, "desde=2025-12-01&hasta=2026-12-01")
		if f.Limite != 100 || f.AntesDe != 0 || f.UsuarioID != 0 || f.Accion != "" {
			t.Errorf("filtro = %+v; quiero límite 100 y el resto vacío", f)
		}
	})
	t.Run("días en hora argentina, hasta incluido", func(t *testing.T) {
		f := filtroOK(t, "desde=2026-12-16&hasta=2026-12-16")
		// 16 AR = [16 03:00Z, 17 03:00Z).
		if !f.Desde.Equal(time.Date(2026, 12, 16, 3, 0, 0, 0, time.UTC)) || !f.Hasta.Equal(time.Date(2026, 12, 17, 3, 0, 0, 0, time.UTC)) {
			t.Errorf("Desde %v, Hasta %v", f.Desde, f.Hasta)
		}
	})
	t.Run("todos los parámetros", func(t *testing.T) {
		f := filtroOK(t, "desde=2026-12-01&hasta=2026-12-02&accion="+accionPrueba+"&usuario_id=7&limite=500&antes_de=99")
		if f.Accion != accionPrueba || f.UsuarioID != 7 || f.Limite != 500 || f.AntesDe != 99 {
			t.Errorf("filtro = %+v", f)
		}
		if g := filtroOK(t, "desde=2026-12-01&hasta=2026-12-02&limite=1"); g.Limite != 1 {
			t.Errorf("límite 1 = %d", g.Limite)
		}
	})
}

// RF-46: orden por id descendente, páginas sin repetidos ni faltantes y cursor estable.
func TestConsultar_OrdenYPaginacion(t *testing.T) {
	e := nuevoEntorno(t, accionPrueba, accionOtra)
	dia := time.Date(2026, 12, 16, 15, 0, 0, 0, time.UTC)
	var todos []int64
	for i := 0; i < 5; i++ {
		todos = append(todos, e.insertar(dia.Add(time.Duration(i)*time.Minute), e.usuario, nil, accionPrueba, nil, "{}"))
	}
	base := "desde=2026-12-16&hasta=2026-12-16&limite=2"

	p1, err := e.srv.Consultar(t.Context(), filtroOK(t, base))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(ids(p1), []int64{todos[4], todos[3]}) || p1.SiguienteAntesDe == nil || *p1.SiguienteAntesDe != todos[3] {
		t.Fatalf("página 1 = %v siguiente %v", ids(p1), p1.SiguienteAntesDe)
	}
	// Una fila nueva entre páginas tiene id mayor: no corre las siguientes.
	e.insertar(dia.Add(time.Hour), e.usuario, nil, accionPrueba, nil, "{}")
	p2, err := e.srv.Consultar(t.Context(), filtroOK(t, base+"&antes_de="+itoa(*p1.SiguienteAntesDe)))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(ids(p2), []int64{todos[2], todos[1]}) || p2.SiguienteAntesDe == nil || *p2.SiguienteAntesDe != todos[1] {
		t.Fatalf("página 2 = %v siguiente %v", ids(p2), p2.SiguienteAntesDe)
	}
	p3, err := e.srv.Consultar(t.Context(), filtroOK(t, base+"&antes_de="+itoa(*p2.SiguienteAntesDe)))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(ids(p3), []int64{todos[0]}) || p3.SiguienteAntesDe != nil {
		t.Fatalf("página 3 = %v siguiente %v; quiero 1 entrada y nil", ids(p3), p3.SiguienteAntesDe)
	}

	// Una página exacta (límite = cantidad) no inventa otra.
	pe, err := e.srv.Consultar(t.Context(), filtroOK(t, "desde=2026-12-16&hasta=2026-12-16&limite=6"))
	if err != nil || len(pe.Entradas) != 6 || pe.SiguienteAntesDe != nil {
		t.Errorf("límite 6 sobre 6 filas = %d entradas, siguiente %v, %v", len(pe.Entradas), pe.SiguienteAntesDe, err)
	}
	// Vacío: slice no nil.
	pv, err := e.srv.Consultar(t.Context(), filtroOK(t, "desde=2020-01-01&hasta=2020-01-02"))
	if err != nil || pv.Entradas == nil || len(pv.Entradas) != 0 || pv.SiguienteAntesDe != nil {
		t.Errorf("vacío = %+v, %v; quiero Entradas no nil", pv, err)
	}
}

func itoa(n int64) string {
	b, _ := json.Marshal(n)
	return string(b)
}

// RF-46: los días se cuentan en hora argentina (UTC-3), con ambos extremos incluidos.
func TestConsultar_DiasEnHoraArgentina(t *testing.T) {
	e := nuevoEntorno(t, accionPrueba)
	antes := e.insertar(time.Date(2026, 12, 16, 2, 59, 59, 0, time.UTC), e.usuario, nil, accionPrueba, nil, "{}")  // 15 AR 23:59:59
	inicio16 := e.insertar(time.Date(2026, 12, 16, 3, 0, 0, 0, time.UTC), e.usuario, nil, accionPrueba, nil, "{}") // 16 AR 00:00
	fin16 := e.insertar(time.Date(2026, 12, 17, 2, 59, 59, 0, time.UTC), e.usuario, nil, accionPrueba, nil, "{}")  // 16 AR 23:59:59
	despues := e.insertar(time.Date(2026, 12, 17, 3, 0, 0, 0, time.UTC), e.usuario, nil, accionPrueba, nil, "{}")  // 17 AR 00:00
	_ = antes
	_ = despues

	p, err := e.srv.Consultar(t.Context(), filtroOK(t, "desde=2026-12-16&hasta=2026-12-16"))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(ids(p), []int64{fin16, inicio16}) {
		t.Errorf("día 16 = %v; quiero [%d %d]", ids(p), fin16, inicio16)
	}
	p, err = e.srv.Consultar(t.Context(), filtroOK(t, "desde=2026-12-15&hasta=2026-12-17"))
	if err != nil || len(p.Entradas) != 4 {
		t.Errorf("días 15 a 17 = %d entradas, %v; quiero 4", len(p.Entradas), err)
	}
}

// RF-46: acción y usuario se combinan; usuario_id es el operador, no el autorizante.
func TestConsultar_FiltroAccionYUsuario(t *testing.T) {
	e := nuevoEntorno(t, accionPrueba, accionOtra)
	dia := time.Date(2026, 12, 16, 15, 0, 0, 0, time.UTC)
	anaPrueba := e.insertar(dia, e.usuario, ptr(e.dueno), accionPrueba, nil, "{}")
	anaOtra := e.insertar(dia, e.usuario, nil, accionOtra, nil, "{}")
	duenoPrueba := e.insertar(dia, e.dueno, nil, accionPrueba, nil, "{}")

	casos := []struct {
		query  string
		quiero []int64
	}{
		{"", []int64{duenoPrueba, anaOtra, anaPrueba}},
		{"&accion=" + accionPrueba, []int64{duenoPrueba, anaPrueba}},
		{"&usuario_id=" + itoa(e.usuario), []int64{anaOtra, anaPrueba}},
		{"&accion=" + accionPrueba + "&usuario_id=" + itoa(e.usuario), []int64{anaPrueba}},
		// El Dueño autorizó la de Ana pero solo hizo la suya.
		{"&usuario_id=" + itoa(e.dueno), []int64{duenoPrueba}},
	}
	for _, c := range casos {
		p, err := e.srv.Consultar(t.Context(), filtroOK(t, "desde=2026-12-16&hasta=2026-12-16"+c.query))
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(ids(p), c.quiero) {
			t.Errorf("filtro %q = %v; quiero %v", c.query, ids(p), c.quiero)
		}
	}
}

// RF-46, RN-21: nombres de usuario, autorizante y dispositivo; nulos donde corresponde.
func TestConsultar_NombresYAutorizante(t *testing.T) {
	e := nuevoEntorno(t, accionPrueba)
	dia := time.Date(2026, 12, 16, 13, 5, 3, 0, time.UTC)
	conPIN := e.insertar(dia, e.usuario, ptr(e.dueno), accionPrueba, ptr(845), `{"motivo":"Vencido","monto_centavos":120000}`)
	sinPIN := e.insertar(dia.Add(time.Minute), e.dueno, nil, accionPrueba, nil, "{}")

	p, err := e.srv.Consultar(t.Context(), filtroOK(t, "desde=2026-12-16&hasta=2026-12-16"))
	if err != nil || len(p.Entradas) != 2 {
		t.Fatalf("consulta = %d entradas, %v", len(p.Entradas), err)
	}
	b, a := p.Entradas[1], p.Entradas[0] // más nuevo primero
	if a.ID != sinPIN || b.ID != conPIN {
		t.Fatalf("ids = %d, %d", a.ID, b.ID)
	}
	if b.Usuario.ID != e.usuario || b.Usuario.Nombre != "Ana" || b.Autorizante == nil || b.Autorizante.ID != e.dueno ||
		b.Autorizante.Nombre != "Dueño" || b.Dispositivo.ID != e.caja || b.Dispositivo.Nombre != "Caja PC" ||
		b.Accion != accionPrueba || b.Entidad != "venta" || b.EntidadID == nil || *b.EntidadID != 845 {
		t.Errorf("entrada con PIN = %+v", b)
	}
	if !b.FechaHora.Equal(dia) {
		t.Errorf("FechaHora = %v; quiero %v", b.FechaHora, dia)
	}
	if a.Autorizante != nil || a.EntidadID != nil {
		t.Errorf("sin PIN: autorizante %v, entidad_id %v; quiero nil", a.Autorizante, a.EntidadID)
	}
}

// RNF-04, RN-21: el detalle sale redactado en cualquier nivel; los enteros grandes no pierden precisión.
func TestConsultar_DetalleRedactado(t *testing.T) {
	e := nuevoEntorno(t, accionPrueba)
	crudo := `{"motivo":"x","monto_centavos":9007199254740993,"pin":"4321","anidado":{"token":"abc123","lista":[{"clave":"secreta"}]}}`
	e.insertar(time.Date(2026, 12, 16, 15, 0, 0, 0, time.UTC), e.usuario, nil, accionPrueba, nil, crudo)

	p, err := e.srv.Consultar(t.Context(), filtroOK(t, "desde=2026-12-16&hasta=2026-12-16"))
	if err != nil || len(p.Entradas) != 1 {
		t.Fatalf("consulta = %d entradas, %v", len(p.Entradas), err)
	}
	salida := string(p.Entradas[0].Detalle)
	for _, secreto := range []string{"4321", "abc123", "secreta"} {
		if strings.Contains(salida, secreto) {
			t.Errorf("el detalle deja ver %q: %s", secreto, salida)
		}
	}
	if !strings.Contains(salida, "9007199254740993") || !strings.Contains(salida, registro.Redactado) {
		t.Errorf("detalle = %s; quiero el entero exacto y %s", salida, registro.Redactado)
	}
	dec := json.NewDecoder(bytes.NewReader(p.Entradas[0].Detalle))
	dec.UseNumber()
	var m map[string]any
	if err := dec.Decode(&m); err != nil || m["motivo"] != "x" {
		t.Errorf("detalle no es un objeto JSON válido: %s (%v)", salida, err)
	}
}

// RF-46: la lectura no escribe ni se audita.
func TestConsultar_SoloLectura(t *testing.T) {
	e := nuevoEntorno(t, accionPrueba)
	e.insertar(time.Date(2026, 12, 16, 15, 0, 0, 0, time.UTC), e.usuario, nil, accionPrueba, nil, "{}")
	antes := e.contar("SELECT count(*) FROM log_auditoria")
	if _, err := e.srv.Consultar(t.Context(), filtroOK(t, "desde=2026-12-16&hasta=2026-12-16")); err != nil {
		t.Fatal(err)
	}
	if _, err := e.srv.Filtros(t.Context()); err != nil {
		t.Fatal(err)
	}
	if n := e.contar("SELECT count(*) FROM log_auditoria"); n != antes {
		t.Errorf("log_auditoria: %d filas tras consultar; quiero %d", n, antes)
	}
}

// RF-46: el catálogo ordenado sale del Servicio; los usuarios incluyen a los dados de baja.
func TestFiltros_CatalogoYUsuariosDeBaja(t *testing.T) {
	e := nuevoEntorno(t, accionPrueba, "ZETA_ACCION", accionOtra)
	beto := e.nuevoUsuario("Beto", "CAJERO")
	if _, err := e.base.Escritor().ExecContext(t.Context(), "UPDATE usuario SET activo = 0 WHERE id = ?", beto); err != nil {
		t.Fatal(err)
	}
	f, err := e.srv.Filtros(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	// Alfabético: PRUEBA_ANULAR < PRUEBA_DESCUENTO < ZETA_ACCION.
	if want := []string{accionPrueba, accionOtra, "ZETA_ACCION"}; !reflect.DeepEqual(f.Acciones, want) {
		t.Errorf("acciones = %v; quiero %v", f.Acciones, want)
	}
	var vistoBeto, vistoAna bool
	for i, u := range f.Usuarios {
		if i > 0 && f.Usuarios[i-1].Nombre > u.Nombre {
			t.Errorf("usuarios fuera de orden por nombre: %v", f.Usuarios)
		}
		switch u.ID {
		case beto:
			vistoBeto = true
			if u.Activo || u.Nombre != "Beto" || u.Rol != "CAJERO" {
				t.Errorf("Beto = %+v", u)
			}
		case e.usuario:
			vistoAna = u.Activo && u.Rol == "CAJERO"
		}
	}
	if !vistoBeto || !vistoAna {
		t.Errorf("usuarios = %+v; quiero Ana activa y Beto de baja", f.Usuarios)
	}
	b, _ := json.Marshal(f)
	if strings.Contains(string(b), "pin") || strings.Contains(string(b), "hash") {
		t.Errorf("Filtros expone datos de PIN: %s", b)
	}
}
