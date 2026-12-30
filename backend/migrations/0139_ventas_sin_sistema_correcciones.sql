-- 0139_ventas_sin_sistema_correcciones: qué pagos no se unen solos y qué ventas se marcaron por error (T-AND2-04, RN-28.5 y 28.8,
-- RF-95, ADR 0149).
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

-- Un pago de una venta sin sistema que no se une solo a ningún cobro: lo elige el Dueño. Su factura sigue esperando en
-- transferencia_a_elegir; no es lo mismo que ninguna_en, que la suelta.
CREATE TABLE pago_sin_union (
	pago_id    INTEGER PRIMARY KEY REFERENCES pago (id),
	-- NINGUNO: quien pasó dijo que no es ninguno de los que había. VARIOS: había más de uno y no eligió. NO_DISPONIBLE: el que
	-- eligió ya era de otro.
	motivo     TEXT NOT NULL CHECK (motivo IN ('NINGUNO', 'VARIOS', 'NO_DISPONIBLE')),
	created_at TEXT NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
) STRICT;

CREATE TRIGGER pago_sin_union_alta BEFORE INSERT ON pago_sin_union
BEGIN
	SELECT RAISE(ABORT, 'pago_sin_union es de solo agregado')
	WHERE EXISTS (SELECT 1 FROM pago_sin_union WHERE pago_id = NEW.pago_id);
	SELECT RAISE(ABORT, 'pago_sin_union: el pago no espera un cobro')
	WHERE NOT EXISTS (SELECT 1 FROM transferencia_a_elegir WHERE pago_id = NEW.pago_id);
END;
CREATE TRIGGER pago_sin_union_sin_update BEFORE UPDATE ON pago_sin_union
BEGIN
	SELECT RAISE(ABORT, 'pago_sin_union es de solo agregado');
END;
CREATE TRIGGER pago_sin_union_sin_delete BEFORE DELETE ON pago_sin_union
BEGIN
	SELECT RAISE(ABORT, 'pago_sin_union es de solo agregado');
END;

-- Las que se marcaron en el celular como cargadas por error. La clave evita auditarlas dos veces y le dice al celular cuáles
-- puede borrar.
CREATE TABLE venta_contingencia_anulada (
	clave          TEXT    PRIMARY KEY CHECK (length(clave) BETWEEN 1 AND 100),
	hora           TEXT    NOT NULL CHECK (hora GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	total_centavos INTEGER NOT NULL CHECK (total_centavos > 0),
	dispositivo_id INTEGER NOT NULL REFERENCES dispositivo (id),
	pasada_por     INTEGER NOT NULL REFERENCES usuario (id),
	registrada_en  TEXT    NOT NULL CHECK (registrada_en GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
) STRICT;

CREATE TRIGGER venta_contingencia_anulada_alta BEFORE INSERT ON venta_contingencia_anulada
WHEN EXISTS (SELECT 1 FROM venta_contingencia_anulada WHERE clave = NEW.clave)
BEGIN
	SELECT RAISE(ABORT, 'venta_contingencia_anulada es de solo agregado');
END;
CREATE TRIGGER venta_contingencia_anulada_sin_update BEFORE UPDATE ON venta_contingencia_anulada
BEGIN
	SELECT RAISE(ABORT, 'venta_contingencia_anulada es de solo agregado');
END;
CREATE TRIGGER venta_contingencia_anulada_sin_delete BEFORE DELETE ON venta_contingencia_anulada
BEGIN
	SELECT RAISE(ABORT, 'venta_contingencia_anulada es de solo agregado');
END;
