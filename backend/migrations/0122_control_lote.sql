-- 0122_control_lote: control de los lotes de tarjeta contra la liquidación, después del Cierre Z (T-NUE-133, RN-22, 7.2, ADR 0130).
-- Solo agregado: vale el último control. conciliacion_lote y los cierres no se tocan.
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

CREATE TABLE control_lote (
	id                  INTEGER PRIMARY KEY CHECK (id > 0),
	cuenta_cobro_id     INTEGER NOT NULL REFERENCES cuenta_cobro (id),
	lote                TEXT    NOT NULL CHECK (length(trim(lote)) >= 1 AND length(lote) <= 40),
	-- Suma de los cierres que abarca.
	esperado_centavos   INTEGER NOT NULL CHECK (esperado_centavos >= 0),
	-- Total de ventas de la liquidación, antes de descuentos.
	declarado_centavos  INTEGER NOT NULL CHECK (declarado_centavos BETWEEN 0 AND 10000000000),
	diferencia_centavos INTEGER NOT NULL CHECK (diferencia_centavos = declarado_centavos - esperado_centavos),
	-- 1 si coincide o si se cerró con una nota.
	cerrado             INTEGER NOT NULL CHECK (cerrado IN (0, 1)),
	nota                TEXT    CHECK (nota IS NULL OR (length(trim(nota)) >= 1 AND length(nota) <= 200)),
	usuario_id          INTEGER NOT NULL REFERENCES usuario (id),
	created_at          TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	CHECK (diferencia_centavos <> 0 OR cerrado = 1),
	CHECK (diferencia_centavos = 0 OR cerrado = 0 OR nota IS NOT NULL)
) STRICT;

CREATE TABLE control_lote_cierre (
	control_lote_id      INTEGER NOT NULL REFERENCES control_lote (id),
	conciliacion_lote_id INTEGER NOT NULL REFERENCES conciliacion_lote (id),
	created_at           TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	PRIMARY KEY (control_lote_id, conciliacion_lote_id)
) STRICT;

CREATE TRIGGER control_lote_sin_reemplazo BEFORE INSERT ON control_lote
WHEN EXISTS (SELECT 1 FROM control_lote WHERE id = NEW.id)
BEGIN
	SELECT RAISE(ABORT, 'control_lote es de solo agregado');
END;

CREATE TRIGGER control_lote_sin_update BEFORE UPDATE ON control_lote
BEGIN
	SELECT RAISE(ABORT, 'control_lote es de solo agregado');
END;

CREATE TRIGGER control_lote_sin_delete BEFORE DELETE ON control_lote
BEGIN
	SELECT RAISE(ABORT, 'control_lote es de solo agregado');
END;

CREATE TRIGGER control_lote_cierre_alta BEFORE INSERT ON control_lote_cierre
BEGIN
	SELECT RAISE(ABORT, 'control_lote_cierre es de solo agregado')
	WHERE EXISTS (SELECT 1 FROM control_lote_cierre
		WHERE control_lote_id = NEW.control_lote_id AND conciliacion_lote_id = NEW.conciliacion_lote_id);
	SELECT RAISE(ABORT, 'control_lote_cierre: el cierre tiene que ser del mismo lote y cuenta')
	WHERE NOT EXISTS (SELECT 1 FROM control_lote c JOIN conciliacion_lote cl ON cl.cuenta_cobro_id = c.cuenta_cobro_id AND cl.lote = c.lote
		WHERE c.id = NEW.control_lote_id AND cl.id = NEW.conciliacion_lote_id);
END;

CREATE TRIGGER control_lote_cierre_sin_update BEFORE UPDATE ON control_lote_cierre
BEGIN
	SELECT RAISE(ABORT, 'control_lote_cierre es de solo agregado');
END;

CREATE TRIGGER control_lote_cierre_sin_delete BEFORE DELETE ON control_lote_cierre
BEGIN
	SELECT RAISE(ABORT, 'control_lote_cierre es de solo agregado');
END;
