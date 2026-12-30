// T-PC4-02 tanda 1: alta, baja y cambio de PIN de Cajeros, listado (RF-26 PC-4,
// RN-21 «usuarios», supuestos 1, 5 y 13 del plan).
package usuarios_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/usuarios"
)

// RF-26 RN-21: el alta crea un CAJERO activo con PIN hasheado y audita USUARIO_CREADO con autorizante.
func TestCrearCajero_AltaAuditadaSinPIN(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	u, err := e.svc.CrearUsuario(t.Context(), "CAJERO", "  Ana  ", registro.Secreto(pinCajero),
		usuarios.Autorizacion{AutorizadoPor: dueno}, dueno, e.caja)
	if err != nil {
		t.Fatal(err)
	}
	if u.Nombre != "Ana" || u.Rol != "CAJERO" || !u.TienePIN || !u.Activo || u.ID == dueno {
		t.Fatalf("usuario = %+v; quiero Ana, CAJERO, con PIN y activo", u)
	}
	h := e.pinHash(u.ID)
	if !h.Valid || strings.Contains(h.String, pinCajero) {
		t.Errorf("pin_hash = %v; quiero un hash que no contenga el PIN", h)
	}
	var f *filaAuditoria
	for _, x := range e.auditoria() {
		if x.accion == usuarios.AccionUsuarioCreado {
			f = &x
		}
	}
	if f == nil || f.usuario != dueno || !f.autorizadoPor.Valid || f.autorizadoPor.Int64 != dueno ||
		f.entidadID.Int64 != u.ID || f.dispositivo != e.caja {
		t.Fatalf("auditoría USUARIO_CREADO = %+v", f)
	}
	sinSecretos(t, "auditoría USUARIO_CREADO", f.detalle, h.String, pinCajero)
}

// RF-26: nombre de 1 a 40 caracteres; sin repetidos entre activos (sin distinguir mayúsculas); PIN de 4 a 8.
func TestCrearCajero_Validaciones(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	aut := usuarios.Autorizacion{AutorizadoPor: dueno}
	crear := func(nombre, pin string) error {
		_, err := e.svc.CrearUsuario(t.Context(), "CAJERO", nombre, registro.Secreto(pin), aut, dueno, e.caja)
		return err
	}
	for _, n := range []string{"", "   ", strings.Repeat("a", 41)} {
		if err := crear(n, pinCajero); !errors.Is(err, usuarios.ErrNombreInvalido) {
			t.Errorf("nombre %q: err = %v; quiero ErrNombreInvalido", n, err)
		}
	}
	if err := crear(strings.Repeat("a", 40), pinCajero); err != nil { // límite: 40 sí
		t.Errorf("nombre de 40: %v", err)
	}
	for _, p := range []string{"123", "123456789", "12a4"} {
		if err := crear("Beto", p); !errors.Is(err, usuarios.ErrFormatoPIN) {
			t.Errorf("PIN %q: err = %v; quiero ErrFormatoPIN", p, err)
		}
	}
	if err := crear("Beto", "8642"); err != nil {
		t.Fatal(err)
	}
	if err := crear("BETO", pinCajero); !errors.Is(err, usuarios.ErrNombreRepetido) {
		t.Errorf("repetido sin distinguir mayúsculas: err = %v; quiero ErrNombreRepetido", err)
	}
	if got := e.cuentaAud(usuarios.AccionUsuarioCreado, ""); got != 2 {
		t.Errorf("USUARIO_CREADO = %d; quiero 2 (los rechazos no auditan alta)", got)
	}
}

// RF-26: la baja es lógica (activo=0), audita USUARIO_DESACTIVADO, libera el nombre y no se repite.
func TestDarDeBajaCajero(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	c := e.cajero("Ana")
	aut := usuarios.Autorizacion{AutorizadoPor: dueno}
	if err := e.svc.DarDeBajaCajero(t.Context(), c.ID, aut, dueno, e.caja); err != nil {
		t.Fatal(err)
	}
	var activo int64
	if err := e.base.Lector().QueryRowContext(t.Context(), "SELECT activo FROM usuario WHERE id = ?", c.ID).Scan(&activo); err != nil || activo != 0 {
		t.Fatalf("activo = %d, %v; quiero 0 (la fila queda)", activo, err)
	}
	if got := e.cuentaAud(usuarios.AccionUsuarioDesactivado, ""); got != 1 {
		t.Errorf("USUARIO_DESACTIVADO = %d; quiero 1", got)
	}
	if err := e.svc.DarDeBajaCajero(t.Context(), c.ID, aut, dueno, e.caja); !errors.Is(err, usuarios.ErrNoExiste) {
		t.Errorf("segunda baja: err = %v; quiero ErrNoExiste", err)
	}
	if err := e.svc.DarDeBajaCajero(t.Context(), 9999, aut, dueno, e.caja); !errors.Is(err, usuarios.ErrNoExiste) {
		t.Errorf("baja de inexistente: err = %v; quiero ErrNoExiste", err)
	}
	if err := e.svc.DarDeBajaCajero(t.Context(), dueno, aut, dueno, e.caja); !errors.Is(err, usuarios.ErrEsDueno) {
		t.Errorf("baja del Dueño: err = %v; quiero ErrEsDueno", err)
	}
	e.cajero("Ana") // el nombre quedó libre
	// Un dado de baja no puede ser operador (HU-03: usuario inactivo = PIN incorrecto).
	if _, err := e.svc.CambiarOperador(t.Context(), e.caja, c.ID, registro.Secreto(pinCajero)); !errors.Is(err, usuarios.ErrPINIncorrecto) {
		t.Errorf("CambiarOperador a un dado de baja: err = %v; quiero PIN incorrecto", err)
	}
}

