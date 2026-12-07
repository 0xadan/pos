// RN-21, RF-39 @PC-1, ADR 0018, ADR 0020: abrir cajón sin venta (tecla G)
// exige PIN del Dueño, funciona con turno abierto y sin turno abierto, audita
// CAJON_ABIERTO (entidad: "cajon"), publica CajonAperturaPedida (60 s) y al
// procesar el worker emite pulso ESC p a FakeImpresora. Plan T-PC1-19 ("Tanda 2").
//
// Contrato que asumen estas pruebas (backend/internal/pos/servicio):
//
//	func (s *Servicio) AbrirCajonSinVenta(ctx context.Context, pin registro.Secreto) error
package servicio_test

import (
	"bytes"
	"database/sql"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/hardware"
	hwcont "pos/backend/internal/hardware/adaptadores/contabilidad"
	hwfalso "pos/backend/internal/hardware/adaptadores/falso"
	hwpos "pos/backend/internal/hardware/adaptadores/pos"
	hwtiemporeal "pos/backend/internal/hardware/adaptadores/tiemporeal"
	hwdominio "pos/backend/internal/hardware/dominio"
	hwservicio "pos/backend/internal/hardware/servicio"
	posfalso "pos/backend/internal/pos/adaptadores/falso"
	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/tiemporeal"
)

// RN-21, RF-39 @PC-1
func TestCajon_AbrirSinVenta_PIN(t *testing.T) {
	t.Run("sin dispositivo de sesión -> ErrSinDispositivo", func(t *testing.T) {
		e := nuevoEntornoCobro(t)
		if err := e.pos.AbrirCajonSinVenta(t.Context(), registro.Secreto(pinDuenoPrueba)); !errors.Is(err, servicio.ErrSinDispositivo) {
			t.Fatalf("err = %v; quiero ErrSinDispositivo", err)
		}
	})

	t.Run("exige PIN del Dueño: sin PIN, formato inválido y PIN incorrecto rechazan sin abrir cajón", func(t *testing.T) {
		pub := posfalso.NuevoPublicadorOutbox()
		e := nuevoEntornoCobro(t, conOutboxFalso(pub))

		err := e.pos.AbrirCajonSinVenta(conCaja(t), "")
		var domErr *dominio.Error
		if !errors.As(err, &domErr) || domErr.Codigo != dominio.CodigoPINRequerido {
			t.Fatalf("sin PIN err = %v; quiero pin_requerido", err)
		}

		if err := e.pos.AbrirCajonSinVenta(conCaja(t), "12"); !errors.Is(err, dominio.ErrPINFormato) {
			t.Fatalf("PIN formato err = %v; quiero ErrPINFormato", err)
		}

		if err := e.pos.AbrirCajonSinVenta(conCaja(t), "9999"); !errors.Is(err, dominio.ErrPINIncorrecto) {
			t.Fatalf("PIN malo err = %v; quiero ErrPINIncorrecto", err)
		}
		if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = 'PIN_RECHAZADO'"); n != 2 {
			t.Fatalf("PIN_RECHAZADO = %d; quiero 2", n)
		}
		if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = 'CAJON_ABIERTO'"); n != 0 {
			t.Fatalf("CAJON_ABIERTO tras PIN malo = %d; quiero 0", n)
		}
		if len(pub.Publicados()) != 0 {
			t.Fatalf("outbox tras PIN malo = %d; quiero 0", len(pub.Publicados()))
		}
	})

	t.Run("con turno abierto y sin turno abierto audita CAJON_ABIERTO, publica CajonAperturaPedida y worker envía ESC p", func(t *testing.T) {
		for _, sinTurno := range []bool{false, true} {
			nombre := "con turno abierto"
			opts := []opcionCobro{}
			if sinTurno {
				nombre = "sin turno abierto"
				opts = append(opts, sinTurnoAbierto())
			}
			t.Run(nombre, func(t *testing.T) {
				e := nuevoEntornoCobro(t, opts...)
				imp := hwfalso.NuevaImpresora("")
				mod, err := hardware.Nuevo(hwservicio.Dependencias{
					Impresora:  imp,
					Fuente:     hwpos.NuevaFuente(e.pos),
					FuenteCaja: hwcont.NuevaFuente(e.cont),
					Avisador:   hwtiemporeal.NuevoAvisador(tiemporeal.NuevoDifusor()),
					Comercio:   hwdominio.Comercio{NombreFantasia: "Almacén La Esquina"},
					Config:     hwdominio.ConfigImpresoraPorDefecto(),
					Reloj:      e.reloj,
					Log:        slog.New(slog.DiscardHandler),
				})
				if err != nil {
					t.Fatal(err)
				}
				mod.Registrar(e.outbox)

				pedida := e.reloj.Ahora().UTC().Truncate(time.Millisecond)
				if err := e.pos.AbrirCajonSinVenta(conCaja(t), registro.Secreto(pinDuenoPrueba)); err != nil {
					t.Fatalf("AbrirCajonSinVenta (%s): %v", nombre, err)
				}

				// Auditoría CAJON_ABIERTO con entidad "cajon" y autorizado_por.
				var autPor sql.NullInt64
				var ent, det string
				var entID sql.NullInt64
				if err := e.base.Lector().QueryRowContext(t.Context(), `
					SELECT autorizado_por, entidad, entidad_id, detalle_json
					FROM log_auditoria WHERE accion = 'CAJON_ABIERTO'`).
					Scan(&autPor, &ent, &entID, &det); err != nil {
					t.Fatal(err)
				}
				if !autPor.Valid || autPor.Int64 != e.dueno || ent != "cajon" || entID.Valid {
					t.Fatalf("auditoría CAJON_ABIERTO = aut:%+v ent:%s/%+v det:%s", autPor, ent, entID, det)
				}

				// Evento outbox CajonAperturaPedida con vence_en = pedida + 60s.
				ev := e.filasOutbox(servicio.EventoCajonAperturaPedida)
				if len(ev) != 1 || ev[0].Estado != "PENDIENTE" {
					t.Fatalf("outbox CajonAperturaPedida = %+v", ev)
				}
				if !strings.Contains(ev[0].Payload, pedida.Add(servicio.VentanaCajon).Format("2006-01-02T15:04:05")) {
					t.Fatalf("payload sin vence_en esperado: %s", ev[0].Payload)
				}

				// Procesar worker -> FakeImpresora recibe pulso ESC p exacto.
				hubo, err := e.outbox.ProcesarUno(t.Context())
				if err != nil || !hubo {
					t.Fatalf("ProcesarUno = %v, %v; quiero true, nil", hubo, err)
				}
				pulso, err := hwdominio.PulsoCajon(hwdominio.ConfigImpresoraPorDefecto().CajonPin)
				if err != nil {
					t.Fatal(err)
				}
				envios := imp.Envios()
				if len(envios) != 1 || !bytes.Equal(envios[0], pulso) {
					t.Fatalf("envíos impresora = %x; quiero pulso ESC p %x", envios, pulso)
				}
			})
		}
	})
}
