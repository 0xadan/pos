-- 0151_sorteo: sorteo con cupones (T-NUE-161). RF-100, RN-32, documento maestro 7.2, ADR 0157.
-- sorteo guarda tres estados (no es una quinta máquina de 7.4): lo demás se calcula con las fechas, el resultado y
-- el retiro. Cupones, números, anulaciones, resultados y retiros son de solo agregado; sorteo_impresion solo cambia
-- impreso_en, una vez. Fechas en UTC salvo retira_hasta (día de Buenos Aires). Ninguna tabla guarda datos de quien
-- participa.
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

CREATE TABLE sorteo (
	id                         INTEGER PRIMARY KEY CHECK (id > 0),
	nombre                     TEXT    NOT NULL,
	estado                     TEXT    NOT NULL CHECK (estado IN ('BORRADOR', 'ACTIVO', 'SUSPENDIDO')),
	compras_desde              TEXT CHECK (compras_desde IS NULL OR compras_desde GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	compras_hasta              TEXT CHECK (compras_hasta IS NULL OR compras_hasta GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	fecha_sorteo               TEXT CHECK (fecha_sorteo IS NULL OR fecha_sorteo GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	monto_por_numero_centavos  INTEGER CHECK (monto_por_numero_centavos IS NULL OR monto_por_numero_centavos > 0),
	tope_numeros_por_compra    INTEGER CHECK (tope_numeros_por_compra IS NULL OR tope_numeros_por_compra > 0),
	plazo_retiro_dias          INTEGER CHECK (plazo_retiro_dias IS NULL OR plazo_retiro_dias > 0),
	enlace_grupo               TEXT CHECK (enlace_grupo IS NULL OR length(CAST(enlace_grupo AS BLOB)) <= 120),
	motivo_suspension          TEXT,
	suspendido_en              TEXT,
	creado_en                  TEXT    NOT NULL,
	clave_solicitud            TEXT UNIQUE,
	CHECK (estado = 'BORRADOR' OR (compras_desde IS NOT NULL AND compras_hasta IS NOT NULL AND fecha_sorteo IS NOT NULL
		AND monto_por_numero_centavos IS NOT NULL AND tope_numeros_por_compra IS NOT NULL AND plazo_retiro_dias IS NOT NULL))
) STRICT;

-- La venta busca el sorteo activo de su hora: una lectura por índice.
CREATE INDEX sorteo_activo ON sorteo (compras_desde, compras_hasta) WHERE estado = 'ACTIVO';

CREATE TABLE sorteo_premio (
	sorteo_id          INTEGER NOT NULL REFERENCES sorteo (id),
	producto_id        INTEGER NOT NULL REFERENCES producto (id),
	cantidad_milesimas INTEGER NOT NULL CHECK (cantidad_milesimas > 0),
	costo_centavos     INTEGER NOT NULL CHECK (costo_centavos >= 0),
	UNIQUE (sorteo_id, producto_id)
) STRICT;

CREATE TABLE sorteo_cupon (
	id              INTEGER PRIMARY KEY CHECK (id > 0),
	sorteo_id       INTEGER NOT NULL REFERENCES sorteo (id),
	venta_id        INTEGER UNIQUE REFERENCES venta (id),
	base_centavos   INTEGER NOT NULL CHECK (base_centavos >= 0),
	fiado_centavos  INTEGER NOT NULL CHECK (fiado_centavos >= 0),
	tope_aplicado   INTEGER NOT NULL CHECK (tope_aplicado IN (0, 1)),
	usuario_id      INTEGER NOT NULL REFERENCES usuario (id),
	autorizado_por  INTEGER REFERENCES usuario (id),
	clave_solicitud TEXT UNIQUE,
	creado_en       TEXT    NOT NULL
) STRICT;

CREATE INDEX sorteo_cupon_sorteo ON sorteo_cupon (sorteo_id, id);
CREATE INDEX sorteo_cupon_gratis ON sorteo_cupon (creado_en) WHERE venta_id IS NULL;

CREATE TABLE sorteo_numero (
	id        INTEGER PRIMARY KEY CHECK (id > 0),
	sorteo_id INTEGER NOT NULL REFERENCES sorteo (id),
	numero    INTEGER NOT NULL CHECK (numero > 0),
	venta_id  INTEGER REFERENCES venta (id),
	cupon_id  INTEGER NOT NULL REFERENCES sorteo_cupon (id),
	UNIQUE (sorteo_id, numero)
) STRICT;

CREATE INDEX sorteo_numero_cupon ON sorteo_numero (cupon_id);

CREATE TABLE sorteo_anulacion (
	id               INTEGER PRIMARY KEY CHECK (id > 0),
	sorteo_numero_id INTEGER NOT NULL UNIQUE REFERENCES sorteo_numero (id),
	devolucion_id    INTEGER REFERENCES devolucion (id),
	motivo           TEXT    NOT NULL,
	creado_en        TEXT    NOT NULL
) STRICT;

CREATE TABLE sorteo_impresion (
	id              INTEGER PRIMARY KEY CHECK (id > 0),
	cupon_id        INTEGER NOT NULL REFERENCES sorteo_cupon (id),
	reimpresion     INTEGER NOT NULL CHECK (reimpresion IN (0, 1)),
	clave_solicitud TEXT UNIQUE,
	usuario_id      INTEGER NOT NULL REFERENCES usuario (id),
	autorizado_por  INTEGER REFERENCES usuario (id),
	pedido_en       TEXT    NOT NULL,
	impreso_en      TEXT
) STRICT;

CREATE INDEX sorteo_impresion_cupon ON sorteo_impresion (cupon_id, id);

CREATE TABLE sorteo_resultado (
	id               INTEGER PRIMARY KEY CHECK (id > 0),
	sorteo_id        INTEGER NOT NULL REFERENCES sorteo (id),
	sorteo_numero_id INTEGER NOT NULL UNIQUE REFERENCES sorteo_numero (id),
	orden            INTEGER NOT NULL CHECK (orden > 0),
	elegido_en       TEXT    NOT NULL,
	retira_hasta     TEXT    NOT NULL,
	usuario_id       INTEGER NOT NULL REFERENCES usuario (id),
	autorizado_por   INTEGER NOT NULL REFERENCES usuario (id),
	clave_solicitud  TEXT    NOT NULL UNIQUE,
	en_juego         INTEGER NOT NULL CHECK (en_juego > 0),
	gratis           INTEGER NOT NULL CHECK (gratis >= 0),
	anulados         INTEGER NOT NULL CHECK (anulados >= 0),
	indice           INTEGER NOT NULL CHECK (indice >= 0),
	lista_sha256     TEXT    NOT NULL,
	UNIQUE (sorteo_id, orden)
) STRICT;

CREATE TABLE sorteo_retiro (
	id                  INTEGER PRIMARY KEY CHECK (id > 0),
	sorteo_resultado_id INTEGER NOT NULL UNIQUE REFERENCES sorteo_resultado (id),
	retirado_en         TEXT    NOT NULL,
	usuario_id          INTEGER NOT NULL REFERENCES usuario (id),
	clave_solicitud     TEXT    NOT NULL UNIQUE
) STRICT;

-- Dos sorteos activos no se superponen en fechas.
CREATE TRIGGER sorteo_sin_superposicion_alta BEFORE INSERT ON sorteo
WHEN NEW.estado = 'ACTIVO' AND EXISTS (SELECT 1 FROM sorteo
	WHERE estado = 'ACTIVO' AND compras_desde <= NEW.compras_hasta AND compras_hasta >= NEW.compras_desde)
BEGIN SELECT RAISE(ABORT, 'ya hay un sorteo activo en esas fechas'); END;

CREATE TRIGGER sorteo_sin_superposicion_cambio BEFORE UPDATE OF estado, compras_desde, compras_hasta ON sorteo
WHEN NEW.estado = 'ACTIVO' AND EXISTS (SELECT 1 FROM sorteo
	WHERE id <> OLD.id AND estado = 'ACTIVO' AND compras_desde <= NEW.compras_hasta AND compras_hasta >= NEW.compras_desde)
BEGIN SELECT RAISE(ABORT, 'ya hay un sorteo activo en esas fechas'); END;

-- Con números entregados las condiciones no cambian.
CREATE TRIGGER sorteo_condiciones_fijas BEFORE UPDATE ON sorteo
WHEN EXISTS (SELECT 1 FROM sorteo_numero WHERE sorteo_id = OLD.id) AND (
	NEW.id IS NOT OLD.id OR NEW.compras_desde IS NOT OLD.compras_desde OR NEW.compras_hasta IS NOT OLD.compras_hasta
	OR NEW.fecha_sorteo IS NOT OLD.fecha_sorteo OR NEW.monto_por_numero_centavos IS NOT OLD.monto_por_numero_centavos
	OR NEW.tope_numeros_por_compra IS NOT OLD.tope_numeros_por_compra
	OR NEW.plazo_retiro_dias IS NOT OLD.plazo_retiro_dias)
BEGIN SELECT RAISE(ABORT, 'el sorteo ya entregó números'); END;

CREATE TRIGGER sorteo_sin_delete BEFORE DELETE ON sorteo
BEGIN SELECT RAISE(ABORT, 'sorteo no se borra'); END;
CREATE TRIGGER sorteo_sin_reemplazo BEFORE INSERT ON sorteo
WHEN EXISTS (SELECT 1 FROM sorteo WHERE id = NEW.id OR clave_solicitud = NEW.clave_solicitud)
BEGIN SELECT RAISE(ABORT, 'sorteo no se reemplaza'); END;

CREATE TRIGGER sorteo_premio_fijo_alta BEFORE INSERT ON sorteo_premio
WHEN EXISTS (SELECT 1 FROM sorteo_numero WHERE sorteo_id = NEW.sorteo_id)
	OR EXISTS (SELECT 1 FROM sorteo_premio WHERE sorteo_id = NEW.sorteo_id AND producto_id = NEW.producto_id)
BEGIN SELECT RAISE(ABORT, 'el premio no se puede cambiar'); END;
CREATE TRIGGER sorteo_premio_fijo_cambio BEFORE UPDATE ON sorteo_premio
WHEN EXISTS (SELECT 1 FROM sorteo_numero WHERE sorteo_id IN (OLD.sorteo_id, NEW.sorteo_id))
BEGIN SELECT RAISE(ABORT, 'el premio no se puede cambiar'); END;
CREATE TRIGGER sorteo_premio_fijo_baja BEFORE DELETE ON sorteo_premio
WHEN EXISTS (SELECT 1 FROM sorteo_numero WHERE sorteo_id = OLD.sorteo_id)
BEGIN SELECT RAISE(ABORT, 'el premio no se puede cambiar'); END;

CREATE TRIGGER sorteo_cupon_sin_delete BEFORE DELETE ON sorteo_cupon
BEGIN SELECT RAISE(ABORT, 'sorteo_cupon es de solo agregado'); END;
CREATE TRIGGER sorteo_cupon_sin_update BEFORE UPDATE ON sorteo_cupon
BEGIN SELECT RAISE(ABORT, 'sorteo_cupon es de solo agregado'); END;
CREATE TRIGGER sorteo_cupon_sin_reemplazo BEFORE INSERT ON sorteo_cupon
WHEN EXISTS (SELECT 1 FROM sorteo_cupon WHERE id = NEW.id OR venta_id = NEW.venta_id OR clave_solicitud = NEW.clave_solicitud)
BEGIN SELECT RAISE(ABORT, 'sorteo_cupon es de solo agregado'); END;

-- La venta y el sorteo de un número son los de su cupón.
CREATE TRIGGER sorteo_numero_de_su_cupon BEFORE INSERT ON sorteo_numero
WHEN NOT EXISTS (SELECT 1 FROM sorteo_cupon
	WHERE id = NEW.cupon_id AND sorteo_id = NEW.sorteo_id AND venta_id IS NEW.venta_id)
BEGIN SELECT RAISE(ABORT, 'el número no es de ese cupón'); END;
CREATE TRIGGER sorteo_numero_sin_delete BEFORE DELETE ON sorteo_numero
BEGIN SELECT RAISE(ABORT, 'sorteo_numero es de solo agregado'); END;
CREATE TRIGGER sorteo_numero_sin_update BEFORE UPDATE ON sorteo_numero
BEGIN SELECT RAISE(ABORT, 'sorteo_numero es de solo agregado'); END;
CREATE TRIGGER sorteo_numero_sin_reemplazo BEFORE INSERT ON sorteo_numero
WHEN EXISTS (SELECT 1 FROM sorteo_numero WHERE id = NEW.id OR (sorteo_id = NEW.sorteo_id AND numero = NEW.numero))
BEGIN SELECT RAISE(ABORT, 'sorteo_numero es de solo agregado'); END;

CREATE TRIGGER sorteo_anulacion_sin_delete BEFORE DELETE ON sorteo_anulacion
BEGIN SELECT RAISE(ABORT, 'sorteo_anulacion es de solo agregado'); END;
CREATE TRIGGER sorteo_anulacion_sin_update BEFORE UPDATE ON sorteo_anulacion
BEGIN SELECT RAISE(ABORT, 'sorteo_anulacion es de solo agregado'); END;
CREATE TRIGGER sorteo_anulacion_sin_reemplazo BEFORE INSERT ON sorteo_anulacion
WHEN EXISTS (SELECT 1 FROM sorteo_anulacion WHERE id = NEW.id OR sorteo_numero_id = NEW.sorteo_numero_id)
BEGIN SELECT RAISE(ABORT, 'sorteo_anulacion es de solo agregado'); END;

CREATE TRIGGER sorteo_impresion_inmutable BEFORE UPDATE ON sorteo_impresion
WHEN OLD.impreso_en IS NOT NULL OR NEW.impreso_en IS NULL OR NEW.id IS NOT OLD.id OR NEW.cupon_id IS NOT OLD.cupon_id
	OR NEW.reimpresion IS NOT OLD.reimpresion OR NEW.clave_solicitud IS NOT OLD.clave_solicitud
	OR NEW.usuario_id IS NOT OLD.usuario_id OR NEW.autorizado_por IS NOT OLD.autorizado_por
	OR NEW.pedido_en IS NOT OLD.pedido_en
BEGIN SELECT RAISE(ABORT, 'en sorteo_impresion solo se marca impreso_en, una vez'); END;
CREATE TRIGGER sorteo_impresion_sin_delete BEFORE DELETE ON sorteo_impresion
BEGIN SELECT RAISE(ABORT, 'sorteo_impresion es de solo agregado'); END;
CREATE TRIGGER sorteo_impresion_sin_reemplazo BEFORE INSERT ON sorteo_impresion
WHEN EXISTS (SELECT 1 FROM sorteo_impresion WHERE id = NEW.id OR clave_solicitud = NEW.clave_solicitud)
BEGIN SELECT RAISE(ABORT, 'sorteo_impresion es de solo agregado'); END;

-- Con el premio retirado no se elige otro; el número es del mismo sorteo.
CREATE TRIGGER sorteo_resultado_sin_retiro_previo BEFORE INSERT ON sorteo_resultado
WHEN EXISTS (SELECT 1 FROM sorteo_resultado r JOIN sorteo_retiro t ON t.sorteo_resultado_id = r.id
		WHERE r.sorteo_id = NEW.sorteo_id)
	OR NOT EXISTS (SELECT 1 FROM sorteo_numero WHERE id = NEW.sorteo_numero_id AND sorteo_id = NEW.sorteo_id)
BEGIN SELECT RAISE(ABORT, 'no se puede elegir ese ganador'); END;
CREATE TRIGGER sorteo_resultado_sin_delete BEFORE DELETE ON sorteo_resultado
BEGIN SELECT RAISE(ABORT, 'sorteo_resultado es de solo agregado'); END;
CREATE TRIGGER sorteo_resultado_sin_update BEFORE UPDATE ON sorteo_resultado
BEGIN SELECT RAISE(ABORT, 'sorteo_resultado es de solo agregado'); END;
CREATE TRIGGER sorteo_resultado_sin_reemplazo BEFORE INSERT ON sorteo_resultado
WHEN EXISTS (SELECT 1 FROM sorteo_resultado WHERE id = NEW.id OR sorteo_numero_id = NEW.sorteo_numero_id
	OR clave_solicitud = NEW.clave_solicitud OR (sorteo_id = NEW.sorteo_id AND orden = NEW.orden))
BEGIN SELECT RAISE(ABORT, 'sorteo_resultado es de solo agregado'); END;

CREATE TRIGGER sorteo_retiro_sin_delete BEFORE DELETE ON sorteo_retiro
BEGIN SELECT RAISE(ABORT, 'sorteo_retiro es de solo agregado'); END;
-- Retira solo el ganador vigente, y una vez por sorteo.
CREATE TRIGGER sorteo_retiro_del_vigente BEFORE INSERT ON sorteo_retiro
WHEN EXISTS (SELECT 1 FROM sorteo_resultado r JOIN sorteo_resultado o ON o.sorteo_id = r.sorteo_id
		WHERE r.id = NEW.sorteo_resultado_id
			AND (o.orden > r.orden OR EXISTS (SELECT 1 FROM sorteo_retiro WHERE sorteo_resultado_id = o.id)))
BEGIN SELECT RAISE(ABORT, 'ese premio no se puede retirar'); END;
CREATE TRIGGER sorteo_retiro_sin_update BEFORE UPDATE ON sorteo_retiro
BEGIN SELECT RAISE(ABORT, 'sorteo_retiro es de solo agregado'); END;
CREATE TRIGGER sorteo_retiro_sin_reemplazo BEFORE INSERT ON sorteo_retiro
WHEN EXISTS (SELECT 1 FROM sorteo_retiro WHERE id = NEW.id OR sorteo_resultado_id = NEW.sorteo_resultado_id
	OR clave_solicitud = NEW.clave_solicitud)
BEGIN SELECT RAISE(ABORT, 'sorteo_retiro es de solo agregado'); END;