// RF-32 supuesto 8: la baja limpia (NULL) el operador de los dispositivos que lo tenían, en la misma transacción.
func TestDarDeBajaCajero_LimpiaOperadorDeDispositivos(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	visor := e.otroDispositivo()
	c := e.cajero("Ana")
	otro := e.cajero("Beto")
	for _, d := range []int64{e.caja, visor} {
		if _, err := e.svc.CambiarOperador(t.Context(), d, c.ID, registro.Secreto(pinCajero)); err != nil {
			t.Fatal(err)
		}
	}
	// Beto opera en un tercero que no se toca.
	otroDisp := e.otroDispositivo()
	if _, err := e.svc.CambiarOperador(t.Context(), otroDisp, otro.ID, registro.Secreto(pinCajero)); err != nil {
		t.Fatal(err)
	}
	if err := e.svc.DarDeBajaCajero(t.Context(), c.ID, usuarios.Autorizacion{AutorizadoPor: dueno}, dueno, e.caja); err != nil {
		t.Fatal(err)
	}
	for _, d := range []int64{e.caja, visor} {
		op, err := e.svc.OperadorDe(t.Context(), d)
		if err != nil || op.UsuarioID != dueno || op.Rol != "DUENO" || op.DuenoVerificado {
			t.Errorf("dispositivo %d: operador = %+v, %v; quiero Dueño sin verificar", d, op, err)
		}
		if col := e.columnaOperador(d); col.Valid {
			t.Errorf("dispositivo %d: operador_usuario_id = %v; quiero NULL", d, col)
		}
	}
	if op, _ := e.svc.OperadorDe(t.Context(), otroDisp); op.UsuarioID != otro.ID {
		t.Errorf("el dispositivo de Beto cambió: %+v", op)
	}
}

// RN-21 supuesto 5: cambiar el PIN limpia contador y bloqueo, el viejo ya no sirve y se audita sin PIN.
func TestCambiarPINCajero(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	c := e.cajero("Ana")
	ctx := t.Context()
	for i := 0; i < 5; i++ {
		_, _ = e.svc.CambiarOperador(ctx, e.caja, c.ID, registro.Secreto(pinCajeroMal))
	}
	if n, h := e.intentos(c.ID); n != 5 || h == "" {
		t.Fatalf("preparación: intentos=%d bloqueado=%q", n, h)
	}
	antes := e.pinHash(c.ID).String
	aut := usuarios.Autorizacion{AutorizadoPor: dueno}
	if err := e.svc.CambiarPINCajero(ctx, c.ID, registro.Secreto("5678"), aut, dueno, e.caja); err != nil {
		t.Fatal(err)
	}
	if n, h := e.intentos(c.ID); n != 0 || h != "" {
		t.Errorf("tras cambiar el PIN intentos=%d bloqueado=%q; quiero 0 y NULL", n, h)
	}
	if e.pinHash(c.ID).String == antes {
		t.Error("el hash no cambió")
	}
	if _, err := e.svc.CambiarOperador(ctx, e.caja, c.ID, registro.Secreto(pinCajero)); !errors.Is(err, usuarios.ErrPINIncorrecto) {
		t.Errorf("PIN viejo: err = %v; quiero PIN incorrecto", err)
	}
	if _, err := e.svc.CambiarOperador(ctx, e.caja, c.ID, registro.Secreto("5678")); err != nil {
		t.Errorf("PIN nuevo: %v", err)
	}
	var f *filaAuditoria
	for _, x := range e.auditoria() {
		if x.accion == usuarios.AccionUsuarioPINCambiado {
			f = &x
		}
	}
	if f == nil || f.autorizadoPor.Int64 != dueno || f.entidadID.Int64 != c.ID {
		t.Fatalf("auditoría USUARIO_PIN_CAMBIADO = %+v", f)
	}
	sinSecretos(t, "USUARIO_PIN_CAMBIADO", f.detalle, e.pinHash(c.ID).String, "5678", pinCajero)
}

