// T-AND1-01 tanda 1: vincular, listar, dar de baja y desvincular celulares
// (RF-23, RN-21, CP-103, CP-104, P8, P9, P10).
//
// Contrato:
//
//	const AccionDispositivoVinculado = "DISPOSITIVO_VINCULADO"
//	const AccionDispositivoRevocado = "DISPOSITIVO_REVOCADO"
//	func Acciones() []string
//	const TipoPWA = "PWA"
//	type Olvidador interface{ OlvidarVerificacion(dispositivoID int64) } // *usuarios.Servicio
//	NuevoCelulares(b *db.Base, r reloj.Reloj, c *Codigos, a *auditoria.Servicio, d Desconectador, o Olvidador) *Celulares
//	(*Celulares) Vincular(ctx, codigo registro.Secreto, nombre string) (Vinculacion, error)
//	    // Vinculacion{Token registro.Secreto; Dispositivo Dispositivo}
//	    // ErrCodigoInvalido (se mira antes que el nombre), ErrNombreInvalido, ErrNombreRepetido
//	(*Celulares) Listar(ctx) ([]Celular, error) // {ID; Nombre; VinculadoEn time.Time; UltimoUso *time.Time}
//	(*Celulares) Baja(ctx, id int64, aut usuarios.Autorizacion, operadorID, dispositivoID int64) error // ErrCelularNoExiste
//	func DesvincularCelulares(ctx, q db.Ejecutor, ahora time.Time) (int, error)
package sesion_test

import (
	"database/sql"
	"errors"
	"strings"
	"sync"
	"testing"

	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/usuarios"
)

type olvidadorFalso struct {
	mu  sync.Mutex
	ids []int64
}

func (o *olvidadorFalso) OlvidarVerificacion(id int64) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.ids = append(o.ids, id)
}

type entornoCel struct {
	*entorno
	cod  *sesion.Codigos
	cel  *sesion.Celulares
	desc *desconectadorFalso
	olv  *olvidadorFalso
}

func nuevoEntornoCel(t *testing.T) *entornoCel {
	t.Helper()
	e := &entornoCel{entorno: nuevoEntorno(t), desc: &desconectadorFalso{}, olv: &olvidadorFalso{}}
	e.cod, e.cel = e.servicioCel()
	return e
}

// servicioCel arma otro servicio de celulares sobre la misma base, con sus propios códigos.
func (e *entornoCel) servicioCel() (*sesion.Codigos, *sesion.Celulares) {
	cod := sesion.NuevosCodigos(e.reloj)
	aud := auditoria.NuevoServicio(e.reloj, e.base, sesion.Acciones()...)
	return cod, sesion.NuevoCelulares(e.base, e.reloj, cod, aud, e.desc, e.olv)
}

func (e *entornoCel) vincular(nombre string) sesion.Vinculacion {
	e.t.Helper()
	v, err := e.cel.Vincular(e.t.Context(), e.cod.Nuevo().Codigo, nombre)
	if err != nil {
		e.t.Fatalf("Vincular %q: %v", nombre, err)
	}
	return v
}

const contarPWA = "SELECT count(*) FROM dispositivo WHERE tipo = 'PWA'"

// CP-103 RN-21: queda vinculado, con el hash del token y auditado, sin código ni token.
func TestVincular_GuardaYAudita(t *testing.T) {
	e := nuevoEntornoCel(t)
	cajaAntes := e.dispositivo(e.caja)
	cod := e.cod.Nuevo().Codigo
	v, err := e.cel.Vincular(t.Context(), cod, "  Celu de Ana  ")
	if err != nil {
		t.Fatal(err)
	}
	if v.Dispositivo.Tipo != "PWA" || v.Dispositivo.Nombre != "Celu de Ana" || v.Token == "" {
		t.Errorf("vinculación = %+v", v.Dispositivo)
	}
	var hash sql.NullString
	var activo int
	var operador sql.NullInt64
	if err := e.base.Lector().QueryRowContext(t.Context(),
		"SELECT token_hash, activo, operador_usuario_id FROM dispositivo WHERE id = ?", v.Dispositivo.ID).
		Scan(&hash, &activo, &operador); err != nil {
		t.Fatal(err)
	}
	if hash.String != sesion.HashToken(v.Token) || activo != 1 || operador.Valid {
		t.Errorf("fila: hash correcto %v, activo %d, operador %v", hash.String == sesion.HashToken(v.Token), activo, operador)
	}
	if d, err := e.svc.Verificar(t.Context(), v.Token); err != nil || d != v.Dispositivo {
		t.Errorf("Verificar = %+v, %v", d, err)
	}
	if e.dispositivo(e.caja) != cajaAntes {
		t.Error("vincular tocó «Caja PC»")
	}
	fs := e.auditorias("DISPOSITIVO_VINCULADO")
	if len(fs) != 1 || fs[0].entidad != "dispositivo" || fs[0].entidadID.Int64 != v.Dispositivo.ID ||
		!strings.Contains(fs[0].detalle, "Celu de Ana") {
		t.Fatalf("auditoría = %+v", fs)
	}
	todo := e.todaLaAuditoria()
	for que, secreto := range map[string]string{"código": string(cod), "token": string(v.Token), "hash": hash.String} {
		if strings.Contains(todo, secreto) {
			t.Errorf("la auditoría trae el %s", que)
		}
	}
}

