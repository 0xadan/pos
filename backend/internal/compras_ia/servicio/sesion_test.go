// RN-21 (cambio de configuración auditado con el dispositivo correcto),
// criterio 21 de T-PC1-05 reemplazado por T-PC1-08 (a): la clave de la IA
// toma el dispositivo de la sesión (sesion.DispositivoDe), ya no de
// Deps.DispositivoID. Sin dispositivo en el contexto: error interno, sin
// pedir el PIN y nada escrito. T-PC1-08 (a).
//
// (El plan la llama TestCategorizacion_DispositivoDeLaSesion; en compras_ia
// lo que se audita con dispositivo es la clave, no la sugerencia.)
package servicio_test

import (
	"errors"
	"testing"

	"pos/backend/internal/compras_ia/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/usuarios"
)

func TestCategorizacion_DispositivoDeLaSesion(t *testing.T) {
	e := nuevoEntorno(t)
	ahora := db.Fecha(e.reloj.Ahora())
	r, err := e.base.Escritor().ExecContext(t.Context(), `INSERT INTO dispositivo (nombre, tipo, activo, created_at, updated_at)
		VALUES ('Caja 2', 'CAJA', 1, ?, ?)`, ahora, ahora)
	if err != nil {
		t.Fatal(err)
	}
	otra, err := r.LastInsertId()
	if err != nil || otra == e.caja {
		t.Fatalf("segundo dispositivo = %d, %v", otra, err)
	}
	ctxOtra := sesion.ConDispositivo(t.Context(), sesion.Dispositivo{ID: otra, Nombre: "Caja 2", Tipo: "CAJA"})

	if err := e.svc.GuardarClave(ctxOtra, pinBueno, centinela, servicio.OrigenAPI); err != nil {
		t.Fatalf("GuardarClave desde «Caja 2» = %v", err)
	}
	ps := e.aut.pedidos()
	if len(ps) != 1 || ps[0].DispositivoID != otra {
		t.Fatalf("solicitudes de PIN = %+v; quiero 1 con DispositivoID %d (de la sesión)", ps, otra)
	}
	fs := e.auditorias()
	if len(fs) != 1 || fs[0].dispositivo != otra || fs[0].usuario != e.dueno {
		t.Fatalf("auditoría = %+v; quiero 1 fila del Dueño con dispositivo_id %d", fs, otra)
	}

	// PIN incorrecto desde «Caja 2»: la solicitud también lleva ese dispositivo.
	if err := e.svc.BorrarClave(ctxOtra, pinMalo, servicio.OrigenAPI); !errors.Is(err, usuarios.ErrPINIncorrecto) {
		t.Fatalf("BorrarClave con PIN malo = %v", err)
	}
	if ps := e.aut.pedidos(); len(ps) != 2 || ps[1].DispositivoID != otra {
		t.Errorf("solicitud del PIN malo = %+v; quiero DispositivoID %d", ps, otra)
	}

	// Sin dispositivo en el contexto: error, no se pide el PIN, nada escrito.
	for nombre, f := range map[string]func() error{
		"guardar": func() error { return e.svc.GuardarClave(t.Context(), pinBueno, otraClave, servicio.OrigenAPI) },
		"borrar":  func() error { return e.svc.BorrarClave(t.Context(), pinBueno, servicio.OrigenAPI) },
	} {
		antes := len(e.aut.pedidos())
		err := f()
		if err == nil {
			t.Errorf("%s sin dispositivo = nil; quiero error interno", nombre)
		}
		if errors.Is(err, usuarios.ErrPINIncorrecto) || errors.Is(err, usuarios.ErrFormatoPIN) {
			t.Errorf("%s sin dispositivo = %v; quiero un error interno, no de PIN", nombre, err)
		}
		if n := len(e.aut.pedidos()); n != antes {
			t.Errorf("%s sin dispositivo pidió el PIN", nombre)
		}
	}
	if got, ok := e.claveGuardada(); !ok || got != string(centinela) {
		t.Error("sin dispositivo cambió la clave guardada")
	}
	if fs := e.auditorias(); len(fs) != 1 {
		t.Errorf("CONFIGURACION_CAMBIADA = %d; quiero 1 (nada nuevo)", len(fs))
	}
	e.sinFuga()
}
