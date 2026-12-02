// RN-21 / RF-46 (emparejar es un cambio de configuración: PIN del Dueño y
// LOG_AUDITORIA en la misma transacción) y RNF-04 (token por dispositivo;
// en la base solo su hash). Plan T-PC1-08 (a), "Sesión por dispositivo":
// RequierePIN antes de la transacción; UPDATE de dispositivo + auditoría
// juntos; reemparejar reemplaza el token. SQLite en t.TempDir(), reloj falso.
// T-PC1-08 (a).
package sesion_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/usuarios"
)

// RN-21 RF-46 RNF-04: con el PIN correcto guarda HashToken(token) y
// ultimo_uso con la hora del reloj, y audita CONFIGURACION_CAMBIADA
// "emparejado" del Dueño en «Caja PC», sin el token ni el hash.
func TestEmparejar_PINCorrecto_GuardaHashYAudita(t *testing.T) {
	e := nuevoEntorno(t)
	e.reloj.Avanzar(90 * time.Second)
	em := e.emparejar()

	if len(string(em.Token)) != 43 {
		t.Errorf("token de %d caracteres; quiero 43", len(string(em.Token)))
	}
	quieroDisp := sesion.Dispositivo{ID: e.caja, Nombre: "Caja PC", Tipo: "CAJA"}
	if em.Dispositivo != quieroDisp {
		t.Errorf("dispositivo = %+v; quiero %+v", em.Dispositivo, quieroDisp)
	}
	if em.Reemparejado {
		t.Error("primera vez marcada como reemparejado")
	}

	f := e.dispositivo(e.caja)
	if !f.tokenHash.Valid || f.tokenHash.String != sesion.HashToken(em.Token) {
		t.Errorf("token_hash = %v; quiero HashToken(token)", f.tokenHash)
	}
	ahora := db.Fecha(e.reloj.Ahora())
	if !f.ultimoUso.Valid || f.ultimoUso.String != ahora || f.updatedAt != ahora {
		t.Errorf("ultimo_uso/updated_at = %v/%s; quiero %s (reloj falso)", f.ultimoUso, f.updatedAt, ahora)
	}

	fs := e.auditorias(auditoria.AccionConfiguracionCambiada)
	if len(fs) != 1 {
		t.Fatalf("filas CONFIGURACION_CAMBIADA = %d; quiero 1", len(fs))
	}
	e.revisarEmparejado(fs[0], "emparejado")
	if fs[0].fechaHora != ahora {
		t.Errorf("fecha_hora = %s; quiero %s", fs[0].fechaHora, ahora)
	}
	todo := e.todaLaAuditoria()
	if strings.Contains(todo, string(em.Token)) || strings.Contains(todo, sesion.HashToken(em.Token)) {
		t.Error("el token o su hash aparecen en log_auditoria")
	}
	if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = ?", usuarios.AccionPINRechazado); n != 0 {
		t.Errorf("PIN_RECHAZADO = %d; quiero 0", n)
	}
}

// RN-21 RNF-04: volver a emparejar audita "reemparejado", reemplaza el
// token y el anterior deja de valer.
func TestEmparejar_Reemparejar_InvalidaTokenViejo(t *testing.T) {
	e := nuevoEntorno(t)
	viejo := e.emparejar()
	e.reloj.Avanzar(time.Hour)
	nuevo := e.emparejar()

	if !nuevo.Reemparejado {
		t.Error("segunda vez no marcada como reemparejado")
	}
	if nuevo.Token == viejo.Token {
		t.Fatal("reemparejar devolvió el mismo token")
	}
	if _, err := e.svc.Verificar(t.Context(), viejo.Token); !errors.Is(err, sesion.ErrSinSesion) {
		t.Errorf("Verificar(token viejo) = %v; quiero ErrSinSesion", err)
	}
	d, err := e.svc.Verificar(t.Context(), nuevo.Token)
	if err != nil || d.ID != e.caja {
		t.Errorf("Verificar(token nuevo) = %+v, %v; quiero «Caja PC»", d, err)
	}
	fs := e.auditorias(auditoria.AccionConfiguracionCambiada)
	if len(fs) != 2 {
		t.Fatalf("filas CONFIGURACION_CAMBIADA = %d; quiero 2", len(fs))
	}
	e.revisarEmparejado(fs[0], "emparejado")
	e.revisarEmparejado(fs[1], "reemparejado")
	if f := e.dispositivo(e.caja); f.ultimoUso.String != db.Fecha(e.reloj.Ahora()) {
		t.Errorf("ultimo_uso = %v; quiero la hora del segundo emparejar", f.ultimoUso)
	}
}

