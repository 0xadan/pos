// RF-91, CP-72, HU-06 @PC-4 «Nota para el turno siguiente» (T-PC4-08): notas para quien abre el turno
// siguiente. Integración con SQLite temporal y reloj falso.
package servicio_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/operador"
)

func (e *entorno) cajero(nombre string) int64 {
	e.t.Helper()
	ahora := db.Fecha(e.reloj.Ahora())
	return e.exec(`INSERT INTO usuario (nombre, rol, pin_hash, created_at, updated_at)
		VALUES (?, 'CAJERO', '$argon2id$prueba', ?, ?)`, nombre, ahora, ahora)
}

// RF-91 CP-72: el Dueño deja una nota; queda pendiente con su usuario y hora.
func TestCrearNota_QuedaPendienteConUsuarioYHora(t *testing.T) {
	e := nuevoEntorno(t)
	n, err := e.svc.CrearNota(conCaja(t), "  Controlar vencimiento de lácteos ")
	if err != nil {
		t.Fatal(err)
	}
	if n.Texto != "Controlar vencimiento de lácteos" || n.Hecha() || n.CreadaPorID != e.dueno || n.CreadaPor != "Dueño" || !n.CreadaEn.Equal(apertura) {
		t.Errorf("nota = %+v", n)
	}
}

// RF-91: hasta 200 caracteres (cuenta caracteres, no bytes); vacía o más larga, error y nada guardado.
func TestCrearNota_Limites(t *testing.T) {
	e := nuevoEntorno(t)
	if _, err := e.svc.CrearNota(conCaja(t), strings.Repeat("ñ", 200)); err != nil {
		t.Errorf("200 caracteres: %v", err)
	}
	for nombre, c := range map[string]struct {
		texto  string
		quiero error
	}{
		"vacía":      {"", dominio.ErrNotaVacia},
		"espacios":   {"  \t ", dominio.ErrNotaVacia},
		"201 letras": {strings.Repeat("a", 201), dominio.ErrNotaLarga},
	} {
		if _, err := e.svc.CrearNota(conCaja(t), c.texto); !errors.Is(err, c.quiero) {
			t.Errorf("%s: err = %v; quiero %v", nombre, err, c.quiero)
		}
	}
	if n := e.contar("SELECT count(*) FROM nota_turno"); n != 1 {
		t.Errorf("notas guardadas = %d; quiero 1", n)
	}
}

