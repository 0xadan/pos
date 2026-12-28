// RN-21 (auditoría 2026-12-26, B-105, ARQ-01 y ARQ-02): el PIN vacío y el mal formado dicen lo mismo en los cinco
// módulos que tienen su adaptador. El PIN incorrecto conserva el texto de cada uno.
package main

import (
	"context"
	"errors"
	"testing"

	catalogousuarios "pos/backend/internal/catalogo/adaptadores/usuarios"
	catalogodom "pos/backend/internal/catalogo/dominio"
	fiscalusuarios "pos/backend/internal/fiscal/adaptadores/usuarios"
	fiscaldom "pos/backend/internal/fiscal/dominio"
	ofertasusuarios "pos/backend/internal/ofertas/adaptadores/usuarios"
	ofertasdom "pos/backend/internal/ofertas/dominio"
	pagosusuarios "pos/backend/internal/pagos/adaptadores/usuarios"
	pagosdom "pos/backend/internal/pagos/dominio"
	posusuarios "pos/backend/internal/pos/adaptadores/usuarios"
	posdom "pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/usuarios"
	"pos/backend/migrations"
)

func TestPIN_MismoAvisoEnLosCincoModulos(t *testing.T) {
	b, err := db.Abrir(t.Context(), t.TempDir()+"/pos.db", migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	r := reloj.Sistema{}
	aud := auditoria.NuevoServicio(r, b, append(usuarios.Acciones(), accionDePrueba)...)
	svc := usuarios.NuevoServicio(b, r, usuarios.NuevoHasheador(cifrado.ClaveAleatoria(), cifrado.ParametrosPIN), aud)
	dueno, _, err := svc.AsegurarDueno(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	var caja int64
	if err := b.Lector().QueryRowContext(t.Context(), "SELECT id FROM dispositivo WHERE nombre = 'Caja PC'").Scan(&caja); err != nil {
		t.Fatal(err)
	}
	if err := svc.FijarPINDueno(t.Context(), registro.Secreto(pinBueno), caja); err != nil {
		t.Fatal(err)
	}

	type verificador interface {
		VerificarDueno(context.Context, string, int64, int64, registro.Secreto) (int64, error)
	}
	codigo := map[string]struct {
		v  verificador
		de func(error) (string, string)
	}{
		"catalogo": {catalogousuarios.Nuevo(svc), func(err error) (string, string) {
			var e *catalogodom.Error
			if errors.As(err, &e) {
				return e.Codigo, e.Mensaje
			}
			return "", ""
		}},
		"pos": {posusuarios.Nuevo(svc), func(err error) (string, string) {
			var e *posdom.Error
			if errors.As(err, &e) {
				return e.Codigo, e.Mensaje
			}
			return "", ""
		}},
		"pagos": {pagosusuarios.Nuevo(svc), func(err error) (string, string) {
			var e *pagosdom.Error
			if errors.As(err, &e) {
				return e.Codigo, e.Mensaje
			}
			return "", ""
		}},
		"fiscal": {fiscalusuarios.Nuevo(svc), func(err error) (string, string) {
			var e *fiscaldom.Error
			if errors.As(err, &e) {
				return e.Codigo, e.Mensaje
			}
			return "", ""
		}},
		"ofertas": {ofertasusuarios.Nuevo(svc), func(err error) (string, string) {
			var e *ofertasdom.Error
			if errors.As(err, &e) {
				return e.Codigo, e.Mensaje
			}
			return "", ""
		}},
	}
	for modulo, c := range codigo {
		for _, caso := range []struct{ pin, codigo, mensaje string }{
			{"", "pin_requerido", "Ingresá el PIN del Dueño."},
			{"123456789", "pin_formato", "El PIN tiene que tener de 4 a 8 números."},
		} {
			_, err := c.v.VerificarDueno(t.Context(), accionDePrueba, dueno.ID, caja, registro.Secreto(caso.pin))
			if cod, msj := c.de(err); cod != caso.codigo || msj != caso.mensaje {
				t.Errorf("%s con PIN %q: %q %q (%v); quiero %q %q", modulo, caso.pin, cod, msj, err, caso.codigo, caso.mensaje)
			}
		}
	}
}
