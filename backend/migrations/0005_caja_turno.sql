-- 0005_caja_turno: turno de caja y su lista de Más usados (T-PC1-09, ADR 0011).
-- Documento maestro 7.2 (CAJA_TURNO), RF-20, RF-63, RN-21, RNF-12, RNF-15.
-- Fechas: TEXT en UTC con formato 2006-01-02T15:04:05.000Z, controlado con CHECK.
-- Las dos tablas son de registro: no se borran ni se reemplazan. Los triggers
-- *_sin_reemplazo frenan INSERT OR REPLACE aunque la conexión no tenga
-- recursive_triggers.
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

-- CAJA_TURNO (7.2): con turno ABIERTO las columnas de cierre van en NULL (RN-22
-- las calcula el cierre, T-PC1-18). created_at es igual a apertura.
CREATE TABLE caja_turno (
	id                         INTEGER PRIMARY KEY CHECK (id > 0),
	usuario_id                 INTEGER NOT NULL REFERENCES usuario (id),
	dispositivo_id             INTEGER NOT NULL REFERENCES dispositivo (id),
	estado                     TEXT    NOT NULL CHECK (estado IN ('ABIERTO', 'CERRADO')),
	fondo_fijo_centavos        INTEGER NOT NULL CHECK (fondo_fijo_centavos BETWEEN 0 AND 10000000000),
	esperado_efectivo_centavos INTEGER,
	contado_efectivo_centavos  INTEGER,
	diferencia_centavos        INTEGER,
	apertura                   TEXT    NOT NULL CHECK (apertura GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	cierre                     TEXT CHECK (cierre GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	created_at                 TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	CHECK (estado <> 'ABIERTO' OR (esperado_efectivo_centavos IS NULL AND contado_efectivo_centavos IS NULL
		AND diferencia_centavos IS NULL AND cierre IS NULL)),
	CHECK (estado <> 'CERRADO' OR cierre IS NOT NULL),
	CHECK ((contado_efectivo_centavos IS NULL) = (diferencia_centavos IS NULL))
) STRICT;

-- Un solo turno ABIERTO en el local (decisión 9).
CREATE UNIQUE INDEX caja_turno_un_abierto ON caja_turno (estado) WHERE estado = 'ABIERTO';

-- Frena el reemplazo por id y también el segundo ABIERTO: sin
-- recursive_triggers, un INSERT OR REPLACE con id nuevo y estado ABIERTO
-- borraría el turno abierto al chocar con caja_turno_un_abierto. El mensaje
-- 'ya hay un turno ABIERTO' lo traduce el adaptador a ErrTurnoAbierto.
CREATE TRIGGER caja_turno_sin_reemplazo BEFORE INSERT ON caja_turno
WHEN EXISTS (SELECT 1 FROM caja_turno WHERE id = NEW.id)
  OR (NEW.estado = 'ABIERTO' AND EXISTS (SELECT 1 FROM caja_turno WHERE estado = 'ABIERTO'))
BEGIN
	SELECT RAISE(ABORT, 'caja_turno es de solo agregado')
	WHERE EXISTS (SELECT 1 FROM caja_turno WHERE id = NEW.id);
	SELECT RAISE(ABORT, 'caja_turno: ya hay un turno ABIERTO');
END;

CREATE TRIGGER caja_turno_sin_delete BEFORE DELETE ON caja_turno
BEGIN
	SELECT RAISE(ABORT, 'caja_turno es de solo agregado');
END;

CREATE TRIGGER caja_turno_inmutable BEFORE UPDATE ON caja_turno
WHEN NEW.id IS NOT OLD.id
  OR NEW.usuario_id IS NOT OLD.usuario_id
  OR NEW.dispositivo_id IS NOT OLD.dispositivo_id
  OR NEW.fondo_fijo_centavos IS NOT OLD.fondo_fijo_centavos
  OR NEW.apertura IS NOT OLD.apertura
  OR NEW.created_at IS NOT OLD.created_at
BEGIN
	SELECT RAISE(ABORT, 'caja_turno: los datos de la apertura no cambian');
END;

CREATE TRIGGER caja_turno_cerrado_final BEFORE UPDATE ON caja_turno
WHEN OLD.estado = 'CERRADO'
BEGIN
	SELECT RAISE(ABORT, 'caja_turno: un turno CERRADO no cambia');
END;

-- CAJA_TURNO_MAS_USADO (ADR 0011, RF-63): la lista de Más usados fijada al
-- abrir el turno. Guarda solo el producto; nombre y precio se leen del
-- catálogo vigente. WITHOUT ROWID: sin rowid no hay REPLACE por rowid que
-- esquive caja_turno_mas_usado_sin_reemplazo.
CREATE TABLE caja_turno_mas_usado (
	turno_id    INTEGER NOT NULL REFERENCES caja_turno (id),
	posicion    INTEGER NOT NULL CHECK (posicion >= 1),
	producto_id INTEGER NOT NULL REFERENCES producto (id),
	created_at  TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	PRIMARY KEY (turno_id, posicion),
	UNIQUE (turno_id, producto_id)
) STRICT, WITHOUT ROWID;

CREATE TRIGGER caja_turno_mas_usado_sin_reemplazo BEFORE INSERT ON caja_turno_mas_usado
WHEN EXISTS (SELECT 1 FROM caja_turno_mas_usado
	WHERE turno_id = NEW.turno_id AND (posicion = NEW.posicion OR producto_id = NEW.producto_id))
BEGIN
	SELECT RAISE(ABORT, 'caja_turno_mas_usado es de solo agregado');
END;

CREATE TRIGGER caja_turno_mas_usado_sin_update BEFORE UPDATE ON caja_turno_mas_usado
BEGIN
	SELECT RAISE(ABORT, 'caja_turno_mas_usado es de solo agregado');
END;

CREATE TRIGGER caja_turno_mas_usado_sin_delete BEFORE DELETE ON caja_turno_mas_usado
BEGIN
	SELECT RAISE(ABORT, 'caja_turno_mas_usado es de solo agregado');
END;