// CP-103: dos pedidos a la vez con un código dan un alta, un rechazo, una fila y una auditoría.
func TestVincular_DosALaVezConUnCodigo(t *testing.T) {
	for range 20 {
		e := nuevoEntornoCel(t)
		cod := e.cod.Nuevo().Codigo
		var wg sync.WaitGroup
		errs := make([]error, 2)
		arrancar := make(chan struct{})
		for i, n := range []string{"Uno", "Dos"} {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-arrancar
				_, errs[i] = e.cel.Vincular(t.Context(), cod, n)
			}()
		}
		close(arrancar)
		wg.Wait()
		ganaron, rechazados := 0, 0
		for _, err := range errs {
			switch {
			case err == nil:
				ganaron++
			case errors.Is(err, sesion.ErrCodigoInvalido):
				rechazados++
			default:
				t.Fatalf("error inesperado: %v", err)
			}
		}
		if ganaron != 1 || rechazados != 1 || e.contar(contarPWA) != 1 || len(e.auditorias("DISPOSITIVO_VINCULADO")) != 1 {
			t.Fatalf("altas %d, rechazos %d, filas %d", ganaron, rechazados, e.contar(contarPWA))
		}
	}
}

// P8: nombre obligatorio, hasta 40 letras (no bytes); uno malo no quema el código.
func TestVincular_Nombre(t *testing.T) {
	e := nuevoEntornoCel(t)
	cod := e.cod.Nuevo().Codigo
	for _, n := range []string{"", "   ", strings.Repeat("ñ", 41)} {
		if _, err := e.cel.Vincular(t.Context(), cod, n); !errors.Is(err, sesion.ErrNombreInvalido) {
			t.Errorf("%q: %v", n, err)
		}
	}
	e.vincular("Depósito")
	cod = e.cod.Nuevo().Codigo
	for _, n := range []string{"Depósito", "DEPÓSITO", " depósito ", "Caja PC", "caja pc"} {
		if _, err := e.cel.Vincular(t.Context(), cod, n); !errors.Is(err, sesion.ErrNombreRepetido) {
			t.Errorf("%q: %v; quiero ErrNombreRepetido", n, err)
		}
	}
	if _, err := e.cel.Vincular(t.Context(), cod, strings.Repeat("ñ", 40)); err != nil {
		t.Errorf("40 letras con el mismo código = %v", err)
	}
	if n := e.contar(contarPWA); n != 2 {
		t.Errorf("filas PWA = %d; quiero 2", n)
	}
}

// CP-103: el nombre repetido se controla al guardar: dos códigos a la vez con el mismo nombre dan una sola alta, y el
// código del que perdió sigue sirviendo.
func TestVincular_MismoNombreConDosCodigosALaVez(t *testing.T) {
	for range 20 {
		e := nuevoEntornoCel(t)
		cod2, cel2 := e.servicioCel()
		servicios := []*sesion.Celulares{e.cel, cel2}
		codigos := []registro.Secreto{e.cod.Nuevo().Codigo, cod2.Nuevo().Codigo}
		var wg sync.WaitGroup
		errs := make([]error, 2)
		for i := range 2 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				_, errs[i] = servicios[i].Vincular(t.Context(), codigos[i], "Mostrador")
			}()
		}
		wg.Wait()
		perdio := 0
		if errs[1] != nil {
			perdio = 1
		}
		if errs[1-perdio] != nil || !errors.Is(errs[perdio], sesion.ErrNombreRepetido) || e.contar(contarPWA) != 1 {
			t.Fatalf("errores %v, filas %d", errs, e.contar(contarPWA))
		}
		if _, err := servicios[perdio].Vincular(t.Context(), codigos[perdio], "Otro"); err != nil {
			t.Fatalf("el código del que perdió = %v", err)
		}
	}
}

// CP-103: con un código malo no se revela qué nombres existen, y cuenta como intento.
func TestVincular_CodigoMaloAntesQueElNombre(t *testing.T) {
	e := nuevoEntornoCel(t)
	cod := e.cod.Nuevo().Codigo
	for _, n := range []string{"Caja PC", "", strings.Repeat("a", 41), "Caja PC", "Libre"} {
		if _, err := e.cel.Vincular(t.Context(), otroCodigo(cod), n); !errors.Is(err, sesion.ErrCodigoInvalido) {
			t.Errorf("%q: %v", n, err)
		}
	}
	if _, err := e.cel.Vincular(t.Context(), cod, "Libre"); !errors.Is(err, sesion.ErrCodigoInvalido) {
		t.Errorf("tras 5 errores = %v", err)
	}
}

