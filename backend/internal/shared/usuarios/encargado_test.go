// T-AND1-04 tanda 1: alta y administración del Encargado y vista simple (RF-26, RF-99, RN-21, RN-30, CP-127, CP-128).
//
// Contrato:
//
//	CrearUsuario(ctx, rol, nombre, pin, aut, operadorID, dispositivoID) (Usuario, error)  // rol CAJERO o ENCARGADO
//	Usuario.VistaSimple bool (JSON vista_simple); un Encargado nace con true
//	FijarVistaSimple(ctx, id, valor, aut, operadorID, dispositivoID) error  // audita USUARIO_VISTA_SIMPLE {antes, despues}
//	PersonaDe(ctx, id) (nombre string, vistaSimple bool, err error)
//	ErrSoloCajero en PermisosDe y FijarPermisos de un Encargado (HTTP 409 solo_cajero)
//	PUT /api/usuarios/{id}/vista-simple {vista_simple, pin} → 204
package usuarios_test

import (
	"errors"
	"slices"
	"strconv"
	"testing"

	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/usuarios"
)

const pinEncargado = "5678"

// encargado da de alta a un Encargado con pinEncargado.
func (e *entorno) encargado(nombre string) usuarios.Usuario {
	e.t.Helper()
	d, err := e.svc.Dueno(e.t.Context())
	if err != nil {
		e.t.Fatal(err)
	}
	u, err := e.svc.CrearUsuario(e.t.Context(), "ENCARGADO", nombre, registro.Secreto(pinEncargado),
		usuarios.Autorizacion{AutorizadoPor: d.ID}, d.ID, e.caja)
	if err != nil {
		e.t.Fatalf("CrearUsuario: %v", err)
	}
	return u
}

func (e *entorno) columna(id int64, col string) string {
	e.t.Helper()
	var s string
	if err := e.base.Lector().QueryRowContext(e.t.Context(), "SELECT CAST("+col+" AS TEXT) FROM usuario WHERE id = ?", id).Scan(&s); err != nil {
		e.t.Fatal(err)
	}
	return s
}

func (e *entorno) detalleDe(accion string) map[string]any {
	e.t.Helper()
	var ultimo map[string]any
	for _, f := range e.auditoria() {
		if f.accion == accion {
			ultimo = detalleComoMapa(e.t, f.detalle)
		}
	}
	return ultimo
}

