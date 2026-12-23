// RF-41 RF-17 RF-56 RF-82 (T-NUE-13): lo usado hoy de cada función con IA y su tope.
package servicio_test

import (
	"testing"
	"time"

	"pos/backend/internal/compras_ia/adaptadores/sqlite"
	"pos/backend/internal/compras_ia/servicio"
)

// RF-41 RF-17 RF-56: el estado cuenta lo de hoy con el tope de la configuración; mañana vuelve a cero.
func TestEstado_UsoDeHoy(t *testing.T) {
	e := nuevoEntornoBoleta(t, func(d *servicio.Deps) {
		d.Config.BoletaLecturasPorDia, d.Config.ListaLecturasPorDia, d.Config.FotoQuitarFondoPorDia = 5, 4, 3
		d.LecturasLista, d.UsosFondo = sqlite.NuevoLecturasLista(d.Base), sqlite.NuevoUsosFondo(d.Base)
	})
	uso := func(boletas int) {
		t.Helper()
		est, err := e.svc.Estado(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		quiero := servicio.UsoIA{Boletas: servicio.UsoDelDia{Usadas: boletas, Tope: 5}, Listas: servicio.UsoDelDia{Tope: 4},
			Fondos: servicio.UsoDelDia{Tope: 3}}
		if est.Uso != quiero {
			t.Errorf("uso = %+v; quiero %+v", est.Uso, quiero)
		}
	}
	uso(0)
	e.programar(lecturaBoleta())
	e.leer(jpegMinimo)
	uso(1)
	// Las otras dos tablas, directo: la cuenta es por día de Argentina.
	ahora := e.reloj.Ahora().UTC().Format("2006-01-02T15:04:05.000Z")
	if _, err := e.base.Escritor().ExecContext(t.Context(),
		`INSERT INTO foto_quitar_fondo_uso (producto_id, usuario_id, created_at) VALUES (?, ?, ?)`, e.yerba.ID, e.dueno, ahora); err != nil {
		t.Fatal(err)
	}
	if _, err := e.base.Escritor().ExecContext(t.Context(), `INSERT INTO lectura_lista
		(lista_token, proveedor_id, usuario_id, dispositivo_id, sha256_archivo, mime_type, modelo, fecha_hora, created_at)
		VALUES ('t', ?, ?, (SELECT dispositivo_id FROM lectura_boleta LIMIT 1), ?, 'application/pdf', 'm', ?, ?)`, e.prov, e.dueno,
		"0000000000000000000000000000000000000000000000000000000000000000", ahora, ahora); err != nil {
		t.Fatal(err)
	}
	est, err := e.svc.Estado(t.Context())
	if err != nil || est.Uso.Fondos.Usadas != 1 || est.Uso.Listas.Usadas != 1 {
		t.Errorf("uso = %+v, %v; quiero 1 foto y 1 lista", est.Uso, err)
	}
	e.reloj.Avanzar(24 * time.Hour)
	uso(0)
}