// CP-72: una nota pendiente con el turno cerrado aparece al abrir el siguiente (se lista sin turno) y la
// marca hecha un cajero deja su usuario y hora; ya no vuelve a aparecer y sigue en «hechas».
func TestNotas_MarcarHechaGuardaUsuarioYHora(t *testing.T) {
	e := nuevoEntorno(t)
	creada, err := e.svc.CrearNota(conCaja(t), "Controlar vencimiento de lácteos")
	if err != nil {
		t.Fatal(err)
	}
	otra, _ := e.svc.CrearNota(conCaja(t), "Pedir bolsas")

	// Turno siguiente: abre la caja y ve las dos pendientes en orden de creación.
	e.abrir(0)
	pend, err := e.svc.ListarNotas(conCaja(t), dominio.NotasPendientes)
	if err != nil || len(pend) != 2 || pend[0].ID != creada.ID || pend[1].ID != otra.ID {
		t.Fatalf("pendientes = %+v, %v", pend, err)
	}

	cajero := e.cajero("Lucía")
	e.reloj.Avanzar(3 * time.Hour)
	ctx := operador.Con(conCaja(t), operador.Operador{UsuarioID: cajero, Rol: "CAJERO", DispositivoID: e.caja})
	hecha, err := e.svc.MarcarNotaHecha(ctx, creada.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !hecha.Hecha() || hecha.HechaPorID != cajero || hecha.HechaPor != "Lucía" || !hecha.HechaEn.Equal(apertura.Add(3*time.Hour)) {
		t.Errorf("hecha = %+v", hecha)
	}

	pend, _ = e.svc.ListarNotas(conCaja(t), dominio.NotasPendientes)
	if len(pend) != 1 || pend[0].ID != otra.ID {
		t.Errorf("pendientes tras marcar = %+v; quiero solo la de bolsas", pend)
	}
	hechas, _ := e.svc.ListarNotas(conCaja(t), dominio.NotasHechas)
	if len(hechas) != 1 || hechas[0].ID != creada.ID || hechas[0].HechaPor != "Lucía" {
		t.Errorf("hechas = %+v", hechas)
	}
	todas, _ := e.svc.ListarNotas(conCaja(t), dominio.NotasTodas)
	if len(todas) != 2 {
		t.Errorf("todas = %d; quiero 2", len(todas))
	}
}

// RF-91: la nota la deja el operador del momento (un Cajero), no siempre el Dueño.
func TestCrearNota_AtribuyeAlOperador(t *testing.T) {
	e := nuevoEntorno(t)
	cajero := e.cajero("Lucía")
	ctx := operador.Con(conCaja(t), operador.Operador{UsuarioID: cajero, Rol: "CAJERO", DispositivoID: e.caja})
	n, err := e.svc.CrearNota(ctx, "Limpiar la heladera")
	if err != nil || n.CreadaPorID != cajero || n.CreadaPor != "Lucía" {
		t.Errorf("nota = %+v, %v", n, err)
	}
}

// RF-91: una nota hecha no se vuelve a marcar (conserva quién y cuándo); una inexistente da 404.
func TestMarcarNotaHecha_UnaSolaVezOInexistente(t *testing.T) {
	e := nuevoEntorno(t)
	n, _ := e.svc.CrearNota(conCaja(t), "Algo")
	if _, err := e.svc.MarcarNotaHecha(conCaja(t), n.ID); err != nil {
		t.Fatal(err)
	}
	e.reloj.Avanzar(time.Hour)
	if _, err := e.svc.MarcarNotaHecha(conCaja(t), n.ID); !errors.Is(err, dominio.ErrNotaYaHecha) {
		t.Errorf("segunda marca: %v; quiero ErrNotaYaHecha", err)
	}
	if _, err := e.svc.MarcarNotaHecha(conCaja(t), 999); !errors.Is(err, dominio.ErrNotaNoExiste) {
		t.Errorf("inexistente: %v; quiero ErrNotaNoExiste", err)
	}
	got, _ := e.svc.ListarNotas(conCaja(t), dominio.NotasHechas)
	if len(got) != 1 || !got[0].HechaEn.Equal(apertura) {
		t.Errorf("la hora de la primera marca cambió: %+v", got)
	}
}

// RF-91 (las notas nunca se borran): la base lo impide, y tampoco se cambia el texto ni se desmarca.
func TestNotaTurno_SoloAgregadoEnLaBase(t *testing.T) {
	e := nuevoEntorno(t)
	n, _ := e.svc.CrearNota(conCaja(t), "Algo")
	_, _ = e.svc.MarcarNotaHecha(conCaja(t), n.ID)
	for _, q := range []string{
		"DELETE FROM nota_turno",
		"UPDATE nota_turno SET texto = 'otro'",
		"UPDATE nota_turno SET hecha_por = NULL, hecha_en = NULL",
		"UPDATE nota_turno SET hecha_en = '2030-01-01T00:00:00.000Z'",
	} {
		if _, err := e.base.Escritor().ExecContext(t.Context(), q); err == nil {
			t.Errorf("%s: la base lo permitió", q)
		}
	}
	if got, _ := e.svc.ListarNotas(conCaja(t), dominio.NotasTodas); len(got) != 1 || got[0].Texto != "Algo" || !got[0].Hecha() {
		t.Errorf("la nota cambió: %+v", got)
	}
}

// RF-91: filtro inválido.
func TestParsearFiltroNotas(t *testing.T) {
	for in, quiero := range map[string]dominio.FiltroNotas{"": dominio.NotasPendientes, "hechas": dominio.NotasHechas, "todas": dominio.NotasTodas} {
		if got, err := dominio.ParsearFiltroNotas(in); err != nil || got != quiero {
			t.Errorf("%q = %v, %v", in, got, err)
		}
	}
	if _, err := dominio.ParsearFiltroNotas("x"); !errors.Is(err, dominio.ErrEstadoNotas) {
		t.Errorf("filtro inválido: %v", err)
	}
}

// RF-91, maestro 7.2 (CAJA_TURNO ||--o{ NOTA_TURNO): la nota guarda el turno abierto al escribirla,
// o nada si no había turno; el dato no se cambia después.
func TestCrearNota_GuardaElTurnoDeOrigen(t *testing.T) {
	e := nuevoEntorno(t)
	sin, err := e.svc.CrearNota(conCaja(t), "Sin turno")
	if err != nil {
		t.Fatal(err)
	}
	if sin.TurnoOrigenID != 0 {
		t.Errorf("sin turno abierto, TurnoOrigenID = %d; quiero 0", sin.TurnoOrigenID)
	}
	tu := e.abrir(0)
	con, err := e.svc.CrearNota(conCaja(t), "Con turno")
	if err != nil {
		t.Fatal(err)
	}
	if con.TurnoOrigenID != tu.ID {
		t.Errorf("TurnoOrigenID = %d; quiero %d", con.TurnoOrigenID, tu.ID)
	}
	if _, err := e.base.Escritor().ExecContext(t.Context(), "UPDATE nota_turno SET turno_origen_id = NULL WHERE id = ?", con.ID); err == nil {
		t.Error("la base permitió cambiar el turno de origen")
	}
	if _, err := e.base.Escritor().ExecContext(t.Context(), "UPDATE nota_turno SET turno_origen_id = ? WHERE id = ?", tu.ID, sin.ID); err == nil {
		t.Error("la base permitió poner turno de origen después")
	}
}

// RN-29: una nota escrita sin conexión entra con su hora; si es de antes de abrir este turno, queda sin turno.
func TestCrearNotaTx_AnteriorALaAperturaQuedaSinTurno(t *testing.T) {
	e := nuevoEntorno(t)
	turno := e.abrir(0)
	e.reloj.Avanzar(time.Hour)
	for _, c := range []struct {
		texto  string
		cuando time.Time
		quiero int64
	}{
		{"de antes", turno.Apertura.Add(-time.Minute), 0},
		{"justo al abrir", turno.Apertura, turno.ID},
		{"de ahora", turno.Apertura.Add(time.Minute), turno.ID},
	} {
		err := e.base.EnTransaccion(conCaja(t), func(tx db.Ejecutor) error {
			_, err := e.svc.CrearNotaTx(conCaja(t), tx, c.texto, c.cuando)
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		var origen int64
		var creada string
		if err := e.base.Lector().QueryRowContext(t.Context(), "SELECT coalesce(turno_origen_id, 0), creada_en FROM nota_turno WHERE texto = ?", c.texto).Scan(&origen, &creada); err != nil {
			t.Fatal(err)
		}
		if origen != c.quiero || creada != db.Fecha(c.cuando) {
			t.Errorf("%s: turno %d, creada %s; quiero %d, %s", c.texto, origen, creada, c.quiero, db.Fecha(c.cuando))
		}
	}
}