// CP-104 P10: la baja deja la fila sin token ni operador, audita, corta el WebSocket y olvida la verificación.
func TestBaja(t *testing.T) {
	e := nuevoEntornoCel(t)
	v := e.vincular("Celu")
	otro := e.vincular("Otro")
	e.ejecutar("UPDATE dispositivo SET operador_usuario_id = ? WHERE id = ?", e.dueno, v.Dispositivo.ID)
	aut := usuarios.Autorizacion{AutorizadoPor: e.dueno}
	if err := e.cel.Baja(t.Context(), v.Dispositivo.ID, aut, e.dueno, e.caja); err != nil {
		t.Fatal(err)
	}
	if n := e.contar(`SELECT count(*) FROM dispositivo WHERE id = ? AND activo = 0 AND deleted_at IS NOT NULL
		AND token_hash IS NULL AND operador_usuario_id IS NULL`, v.Dispositivo.ID); n != 1 {
		t.Error("la fila no quedó de baja")
	}
	if _, err := e.svc.Verificar(t.Context(), v.Token); !errors.Is(err, sesion.ErrSinSesion) {
		t.Errorf("el token dado de baja = %v", err)
	}
	if _, err := e.svc.Verificar(t.Context(), otro.Token); err != nil {
		t.Errorf("la baja alcanzó a otro celular: %v", err)
	}
	if c := e.desc.cerrados(); len(c) != 1 || c[0] != v.Dispositivo.ID {
		t.Errorf("CerrarDispositivo = %v", c)
	}
	if len(e.olv.ids) != 1 || e.olv.ids[0] != v.Dispositivo.ID {
		t.Errorf("OlvidarVerificacion = %v", e.olv.ids)
	}
	fs := e.auditorias("DISPOSITIVO_REVOCADO")
	if len(fs) != 1 || fs[0].usuario != e.dueno || fs[0].autorizadoPor.Int64 != e.dueno ||
		fs[0].entidadID.Int64 != v.Dispositivo.ID || !strings.Contains(fs[0].detalle, "Celu") {
		t.Fatalf("auditoría = %+v", fs)
	}
	if strings.Contains(e.todaLaAuditoria(), string(v.Token)) {
		t.Error("la auditoría trae el token")
	}

	// P9: «Caja PC», uno ya dado de baja y uno inexistente no están en la lista.
	for nombre, id := range map[string]int64{"Caja PC": e.caja, "ya dado de baja": v.Dispositivo.ID, "inexistente": 9999} {
		if err := e.cel.Baja(t.Context(), id, aut, e.dueno, e.caja); !errors.Is(err, sesion.ErrCelularNoExiste) {
			t.Errorf("%s: %v", nombre, err)
		}
	}
	if n := e.contar("SELECT count(*) FROM dispositivo WHERE id = ? AND activo = 1", e.caja); n != 1 || len(e.auditorias("DISPOSITIVO_REVOCADO")) != 1 {
		t.Error("una baja rechazada tocó algo")
	}
	// El nombre queda libre.
	e.vincular("Celu")
}

// P9: la lista trae solo celulares activos.
func TestListar(t *testing.T) {
	e := nuevoEntornoCel(t)
	a := e.vincular("A")
	b := e.vincular("B")
	if err := e.cel.Baja(t.Context(), b.Dispositivo.ID, usuarios.Autorizacion{AutorizadoPor: e.dueno}, e.dueno, e.caja); err != nil {
		t.Fatal(err)
	}
	l, err := e.cel.Listar(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(l) != 1 || l[0].ID != a.Dispositivo.ID || l[0].Nombre != "A" || !l[0].VinculadoEn.Equal(inicio) {
		t.Errorf("Listar = %+v", l)
	}
}

// P10 (restaurar): desvincular todos cuenta solo los PWA activos y deja «Caja PC» como estaba.
func TestDesvincularCelulares(t *testing.T) {
	e := nuevoEntornoCel(t)
	em := e.emparejar()
	a, b, c := e.vincular("A"), e.vincular("B"), e.vincular("C")
	if err := e.cel.Baja(t.Context(), c.Dispositivo.ID, usuarios.Autorizacion{AutorizadoPor: e.dueno}, e.dueno, e.caja); err != nil {
		t.Fatal(err)
	}
	cajaAntes := e.dispositivo(e.caja)
	var n int
	if err := e.base.EnTransaccion(t.Context(), func(tx db.Ejecutor) error {
		var err error
		n, err = sesion.DesvincularCelulares(t.Context(), tx, e.reloj.Ahora())
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Errorf("desvinculados = %d; quiero 2", n)
	}
	for _, v := range []sesion.Vinculacion{a, b} {
		if _, err := e.svc.Verificar(t.Context(), v.Token); !errors.Is(err, sesion.ErrSinSesion) {
			t.Errorf("%s: %v", v.Dispositivo.Nombre, err)
		}
	}
	if e.contar(contarPWA+" AND (activo = 1 OR deleted_at IS NULL OR token_hash IS NOT NULL)") != 0 {
		t.Error("quedó un celular sin dar de baja")
	}
	if e.dispositivo(e.caja) != cajaAntes {
		t.Error("tocó «Caja PC»")
	}
	if _, err := e.svc.Verificar(t.Context(), em.Token); err != nil {
		t.Errorf("la caja perdió la sesión: %v", err)
	}
}