// RN-21: rechazos. Nada cambia en dispositivo y no hay auditoría de éxito;
// el PIN incorrecto o con formato malo queda auditado por RequierePIN.
func TestEmparejar_Rechazos(t *testing.T) {
	casos := []struct {
		nombre     string
		modo       modo
		preparar   func(e *entorno)
		pin        registro.Secreto
		quiero     []error // alguno de estos (errors.Is)
		rechazados int     // filas PIN_RECHAZADO esperadas
	}{
		{nombre: "PIN incorrecto", pin: pinMalo, quiero: []error{usuarios.ErrPINIncorrecto}, rechazados: 1},
		{nombre: "PIN con letras", pin: "12ab", quiero: []error{usuarios.ErrFormatoPIN}, rechazados: 1},
		{nombre: "PIN vacío", pin: "", quiero: []error{usuarios.ErrFormatoPIN}, rechazados: 1},
		{nombre: "PIN de 9 dígitos", pin: "123456789", quiero: []error{usuarios.ErrFormatoPIN}, rechazados: 1},
		{nombre: "sin Dueño", modo: sinDueno, pin: pinBueno, quiero: []error{usuarios.ErrSinDueno}},
		{nombre: "Dueño sin PIN", modo: sinPIN, pin: pinBueno,
			quiero: []error{usuarios.ErrPINSinConfigurar, usuarios.ErrSinDueno}},
		{nombre: "Dueño inactivo", pin: pinBueno, quiero: []error{usuarios.ErrSinDueno},
			preparar: func(e *entorno) { e.ejecutar("UPDATE usuario SET activo = 0 WHERE id = ?", e.dueno) }},
		{nombre: "«Caja PC» inactiva", pin: pinBueno, quiero: []error{sesion.ErrDispositivoNoDisponible},
			preparar: func(e *entorno) { e.ejecutar("UPDATE dispositivo SET activo = 0 WHERE id = ?", e.caja) }},
		{nombre: "«Caja PC» borrada", pin: pinBueno, quiero: []error{sesion.ErrDispositivoNoDisponible},
			preparar: func(e *entorno) {
				e.ejecutar("UPDATE dispositivo SET deleted_at = ? WHERE id = ?", db.Fecha(inicio), e.caja)
			}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			e := armar(t, c.modo)
			if c.preparar != nil {
				c.preparar(e)
			}
			antes := e.dispositivo(e.caja)
			e.reloj.Avanzar(time.Minute)

			em, err := e.svc.Emparejar(t.Context(), c.pin)
			ok := false
			for _, q := range c.quiero {
				ok = ok || errors.Is(err, q)
			}
			if !ok {
				t.Errorf("Emparejar = %v; quiero alguno de %v", err, c.quiero)
			}
			if em.Token != "" {
				t.Error("devolvió un token con error")
			}
			if despues := e.dispositivo(e.caja); despues != antes {
				t.Errorf("la fila del dispositivo cambió: %+v → %+v", antes, despues)
			}
			if fs := e.auditorias(auditoria.AccionConfiguracionCambiada); len(fs) != 0 {
				t.Errorf("CONFIGURACION_CAMBIADA = %d; quiero 0", len(fs))
			}
			rech := e.auditorias(usuarios.AccionPINRechazado)
			if len(rech) != c.rechazados {
				t.Fatalf("PIN_RECHAZADO = %d; quiero %d", len(rech), c.rechazados)
			}
			for _, f := range rech {
				// RequierePIN con Accion CONFIGURACION_CAMBIADA y «Caja PC».
				if f.dispositivo != e.caja || !strings.Contains(f.detalle, auditoria.AccionConfiguracionCambiada) {
					t.Errorf("rechazo auditado = %+v; quiero en «Caja PC» con accion_solicitada CONFIGURACION_CAMBIADA", f)
				}
				if strings.Contains(f.detalle, string(c.pin)) && c.pin != "" {
					t.Error("el PIN aparece en el detalle del rechazo")
				}
			}
		})
	}
}

// RN-21, ADR 0005: si falla la auditoría, el UPDATE del dispositivo se revierte.
func TestEmparejar_Atomico(t *testing.T) {
	e := nuevoEntorno(t)
	e.ejecutar(`CREATE TRIGGER prueba_falla BEFORE INSERT ON log_auditoria
		WHEN NEW.accion = 'CONFIGURACION_CAMBIADA'
		BEGIN SELECT RAISE(ABORT, 'falla de prueba'); END`)
	antes := e.dispositivo(e.caja)
	e.reloj.Avanzar(time.Minute)

	if _, err := e.svc.Emparejar(t.Context(), pinBueno); err == nil {
		t.Fatal("Emparejar con la auditoría rota = nil; quiero error")
	}
	if despues := e.dispositivo(e.caja); despues != antes || despues.tokenHash.Valid {
		t.Errorf("dispositivo = %+v; quiero sin cambios (token_hash NULL)", despues)
	}
	if n := e.contar("SELECT count(*) FROM dispositivo WHERE token_hash IS NOT NULL"); n != 0 {
		t.Errorf("dispositivos con token = %d; quiero 0", n)
	}
}