// RF-26: el Encargado se crea con vista simple y la auditoría dice el rol; el Cajero, sin ella.
func TestCrearUsuario_Encargado(t *testing.T) {
	e := nuevoEntorno(t)
	e.duenoConPIN()
	m := e.encargado("Marta")
	if m.Rol != "ENCARGADO" || !m.VistaSimple || !m.Activo || !m.TienePIN {
		t.Errorf("usuario = %+v", m)
	}
	if got := e.columna(m.ID, "rol") + "/" + e.columna(m.ID, "vista_simple"); got != "ENCARGADO/1" {
		t.Errorf("guardado %s", got)
	}
	if d := e.detalleDe(usuarios.AccionUsuarioCreado); d["rol"] != "ENCARGADO" || d["nombre"] != "Marta" {
		t.Errorf("detalle = %v", d)
	}
	a := e.cajero("Ana")
	if a.VistaSimple || e.columna(a.ID, "vista_simple") != "0" {
		t.Errorf("la cajera nació con vista simple")
	}
	if d := e.detalleDe(usuarios.AccionUsuarioCreado); d["rol"] != "CAJERO" {
		t.Errorf("detalle del Cajero = %v", d)
	}
	lista, err := e.svc.ListarActivos(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	var encontrado bool
	for _, u := range lista {
		if u.ID == m.ID {
			encontrado = u.VistaSimple && u.Rol == "ENCARGADO"
		}
	}
	if !encontrado {
		t.Errorf("ListarActivos no trae al Encargado con su vista simple: %+v", lista)
	}
}

// RN-21: no se crea otro Dueño ni un rol inventado.
func TestCrearUsuario_RolInvalido(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	antes := len(e.usuarios())
	for _, rol := range []string{"DUENO", "ADMIN", "", "encargado"} {
		if _, err := e.svc.CrearUsuario(t.Context(), rol, "Intruso"+rol, "9911", usuarios.Autorizacion{AutorizadoPor: dueno}, dueno, e.caja); err == nil {
			t.Errorf("rol %q: se creó", rol)
		}
	}
	if len(e.usuarios()) != antes {
		t.Error("quedaron usuarios")
	}
}

// ADR 0107: el PIN no se repite entre roles.
func TestEncargado_PINRepetido(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	aut := usuarios.Autorizacion{AutorizadoPor: dueno}
	e.encargado("Marta")
	for _, c := range []struct{ rol, pin string }{{"ENCARGADO", pinCentinela}, {"CAJERO", pinEncargado}, {"ENCARGADO", pinEncargado}} {
		_, err := e.svc.CrearUsuario(t.Context(), c.rol, "Otro"+c.rol+c.pin, registro.Secreto(c.pin), aut, dueno, e.caja)
		if !errors.Is(err, usuarios.ErrPINRepetido) {
			t.Errorf("%+v: err = %v", c, err)
		}
	}
}

// CP-127: el Encargado no opera la caja: con PIN bueno o malo, lo mismo que un id inexistente; sin intentos ni auditoría.
func TestEncargado_NoOperaLaCaja(t *testing.T) {
	e := nuevoEntorno(t)
	e.duenoConPIN()
	m := e.encargado("Marta")
	antes := len(e.auditoria())
	for i := 0; i < 7; i++ {
		for _, c := range []struct {
			id  int64
			pin string
		}{{m.ID, pinEncargado}, {m.ID, "1111"}, {99_999, pinEncargado}} {
			if _, err := e.svc.CambiarOperador(t.Context(), e.caja, c.id, registro.Secreto(c.pin)); !errors.Is(err, usuarios.ErrPINIncorrecto) {
				t.Fatalf("vuelta %d, %+v: err = %v; quiero ErrPINIncorrecto", i, c, err)
			}
		}
	}
	if n, h := e.intentos(m.ID); n != 0 || h != "" {
		t.Errorf("intentos=%d bloqueado=%q; no se cuentan", n, h)
	}
	if len(e.auditoria()) != antes {
		t.Errorf("auditó %d filas", len(e.auditoria())-antes)
	}
	if e.columnaOperador(e.caja).Valid {
		t.Error("quedó guardado como operador de la caja")
	}
}

// RN-30: un Encargado guardado en la caja no opera: cae en el Dueño sin verificar, como una baja.
func TestEncargado_GuardadoEnLaCajaNoOpera(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	m := e.encargado("Marta")
	if _, err := e.base.Escritor().ExecContext(t.Context(), "UPDATE dispositivo SET operador_usuario_id = ? WHERE id = ?", m.ID, e.caja); err != nil {
		t.Fatal(err)
	}
	op, err := e.svc.OperadorDe(t.Context(), e.caja)
	if err != nil {
		t.Fatal(err)
	}
	if op.UsuarioID != dueno || op.Rol != "DUENO" || op.DuenoVerificado {
		t.Errorf("opera %+v", op)
	}
}

// CP-127: en el celular sí entra, sin llave de Dueño, y sigue operando en el pedido siguiente.
func TestEncargado_EntraEnElCelular(t *testing.T) {
	e := nuevoEntorno(t)
	e.duenoConPIN()
	m := e.encargado("Marta")
	disp := e.celular("Celu")
	op, llave, err := e.svc.EntrarCelular(t.Context(), disp, m.ID, pinEncargado)
	if err != nil || llave != "" || op.Rol != operador.RolEncargado || op.DuenoVerificado {
		t.Fatalf("op = %+v llave %v err %v", op, llave != "", err)
	}
	for que, leer := range map[string]func() (operador.Operador, error){
		"OperadorCelular": func() (operador.Operador, error) { return e.svc.OperadorCelular(t.Context(), disp, "") },
		"SesionCelular":   func() (operador.Operador, error) { return e.svc.SesionCelular(t.Context(), disp, "") },
	} {
		got, err := leer()
		if err != nil || got.UsuarioID != m.ID || got.Rol != operador.RolEncargado {
			t.Errorf("%s = %+v, %v", que, got, err)
		}
	}
}

// RN-21: los PIN del Dueño mal puestos por un Encargado cuentan contra él, nunca contra el Dueño.
func TestEncargado_FallosDelPINDuenoCuentanContraEl(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	m := e.encargado("Marta")
	ctx := operador.Con(t.Context(), operador.Operador{UsuarioID: m.ID, Rol: operador.RolEncargado, DispositivoID: e.caja})
	if err := e.pedirDueno(ctx, e.caja, pinOtro); !errors.Is(err, usuarios.ErrPINIncorrecto) {
		t.Fatalf("err = %v", err)
	}
	if n, _ := e.intentos(m.ID); n != 1 {
		t.Errorf("intentos del Encargado = %d; quiero 1", n)
	}
	if n, _ := e.intentos(dueno); n != 0 {
		t.Errorf("intentos del Dueño = %d; quiero 0", n)
	}
}

// RF-26 RN-21: PIN, desbloqueo, baja y reactivación valen para el Encargado y conservan la vista simple.
func TestEncargado_Administracion(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	m := e.encargado("Marta")
	aut := usuarios.Autorizacion{AutorizadoPor: dueno}
	ctx := t.Context()
	for que, f := range map[string]func() error{
		"cambiar PIN": func() error { return e.svc.CambiarPINCajero(ctx, m.ID, "8765", aut, dueno, e.caja) },
		"desbloquear": func() error { return e.svc.DesbloquearCajero(ctx, m.ID, aut, dueno, e.caja) },
	} {
		if err := f(); err != nil {
			t.Fatalf("%s: %v", que, err)
		}
	}
	if err := e.svc.DarDeBajaCajero(ctx, m.ID, aut, dueno, e.caja); err != nil {
		t.Fatal(err)
	}
	if err := e.svc.ReactivarCajero(ctx, m.ID, aut, dueno, e.caja); err != nil {
		t.Fatal(err)
	}
	if got := e.columna(m.ID, "rol") + "/" + e.columna(m.ID, "activo") + "/" + e.columna(m.ID, "vista_simple"); got != "ENCARGADO/1/1" {
		t.Errorf("tras reactivar: %s", got)
	}
}

// RN-30: los permisos sueltos son solo de los cajeros.
func TestEncargado_SinPermisosDeCajero(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	m := e.encargado("Marta")
	if _, err := e.svc.PermisosDe(t.Context(), m.ID); !errors.Is(err, usuarios.ErrSoloCajero) {
		t.Errorf("PermisosDe: %v", err)
	}
	err := e.svc.FijarPermisos(t.Context(), m.ID, usuarios.Permisos{Descuentos: true}, usuarios.Autorizacion{AutorizadoPor: dueno}, dueno, e.caja)
	if !errors.Is(err, usuarios.ErrSoloCajero) {
		t.Errorf("FijarPermisos: %v", err)
	}
	ctx := operador.Con(t.Context(), operador.Operador{UsuarioID: m.ID, Rol: operador.RolEncargado})
	if puede, err := e.svc.CajeroPuede(ctx, nil, usuarios.PermisoDescuentos); err != nil || puede {
		t.Errorf("CajeroPuede = %v, %v", puede, err)
	}
}

// RF-99 RN-21: la vista simple la fija el Dueño para cualquiera activo (también él) y queda auditada solo si cambia.
func TestFijarVistaSimple(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	m, a := e.encargado("Marta"), e.cajero("Ana")
	aut := usuarios.Autorizacion{AutorizadoPor: dueno}
	ctx := t.Context()
	const accion = "USUARIO_VISTA_SIMPLE"
	fijar := func(id int64, v bool) error { return e.svc.FijarVistaSimple(ctx, id, v, aut, dueno, e.caja) }
	for i, c := range []struct {
		id    int64
		valor bool
	}{{m.ID, false}, {a.ID, true}, {dueno, true}} {
		if err := fijar(c.id, c.valor); err != nil {
			t.Fatalf("%+v: %v", c, err)
		}
		nombre, simple, err := e.svc.PersonaDe(ctx, c.id)
		if err != nil || nombre == "" || simple != c.valor {
			t.Errorf("PersonaDe(%d) = %q %v %v", c.id, nombre, simple, err)
		}
		if n := e.cuentaAud(accion, ""); n != i+1 {
			t.Errorf("auditorías = %d; quiero %d", n, i+1)
		}
		if d := e.detalleDe(accion); d["antes"] != !c.valor || d["despues"] != c.valor {
			t.Errorf("detalle = %v", d)
		}
	}
	if err := fijar(a.ID, true); err != nil || e.cuentaAud(accion, "") != 3 {
		t.Errorf("sin cambio: err %v, auditorías %d", err, e.cuentaAud(accion, ""))
	}
	if err := e.svc.DarDeBajaCajero(ctx, a.ID, aut, dueno, e.caja); err != nil {
		t.Fatal(err)
	}
	for _, id := range []int64{a.ID, 99_999} {
		if err := fijar(id, false); !errors.Is(err, usuarios.ErrNoExiste) {
			t.Errorf("usuario %d: %v", id, err)
		}
	}
	// CP-128: no cambia rol ni permisos.
	if got := e.columna(m.ID, "rol") + "/" + e.columna(m.ID, "puede_descuentos"); got != "ENCARGADO/0" {
		t.Errorf("cambió: %s", got)
	}
}

func nombresDe(t *testing.T, r respuesta) []string {
	t.Helper()
	lista, _ := r.json(t)["usuarios"].([]any)
	var n []string
	for _, x := range lista {
		n = append(n, x.(map[string]any)["nombre"].(string))
	}
	return n
}

// RF-26: alta por API; sin «rol» es Cajero; otro rol, 400; el formato del PIN dice «encargado».
func TestHTTPUsuarios_AltaEncargado(t *testing.T) {
	e := nuevoEntorno(t)
	e.duenoConPIN()
	h := e.servidorHTTP()
	r := e.pedir(h, "POST", "/api/usuarios", `{"nombre":"Marta","rol":"ENCARGADO","pin_cajero":"5678","pin":"7391"}`)
	if r.codigo != 201 {
		t.Fatalf("alta: %d %s", r.codigo, r.cuerpo)
	}
	if u, _ := r.json(t)["usuario"].(map[string]any); u["rol"] != "ENCARGADO" || u["vista_simple"] != true {
		t.Errorf("usuario = %v", u)
	}
	r = e.pedir(h, "POST", "/api/usuarios", `{"nombre":"Ana","pin_cajero":"2222","pin":"7391"}`)
	if u, _ := r.json(t)["usuario"].(map[string]any); u["rol"] != "CAJERO" || u["vista_simple"] != false {
		t.Errorf("sin rol: %s", r.cuerpo)
	}
	for _, rol := range []string{"DUENO", "ADMIN"} {
		exigirError(t, e.pedir(h, "POST", "/api/usuarios", `{"nombre":"Beto","rol":"`+rol+`","pin_cajero":"1111","pin":"7391"}`),
			400, "datos_invalidos", "")
	}
	exigirError(t, e.pedir(h, "POST", "/api/usuarios", `{"nombre":"Beto","rol":"ENCARGADO","pin_cajero":"11","pin":"7391"}`),
		400, "pin_formato", "El PIN del encargado tiene que tener de 4 a 8 números.")
}

// CP-127: la lista por defecto no trae encargados (ningún cliente viejo los ofrece para operar); el Dueño los ve con bajas.
func TestHTTPUsuarios_ListaSinEncargados(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	e.cajero("Ana")
	e.encargado("Marta")
	h := e.servidorHTTP()
	if r := e.pedir(h, "GET", "/api/usuarios", ""); slices.Contains(nombresDe(t, r), "Marta") { // Dueño sin verificar
		t.Errorf("la lista para operar trae al Encargado: %s", r.cuerpo)
	}
	e.pedir(h, "POST", "/api/operador", `{"usuario_id":`+itoa(e.usuarios()[1].id)+`,"pin":"4321"}`)
	if r := e.pedir(h, "GET", "/api/usuarios?incluir_bajas=1", ""); slices.Contains(nombresDe(t, r), "Marta") {
		t.Errorf("un Cajero ve al Encargado: %s", r.cuerpo)
	}
	e.pedir(h, "POST", "/api/operador", `{"usuario_id":`+itoa(dueno)+`,"pin":"7391"}`)
	if n := nombresDe(t, e.pedir(h, "GET", "/api/usuarios", "")); slices.Contains(n, "Marta") || !slices.Contains(n, "Ana") {
		t.Errorf("por defecto: %v", n)
	}
	r := e.pedir(h, "GET", "/api/usuarios?incluir_bajas=1", "")
	if n := nombresDe(t, r); !slices.Contains(n, "Marta") {
		t.Errorf("con bajas: %v", n)
	}
	for _, x := range r.json(t)["usuarios"].([]any) {
		u := x.(map[string]any)
		if _, hay := u["vista_simple"]; !hay || (u["nombre"] == "Marta" && u["vista_simple"] != true) {
			t.Errorf("vista_simple: %v", u)
		}
	}
}

// RF-99 RN-21: la vista simple por API pide el PIN del Dueño.
func TestHTTPUsuarios_VistaSimple(t *testing.T) {
	e := nuevoEntorno(t)
	e.duenoConPIN()
	a := e.cajero("Ana")
	h := e.servidorHTTP()
	ruta := "/api/usuarios/" + strconv.FormatInt(a.ID, 10) + "/vista-simple"
	exigirError(t, e.pedir(h, "PUT", ruta, `{"vista_simple":true}`), 409, "pin_requerido", "")
	exigirError(t, e.pedir(h, "PUT", ruta, `{"vista_simple":true,"pin":"73915"}`), 403, "pin_incorrecto", "")
	exigirError(t, e.pedir(h, "PUT", ruta, `{"pin":"7391"}`), 400, "datos_invalidos", "")
	exigirError(t, e.pedir(h, "PUT", "/api/usuarios/999/vista-simple", `{"vista_simple":true,"pin":"7391"}`), 404, "no_existe", "")
	if r := e.pedir(h, "PUT", ruta, `{"vista_simple":true,"pin":"7391"}`); r.codigo != 204 {
		t.Fatalf("%d %s", r.codigo, r.cuerpo)
	}
	if e.columna(a.ID, "vista_simple") != "1" {
		t.Error("no se guardó")
	}
}

// RN-30: los permisos de un Encargado, 409 solo_cajero.
func TestHTTPUsuarios_PermisosSoloCajero(t *testing.T) {
	e := nuevoEntorno(t)
	e.duenoConPIN()
	m := e.encargado("Marta")
	h := e.servidorHTTP()
	ruta := "/api/usuarios/" + itoa(m.ID) + "/permisos"
	const msj = "Estos permisos son solo de los cajeros."
	exigirError(t, e.pedir(h, "GET", ruta, ""), 409, "solo_cajero", msj)
	exigirError(t, e.pedir(h, "PUT", ruta, `{"descuentos":true,"abrir_cajon":false,"devoluciones":false,"pin":"7391"}`), 409, "solo_cajero", msj)
}
