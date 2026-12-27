package servicio

import (
	"context"
	"fmt"
	"pos/backend/internal/shared/operador"
	"time"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/sesion"
)

// detalleApertura es el detalle_json de TURNO_ABIERTO.
type detalleApertura struct {
	FondoFijoCentavos dinero.Centavos `json:"fondo_fijo_centavos"`
	MasUsados         int             `json:"mas_usados"`
}

// AbrirTurno abre el turno de caja con el fondo fijo (RF-20). En una sola
// transacción (decisión 9, A2): Dueño activo con PIN → fondo → sin turno
// abierto → turno → Más usados (RF-63) → auditoría TURNO_ABIERTO (RN-21).
// El dispositivo es el de la sesión (decisión 10).
func (s *Servicio) AbrirTurno(ctx context.Context, fondo dinero.Centavos) (dominio.Turno, error) {
	disp, ok := sesion.DispositivoDe(ctx)
	if !ok {
		return dominio.Turno{}, ErrSinDispositivo
	}
	var turno dominio.Turno
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		usuario, err := s.repo.DuenoConPIN(ctx, tx)
		if err != nil {
			return err
		}
		usuario = operador.ID(ctx, usuario)
		if err := dominio.ValidarFondoFijo(fondo); err != nil {
			return err
		}
		abierto, err := s.repo.TurnoAbierto(ctx, tx)
		if err != nil {
			return err
		}
		if abierto != nil {
			return dominio.ErrTurnoAbierto
		}

		apertura := s.reloj.Ahora().UTC().Truncate(time.Millisecond)
		id, err := s.repo.InsertarTurno(ctx, tx, usuario, disp.ID, dominio.Turno{
			Estado: dominio.EstadoAbierto, FondoFijoCentavos: fondo, Apertura: apertura,
		})
		if err != nil {
			return err
		}

		// Ventana móvil [apertura − dias×24 h, apertura) (C6).
		desde := apertura.Add(-time.Duration(s.cfg().Dias) * 24 * time.Hour)
		candidatos, err := s.repo.Candidatos(ctx, tx)
		if err != nil {
			return err
		}
		ventas, err := s.ventas.Listar(ctx, tx, desde, apertura)
		if err != nil {
			return err
		}
		lista := dominio.CalcularMasUsados(candidatos, ventas, s.cfg().Cantidad)
		if err := s.repo.InsertarMasUsados(ctx, tx, id, lista, apertura); err != nil {
			return err
		}

		if _, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{
			UsuarioID:     usuario,
			DispositivoID: disp.ID,
			Accion:        AccionTurnoAbierto,
			Entidad:       entidadTurno,
			EntidadID:     &id,
			Detalle:       detalleApertura{FondoFijoCentavos: fondo, MasUsados: len(lista)},
		}); err != nil {
			return err
		}

		t, err := s.repo.TurnoAbierto(ctx, tx)
		if err != nil {
			return err
		}
		if t == nil || t.ID != id {
			return fmt.Errorf("contabilidad: el turno %d no quedó abierto", id)
		}
		turno = *t
		return nil
	})
	if err != nil {
		return dominio.Turno{}, err
	}
	// Después del commit: precalentar la búsqueda del turno nuevo (RF-87, I1 de PC-6).
	// Un error no deshace la apertura: la búsqueda calcula sola si hace falta.
	if s.alAbrirTurno != nil {
		_ = s.alAbrirTurno(ctx, turno.ID)
	}
	return turno, nil
}

// ConAlAbrirTurno conecta lo que corre después de abrir un turno, fuera de la
// transacción (main.go: precalentar la búsqueda del catálogo, I1 de PC-6). Lo que
// devuelva no cambia el resultado de AbrirTurno.
func (s *Servicio) ConAlAbrirTurno(f func(ctx context.Context, turnoID int64) error) *Servicio {
	s.alAbrirTurno = f
	return s
}

// TurnoAbierto devuelve el turno abierto o nil si no hay.
func (s *Servicio) TurnoAbierto(ctx context.Context) (*dominio.Turno, error) {
	return s.repo.TurnoAbierto(ctx, s.base.Lector())
}