// RNF-04: Verificar acepta solo el token vigente de un dispositivo activo y
// sin baja; no escribe (ultimo_uso igual).
func TestVerificar_Casos(t *testing.T) {
	e := nuevoEntorno(t)
	em := e.emparejar()
	caja := sesion.Dispositivo{ID: e.caja, Nombre: "Caja PC", Tipo: "CAJA"}

	d, err := e.svc.Verificar(t.Context(), em.Token)
	if err != nil || d != caja {
		t.Fatalf("Verificar(válido) = %+v, %v; quiero %+v", d, err, caja)
	}

	antes := e.dispositivo(e.caja)
	e.reloj.Avanzar(time.Hour)
	for _, tok := range []registro.Secreto{
		"", "desconocido", registro.Secreto(sesion.HashToken(em.Token)), // el hash no sirve de token
		em.Token + "x", registro.Secreto(strings.ToUpper(string(em.Token))),
	} {
		if d, err := e.svc.Verificar(t.Context(), tok); !errors.Is(err, sesion.ErrSinSesion) {
			t.Errorf("Verificar(token inválido) = %+v, %v; quiero ErrSinSesion", d, err)
		}
	}
	if _, err := e.svc.Verificar(t.Context(), em.Token); err != nil {
		t.Fatalf("Verificar(válido) otra vez = %v", err)
	}
	if despues := e.dispositivo(e.caja); despues != antes {
		t.Errorf("Verificar escribió: %+v → %+v", antes, despues)
	}

	t.Run("dispositivo inactivo", func(t *testing.T) {
		e := nuevoEntorno(t)
		em := e.emparejar()
		e.ejecutar("UPDATE dispositivo SET activo = 0 WHERE id = ?", e.caja)
		if _, err := e.svc.Verificar(t.Context(), em.Token); !errors.Is(err, sesion.ErrSinSesion) {
			t.Errorf("Verificar con el dispositivo inactivo = %v; quiero ErrSinSesion", err)
		}
	})
	t.Run("dispositivo borrado", func(t *testing.T) {
		e := nuevoEntorno(t)
		em := e.emparejar()
		e.ejecutar("UPDATE dispositivo SET deleted_at = ? WHERE id = ?", db.Fecha(inicio), e.caja)
		if _, err := e.svc.Verificar(t.Context(), em.Token); !errors.Is(err, sesion.ErrSinSesion) {
			t.Errorf("Verificar con el dispositivo borrado = %v; quiero ErrSinSesion", err)
		}
	})
}

// RNF-04: MarcarUso actualiza ultimo_uso con la hora del reloj (lo llama /ws).
func TestMarcarUso(t *testing.T) {
	e := nuevoEntorno(t)
	em := e.emparejar()
	e.reloj.Avanzar(3 * time.Hour)
	if err := e.svc.MarcarUso(t.Context(), em.Dispositivo.ID); err != nil {
		t.Fatalf("MarcarUso = %v", err)
	}
	f := e.dispositivo(e.caja)
	if !f.ultimoUso.Valid || f.ultimoUso.String != db.Fecha(e.reloj.Ahora()) {
		t.Errorf("ultimo_uso = %v; quiero %s", f.ultimoUso, db.Fecha(e.reloj.Ahora()))
	}
	if !f.tokenHash.Valid || f.tokenHash.String != sesion.HashToken(em.Token) {
		t.Error("MarcarUso tocó token_hash")
	}
	// No audita: no es una acción de RN-21.
	if fs := e.auditorias(auditoria.AccionConfiguracionCambiada); len(fs) != 1 {
		t.Errorf("CONFIGURACION_CAMBIADA = %d; quiero 1 (solo el emparejar)", len(fs))
	}
}

// Revisión ronda 1, ítem 5: MarcarUso no toca un dispositivo inactivo, dado
// de baja o inexistente; devuelve ErrSinSesion.
func TestMarcarUso_SoloDispositivoActivo(t *testing.T) {
	casos := map[string]string{
		"inactivo":     "UPDATE dispositivo SET activo = 0 WHERE id = ?",
		"dado de baja": "UPDATE dispositivo SET deleted_at = '2026-12-01T12:00:00.000Z' WHERE id = ?",
		"no existe":    "",
	}
	for nombre, q := range casos {
		t.Run(nombre, func(t *testing.T) {
			e := nuevoEntorno(t)
			em := e.emparejar()
			id := em.Dispositivo.ID
			if q != "" {
				e.ejecutar(q, id)
			} else {
				id = 999999
			}
			antes := e.dispositivo(e.caja).ultimoUso
			e.reloj.Avanzar(time.Hour)
			if err := e.svc.MarcarUso(t.Context(), id); !errors.Is(err, sesion.ErrSinSesion) {
				t.Errorf("MarcarUso = %v; quiero ErrSinSesion", err)
			}
			if got := e.dispositivo(e.caja).ultimoUso; got != antes {
				t.Errorf("ultimo_uso = %v; quiero %v (sin cambios)", got, antes)
			}
		})
	}
}
