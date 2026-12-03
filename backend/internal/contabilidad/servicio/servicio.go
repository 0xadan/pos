// Package servicio tiene los casos de uso de contabilidad. T-PC1-09: apertura
// del turno de caja con fondo fijo (RF-20), auditada en la misma transacción
// (RN-21, RF-46), y la lista de Más usados fijada al abrir (RF-63).
package servicio

import (
	"context"
	"errors"
	"fmt"
	"time"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/flags"
	"pos/backend/internal/shared/reloj"
)

// AccionTurnoAbierto es la apertura del turno (RN-21: auditada, sin PIN, C3).
const AccionTurnoAbierto = "TURNO_ABIERTO"

// Acciones devuelve el catálogo de acciones de este módulo para auditoria.NuevoServicio.
func Acciones() []string { return []string{AccionTurnoAbierto} }

// entidadTurno es LOG_AUDITORIA.entidad de la apertura.
const entidadTurno = "caja_turno"

// ErrSinDispositivo: el pedido no pasó por la sesión (error de armado, 500).
var ErrSinDispositivo = errors.New("contabilidad: pedido sin dispositivo de sesión")

// VentasRecientes es el puerto de las ventas de la ventana de Más usados
// (decisión 7). Devuelve una fila por línea de venta con fecha en
// [desde, hasta), sin agrupar: el conteo y el desempate son del dominio.
type VentasRecientes interface {
	Listar(ctx context.Context, q db.Ejecutor, desde, hasta time.Time) ([]dominio.VentaProducto, error)
}

// Repositorio es el puerto de persistencia de contabilidad. Cada método
// recibe el ejecutor (transacción de escritura o pool de lectura) de quien llama.
type Repositorio interface {
	// DuenoConPIN devuelve el Dueño activo, sin baja y con PIN; si no hay,
	// dominio.ErrFaltaDueno.
	DuenoConPIN(ctx context.Context, q db.Ejecutor) (int64, error)
	// TurnoAbierto devuelve el turno ABIERTO o nil.
	TurnoAbierto(ctx context.Context, q db.Ejecutor) (*dominio.Turno, error)
	// InsertarTurno crea un turno ABIERTO; si ya hay otro, dominio.ErrTurnoAbierto.
	InsertarTurno(ctx context.Context, q db.Ejecutor, usuarioID, dispositivoID int64, t dominio.Turno) (int64, error)
	// Candidatos lee los productos que pueden entrar en Más usados.
	Candidatos(ctx context.Context, q db.Ejecutor) ([]dominio.Candidato, error)
	// InsertarMasUsados guarda la lista del turno (solo agregado).
	InsertarMasUsados(ctx context.Context, q db.Ejecutor, turnoID int64, l []dominio.MasUsado, ahora time.Time) error
	// MasUsados lee la lista del turno con los datos de hoy de cada producto.
	MasUsados(ctx context.Context, q db.Ejecutor, turnoID int64) ([]dominio.ProductoMasUsado, error)
}

// Servicio es contabilidad.
type Servicio struct {
	base   *db.Base
	repo   Repositorio
	ventas VentasRecientes
	reloj  reloj.Reloj
	aud    *auditoria.Servicio
	cfg    flags.MasUsados
}

// Nuevo arma el servicio. La auditoría tiene que aceptar Acciones().
// mas_usados.cantidad y mas_usados.dias tienen que ser mayores que cero (10.5).
func Nuevo(b *db.Base, repo Repositorio, ventas VentasRecientes, r reloj.Reloj,
	aud *auditoria.Servicio, cfg flags.MasUsados) (*Servicio, error) {
	if cfg.Cantidad <= 0 {
		return nil, fmt.Errorf("mas_usados.cantidad tiene que ser mayor que cero (es %d)", cfg.Cantidad)
	}
	if cfg.Dias <= 0 {
		return nil, fmt.Errorf("mas_usados.dias tiene que ser mayor que cero (es %d)", cfg.Dias)
	}
	return &Servicio{base: b, repo: repo, ventas: ventas, reloj: r, aud: aud, cfg: cfg}, nil
}