// MasUsados devuelve la lista fijada al abrir el turno (RF-63, A3): no la
// recalcula. Sin turno abierto, dominio.ErrSinTurno. Turno y lista se leen en
// la misma instantánea (db.EnLectura): un cierre y una apertura en el medio no
// mezclan el id de un turno con la lista de otro.
func (s *Servicio) MasUsados(ctx context.Context) (dominio.MasUsadosTurno, error) {
	var out dominio.MasUsadosTurno
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		id, err := s.ExigirTurnoAbierto(ctx, q)
		if err != nil {
			return err
		}
		productos := []dominio.ProductoMasUsado{}
		if s.masUsadosPrendido() {
			if productos, err = s.repo.MasUsados(ctx, q, id); err != nil {
				return err
			}
		}
		out = dominio.MasUsadosTurno{TurnoID: id, Productos: productos}
		return nil
	})
	if err != nil {
		return dominio.MasUsadosTurno{}, err
	}
	return out, nil
}

// MasUsadosDeTurno lee la lista fijada al abrir el turno abierto indicado,
// dentro del ejecutor de lectura de quien llama (para componer en una
// instantánea externa, RF-63). Si no hay turno abierto o no coincide con
// turnoID, devuelve dominio.ErrSinTurno.
func (s *Servicio) MasUsadosDeTurno(ctx context.Context, q db.Ejecutor, turnoID int64) ([]dominio.ProductoMasUsado, error) {
	if q == nil {
		q = s.base.Lector()
	}
	abiertoID, err := s.ExigirTurnoAbierto(ctx, q)
	if err != nil {
		return nil, err
	}
	if abiertoID != turnoID {
		return nil, dominio.ErrSinTurno
	}
	if !s.masUsadosPrendido() {
		return []dominio.ProductoMasUsado{}, nil
	}
	return s.repo.MasUsados(ctx, q, turnoID)
}

// MasUsadosPrevistos es la lista que se fijaría si el turno se abriera ahora, para la caja sin turno
// (RF-63): se calcula al leer y no se guarda nada.
func (s *Servicio) MasUsadosPrevistos(ctx context.Context, q db.Ejecutor) ([]dominio.ProductoMasUsado, error) {
	if !s.masUsadosPrendido() {
		return []dominio.ProductoMasUsado{}, nil
	}
	ahora := s.reloj.Ahora().UTC()
	candidatos, err := s.repo.Candidatos(ctx, q)
	if err != nil {
		return nil, err
	}
	ventas, err := s.ventas.Listar(ctx, q, ahora.Add(-time.Duration(s.cfg().Dias)*24*time.Hour), ahora)
	if err != nil {
		return nil, err
	}
	lista := dominio.CalcularMasUsados(candidatos, ventas, s.cfg().Cantidad)
	out := make([]dominio.ProductoMasUsado, 0, len(lista))
	for _, m := range lista {
		out = append(out, dominio.ProductoMasUsado{Posicion: m.Posicion, ProductoID: m.ProductoID, Activo: true})
	}
	return out, nil
}

// ExigirTurnoAbierto devuelve el id del turno abierto o dominio.ErrSinTurno
// (RF-20, A1). Anda con el pool de lectura y dentro de la transacción de
// quien llama (contrato para T-PC1-10).
func (s *Servicio) ExigirTurnoAbierto(ctx context.Context, q db.Ejecutor) (int64, error) {
	t, err := s.repo.TurnoAbierto(ctx, q)
	if err != nil {
		return 0, err
	}
	if t == nil {
		return 0, dominio.ErrSinTurno
	}
	return t.ID, nil
}

// ConMasUsadosActivo conecta la llave que prende y apaga el panel «Más usados» (mas_usados_activo). La lista se
// sigue fijando al abrir el turno: al volver a prenderla, aparece.
func (s *Servicio) ConMasUsadosActivo(f func() bool) *Servicio {
	s.masUsadosActivo = f
	return s
}

func (s *Servicio) masUsadosPrendido() bool { return s.masUsadosActivo == nil || s.masUsadosActivo() }
