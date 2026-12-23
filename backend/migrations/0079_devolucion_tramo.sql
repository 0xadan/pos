-- 0079_devolucion_tramo: devolución de las partes ya cobradas al salir de un cobro mixto (T-NUE-17, ADR 0094).
-- Solo agregado: la fila cambia de estado (PENDIENTE → DEVUELTA | A_MANO, A_MANO → HECHA_A_MANO) y no se borra.
CREATE TABLE devolucion_tramo (
	id                 INTEGER PRIMARY KEY,
	venta_id           INTEGER NOT NULL REFERENCES venta(id),
	intento_id         INTEGER NOT NULL UNIQUE REFERENCES intento_cobro(id),
	turno_id           INTEGER NOT NULL,
	dispositivo_id     INTEGER NOT NULL,
	usuario_id         INTEGER NOT NULL,
	autorizado_por     INTEGER NOT NULL,
	cuenta_cobro_id    INTEGER NOT NULL,
	medio              TEXT NOT NULL CHECK (medio IN ('QR', 'TRANSFERENCIA', 'TARJETA')),
	monto_centavos     INTEGER NOT NULL CHECK (monto_centavos > 0),
	modo               TEXT NOT NULL CHECK (modo IN ('API', 'MANUAL')),
	estado             TEXT NOT NULL CHECK (estado IN ('PENDIENTE', 'DEVUELTA', 'A_MANO', 'HECHA_A_MANO')),
	clave_idempotencia TEXT NOT NULL UNIQUE,
	created_at         TEXT NOT NULL,
	resuelta_at        TEXT
) STRICT;
CREATE INDEX devolucion_tramo_venta ON devolucion_tramo (venta_id);
CREATE INDEX devolucion_tramo_sin_resolver ON devolucion_tramo (estado) WHERE estado IN ('PENDIENTE', 'A_MANO');

CREATE TRIGGER devolucion_tramo_sin_reemplazo BEFORE INSERT ON devolucion_tramo
WHEN EXISTS (SELECT 1 FROM devolucion_tramo WHERE id = NEW.id OR intento_id = NEW.intento_id
	OR clave_idempotencia = NEW.clave_idempotencia)
BEGIN
	SELECT RAISE(ABORT, 'devolucion_tramo es de solo agregado');
END;

CREATE TRIGGER devolucion_tramo_sin_delete BEFORE DELETE ON devolucion_tramo
BEGIN
	SELECT RAISE(ABORT, 'devolucion_tramo es de solo agregado');
END;

CREATE TRIGGER devolucion_tramo_inmutable BEFORE UPDATE ON devolucion_tramo
WHEN NEW.id IS NOT OLD.id OR NEW.venta_id IS NOT OLD.venta_id OR NEW.intento_id IS NOT OLD.intento_id
	OR NEW.turno_id IS NOT OLD.turno_id OR NEW.dispositivo_id IS NOT OLD.dispositivo_id
	OR NEW.usuario_id IS NOT OLD.usuario_id OR NEW.autorizado_por IS NOT OLD.autorizado_por
	OR NEW.cuenta_cobro_id IS NOT OLD.cuenta_cobro_id OR NEW.medio IS NOT OLD.medio
	OR NEW.monto_centavos IS NOT OLD.monto_centavos OR NEW.modo IS NOT OLD.modo
	OR NEW.clave_idempotencia IS NOT OLD.clave_idempotencia OR NEW.created_at IS NOT OLD.created_at
	OR NOT ((OLD.estado = 'PENDIENTE' AND NEW.estado IN ('DEVUELTA', 'A_MANO'))
		OR (OLD.estado = 'A_MANO' AND NEW.estado = 'HECHA_A_MANO'))
BEGIN
	SELECT RAISE(ABORT, 'devolucion_tramo: ese cambio no se permite');
END;