// RF-26: errores del cambio de PIN: formato, inexistente, Dueño.
func TestCambiarPINCajero_Errores(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	c := e.cajero("Ana")
	aut := usuarios.Autorizacion{AutorizadoPor: dueno}
	if err := e.svc.CambiarPINCajero(t.Context(), c.ID, registro.Secreto("12"), aut, dueno, e.caja); !errors.Is(err, usuarios.ErrFormatoPIN) {
		t.Errorf("formato: err = %v", err)
	}
	if err := e.svc.CambiarPINCajero(t.Context(), 9999, registro.Secreto("5678"), aut, dueno, e.caja); !errors.Is(err, usuarios.ErrNoExiste) {
		t.Errorf("inexistente: err = %v", err)
	}
	if err := e.svc.CambiarPINCajero(t.Context(), dueno, registro.Secreto("5678"), aut, dueno, e.caja); !errors.Is(err, usuarios.ErrEsDueno) {
		t.Errorf("Dueño: err = %v", err)
	}
	if got := e.cuentaAud(usuarios.AccionUsuarioPINCambiado, ""); got != 0 {
		t.Errorf("USUARIO_PIN_CAMBIADO = %d; los errores no auditan", got)
	}
}

// RF-26: ListarActivos trae solo activos, el Dueño primero y después por nombre; el bloqueo vencido sale nil.
func TestListarActivos(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	e.cajero("Zoe")
	b := e.cajero("beto")
	a := e.cajero("Ana")
	if err := e.svc.DarDeBajaCajero(t.Context(), b.ID, usuarios.Autorizacion{AutorizadoPor: dueno}, dueno, e.caja); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 5; i++ {
		_, _ = e.svc.CambiarOperador(t.Context(), e.caja, a.ID, registro.Secreto(pinCajeroMal))
	}
	lista, err := e.svc.ListarActivos(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	var nombres []string
	for _, u := range lista {
		nombres = append(nombres, u.Nombre)
	}
	if got := strings.Join(nombres, ","); got != "Dueño,Ana,Zoe" || lista[0].ID != dueno || lista[0].Rol != "DUENO" {
		t.Fatalf("lista = %v; quiero Dueño,Ana,Zoe con el Dueño primero", nombres)
	}
	if lista[1].BloqueadoHasta == nil || !lista[1].BloqueadoHasta.Equal(inicio.Add(5*time.Minute)) {
		t.Errorf("Ana.BloqueadoHasta = %v; quiero %v", lista[1].BloqueadoHasta, inicio.Add(5*time.Minute))
	}
	if lista[2].BloqueadoHasta != nil {
		t.Errorf("Zoe.BloqueadoHasta = %v; quiero nil", lista[2].BloqueadoHasta)
	}
	e.reloj.Avanzar(5 * time.Minute) // vencido: nil
	lista, _ = e.svc.ListarActivos(t.Context())
	if lista[1].BloqueadoHasta != nil {
		t.Errorf("bloqueo vencido: BloqueadoHasta = %v; quiero nil", lista[1].BloqueadoHasta)
	}
}

// RF-46: el catálogo suma las acciones nuevas y la auditoría las acepta.
func TestAcciones_CatalogoUsuarios(t *testing.T) {
	quiero := map[string]string{
		usuarios.AccionUsuarioCreado:      "USUARIO_CREADO",
		usuarios.AccionUsuarioDesactivado: "USUARIO_DESACTIVADO",
		usuarios.AccionUsuarioPINCambiado: "USUARIO_PIN_CAMBIADO",
		usuarios.AccionUsuarioBloqueado:   "USUARIO_BLOQUEADO",
	}
	e := nuevoEntorno(t)
	id := e.dueno()
	for got, want := range quiero {
		if got != want {
			t.Errorf("constante = %q; quiero %q", got, want)
		}
		found := false
		for _, a := range usuarios.Acciones() {
			found = found || a == want
		}
		if !found {
			t.Errorf("Acciones() no trae %s", want)
		}
		if _, err := e.aud.RegistrarSolo(t.Context(), auditoria.Entrada{
			UsuarioID: id, DispositivoID: e.caja, Accion: want, Entidad: "usuario", EntidadID: &id,
		}); err != nil {
			t.Errorf("auditoría rechaza %s: %v", want, err)
		}
	}
}
