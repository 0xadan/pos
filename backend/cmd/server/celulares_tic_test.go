// T-AND1-01, ronda 1 de F4: el tic del servidor vence al Dueño y cierra su WebSocket sin ningún pedido (RF-26, H4).
package main

import (
	"log/slog"
	"net"
	"path/filepath"
	"testing"
	"time"

	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/config"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/tiemporeal"
	"pos/backend/internal/shared/usuarios"
	"pos/backend/migrations"
)

func TestCelulares_ElTicVenceAlDuenoYCortaElWS(t *testing.T) {
	const pin = "7391"
	ctx := t.Context()
	base, err := db.Abrir(ctx, filepath.Join(t.TempDir(), archivoBase), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = base.Cerrar() })
	r := reloj.NuevoFalso(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
	aud := auditoria.NuevoServicio(r, base, append(usuarios.Acciones(), sesion.Acciones()...)...)
	usu := usuarios.NuevoServicio(base, r, usuarios.NuevoHasheador(cifrado.ClaveAleatoria(),
		cifrado.ParametrosArgon2{MemoriaKiB: 64, Pasadas: 1, Hilos: 1}), aud)
	dueno, _, err := usu.AsegurarDueno(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var caja int64
	if err := base.Lector().QueryRowContext(ctx, "SELECT id FROM dispositivo WHERE nombre = 'Caja PC'").Scan(&caja); err != nil {
		t.Fatal(err)
	}
	if err := usu.FijarPINDueno(ctx, pin, caja); err != nil {
		t.Fatal(err)
	}
	difusor := tiemporeal.NuevoDifusor()
	t.Cleanup(difusor.Cerrar)
	usu.AlCambiarCelular(difusor.CerrarDispositivo)
	codigos := sesion.NuevosCodigos(r)
	celulares := sesion.NuevoCelulares(base, r, codigos, aud, difusor, usu)
	v, err := celulares.Vincular(ctx, codigos.Nuevo().Codigo, "Celu")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := usu.EntrarCelular(ctx, v.Dispositivo.ID, dueno.ID, pin); err != nil {
		t.Fatal(err)
	}

	antes := ticCelulares
	ticCelulares = 10 * time.Millisecond
	t.Cleanup(func() { ticCelulares = antes })
	var ln net.Listener
	alEscucharCelulares = func(l net.Listener) { ln = l }
	t.Cleanup(func() { alEscucharCelulares = nil })
	entrada := nuevaEntradaCelulares(config.Config{OrigenRemoto: origenCel, DireccionRemota: "127.0.0.1:0"},
		slog.New(slog.DiscardHandler))
	parar := entrada.abrir(dependenciasCelulares{sesion: sesion.NuevoServicio(base, r, usu, aud),
		celulares: celulares, usuarios: usu, difusor: difusor})
	t.Cleanup(parar)
	if ln == nil {
		t.Fatal("no se abrió el puerto")
	}
	tel := &telefono{t: t, addr: ln.Addr().String(), cookie: string(v.Token)}
	ws := tel.abrirWS()

	r.Avanzar(15 * time.Minute)
	debeCortarse(t, ws, "vencido por el tic")
}
