-- 0008_movimiento_caja: movimientos de caja y cierre válido del turno (T-PC1-18).
-- Documento maestro 7.2 (MOVIMIENTO_CAJA, CAJA_TURNO), RF-20, RF-50, RF-69,
-- RN-22, HU-20, RNF-12, RNF-15.
-- Fechas: TEXT en UTC con formato 2006-01-02T15:04:05.000Z, controlado con CHECK.
-- movimiento_caja es de registro: no se modifica, no se borra ni se reemplaza.
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

-- MOVIMIENTO_CAJA (7.2): retiro (R), pago a proveedor (Y), gasto e ingreso
-- (Alt+I). Importe siempre positivo; el signo lo pone el tipo en RN-22.
-- concepto se cuenta en caracteres (length de TEXT), no en bytes.
CREATE TABLE movimiento_caja (
	id             INTEGER PRIMARY KEY CHECK (id > 0),
	turno_id       INTEGER NOT NULL REFERENCES caja_turno (id),
	usuario_id     INTEGER NOT NULL REFERENCES usuario (id),
	tipo           TEXT    NOT NULL CHECK (tipo IN ('RETIRO', 'PAGO_PROVEEDOR', 'GASTO', 'INGRESO')),
	proveedor_id   INTEGER REFERENCES proveedor (id),
	monto_centavos INTEGER NOT NULL CHECK (monto_centavos BETWEEN 1 AND 10000000000),
	concepto       TEXT    CHECK (concepto IS NULL OR length(concepto) BETWEEN 1 AND 80),
	fecha_hora     TEXT    NOT NULL CHECK (fecha_hora GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	created_at     TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	CHECK ((proveedor_id IS NOT NULL) = (tipo = 'PAGO_PROVEEDOR')),
	CHECK (tipo <> 'INGRESO' OR concepto IS NOT NULL)
) STRICT;

-- Las sumas del esperado y del cierre van por turno y tipo.
CREATE INDEX movimiento_caja_turno_tipo ON movimiento_caja (turno_id, tipo);

-- Frena el reemplazo por id aunque la conexión no tenga recursive_triggers.
CREATE TRIGGER movimiento_caja_sin_reemplazo BEFORE INSERT ON movimiento_caja
WHEN EXISTS (SELECT 1 FROM movimiento_caja WHERE id = NEW.id)
BEGIN
	SELECT RAISE(ABORT, 'movimiento_caja es de solo agregado');
END;

CREATE TRIGGER movimiento_caja_sin_update BEFORE UPDATE ON movimiento_caja
BEGIN
	SELECT RAISE(ABORT, 'movimiento_caja es de solo agregado');
END;

CREATE TRIGGER movimiento_caja_sin_delete BEFORE DELETE ON movimiento_caja
BEGIN
	SELECT RAISE(ABORT, 'movimiento_caja es de solo agregado');
END;

-- RF-20: solo un turno ABIERTO recibe movimientos (el FK cubre el inexistente).
CREATE TRIGGER movimiento_caja_turno_abierto BEFORE INSERT ON movimiento_caja
WHEN NOT EXISTS (SELECT 1 FROM caja_turno WHERE id = NEW.turno_id AND estado = 'ABIERTO')
BEGIN
	SELECT RAISE(ABORT, 'movimiento_caja: el turno no está ABIERTO');
END;

-- RF-20 RN-22: el cierre (ABIERTO → CERRADO) guarda esperado, contado y
-- diferencia; contado entre $0 y $100.000.000 y diferencia = contado − esperado.
-- El esperado puede ser negativo (retiros por encima del esperado).
CREATE TRIGGER caja_turno_cierre_valido BEFORE UPDATE ON caja_turno
WHEN OLD.estado = 'ABIERTO' AND NEW.estado = 'CERRADO'
  AND (NEW.esperado_efectivo_centavos IS NULL
    OR NEW.contado_efectivo_centavos IS NULL
    OR NEW.diferencia_centavos IS NULL
    OR NEW.contado_efectivo_centavos NOT BETWEEN 0 AND 10000000000
    OR NEW.diferencia_centavos <> NEW.contado_efectivo_centavos - NEW.esperado_efectivo_centavos)
BEGIN
	SELECT RAISE(ABORT, 'caja_turno: cierre sin importes válidos');
END;
