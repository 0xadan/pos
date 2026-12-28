// Package auditoria registra LOG_AUDITORIA (RN-21, RF-46): solo agregado.
// La tabla además bloquea UPDATE y DELETE con triggers (0001_inicial.sql).
package auditoria

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
)

// ErrAccionDesconocida: la acción no está en el catálogo.
var ErrAccionDesconocida = errors.New("acción de auditoría desconocida")

// Entrada es una fila de LOG_AUDITORIA.
type Entrada struct {
	UsuarioID     int64
	AutorizadoPor *int64
	DispositivoID int64
	Accion        string
	Entidad       string
	EntidadID     *int64
	Detalle       any // se guarda como JSON, con claves sensibles redactadas
}

// AccionBackupSubido la registra el sistema: log_auditoria exige un usuario (el Dueño) y la consulta lo muestra
// como «Sistema».
const AccionBackupSubido = "BACKUP_SUBIDO"

// Servicio escribe entradas de auditoría. No tiene métodos para modificar ni borrar.
type Servicio struct {
	reloj    reloj.Reloj
	base     *db.Base
	acciones map[string]bool
	// reservadas son las llaves de cada sección de configuración cuyo valor ve solo el Dueño verificado (RF-20).
	reservadas map[string][]string
}

// NuevoServicio arma el servicio con el catálogo de acciones admitidas
// (comparación exacta). Con el catálogo vacío rechaza todo.
func NuevoServicio(r reloj.Reloj, base *db.Base, acciones ...string) *Servicio {
	cat := make(map[string]bool, len(acciones))
	for _, a := range acciones {
		cat[a] = true
	}
	return &Servicio{reloj: r, base: base, acciones: cat}
}

// ReservarConfiguracion declara, al armar el programa, las llaves de una sección cuyo valor no muestra Consultar a
// quien no sea el Dueño verificado. Lo registrado no cambia.
func (s *Servicio) ReservarConfiguracion(seccion string, llaves []string) {
	if len(llaves) == 0 {
		return
	}
	if s.reservadas == nil {
		s.reservadas = map[string][]string{}
	}
	s.reservadas[seccion] = llaves
}

// Registrar escribe la entrada en la transacción de quien llama.
func (s *Servicio) Registrar(ctx context.Context, tx db.Ejecutor, e Entrada) (int64, error) {
	if !s.acciones[e.Accion] {
		return 0, fmt.Errorf("%w: %q", ErrAccionDesconocida, e.Accion)
	}
	if strings.TrimSpace(e.Entidad) == "" {
		return 0, fmt.Errorf("auditoría %s sin entidad", e.Accion)
	}
	detalle, err := detalleJSON(e.Detalle)
	if err != nil {
		return 0, err
	}
	ahora := db.Fecha(s.reloj.Ahora())
	r, err := tx.ExecContext(ctx, `INSERT INTO log_auditoria
		(usuario_id, autorizado_por, dispositivo_id, accion, entidad, entidad_id, detalle_json, fecha_hora, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		e.UsuarioID, e.AutorizadoPor, e.DispositivoID, e.Accion, e.Entidad, e.EntidadID, detalle, ahora, ahora)
	if err != nil {
		return 0, fmt.Errorf("registrar auditoría %s: %w", e.Accion, err)
	}
	return r.LastInsertId()
}

// RegistrarSolo escribe la entrada en su propia transacción.
func (s *Servicio) RegistrarSolo(ctx context.Context, e Entrada) (int64, error) {
	var id int64
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		var err error
		id, err = s.Registrar(ctx, tx, e)
		return err
	})
	return id, err
}

// detalleJSON serializa el detalle con las claves sensibles redactadas; nil
// (también un puntero, mapa o JSON nulo) es "{}".
func detalleJSON(d any) (string, error) {
	if d == nil {
		return "{}", nil
	}
	b, err := json.Marshal(d)
	if err != nil {
		return "", fmt.Errorf("detalle de auditoría: %w", err)
	}
	b, err = registro.RedactarJSON(b)
	if err != nil {
		return "", fmt.Errorf("detalle de auditoría: %w", err)
	}
	if string(b) == "null" {
		return "{}", nil
	}
	return string(b), nil
}

// AccionConfiguracionCambiada es el cambio de configuración, flags o
// usuarios (RN-21: PIN del Dueño y auditoría). Se define acá porque la
// comparten varios módulos (T-PC1-07, T-PC1-24); se registra una sola vez.
const AccionConfiguracionCambiada = "CONFIGURACION_CAMBIADA"
