-- 0002_catalogo: rubros, categorías, proveedores, productos, códigos de barras
-- e historial de precios (T-PC1-05). Documento maestro 7.2, RF-34, RF-37,
-- RF-54, RF-59, RF-66, RN-17, RN-20, RN-21. ADR 0007.
-- Fechas: TEXT en UTC con formato 2006-01-02T15:04:05.000Z (como 0001).
-- Columnas de etapas futuras (controla_stock, stock_milesimas, foto_path,
-- nota_vencimiento) las agrega la migración de su etapa.
-- Maestros: borrado lógico. *_sin_delete y *_sin_reemplazo (este último cubre
-- INSERT OR REPLACE e INSERT OR IGNORE sobre un id existente aunque la
-- conexión no tenga recursive_triggers).
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

-- RUBRO (RF-54). Maestro: activo = deleted_at nulo.
CREATE TABLE rubro (
	id         INTEGER PRIMARY KEY CHECK (id > 0),
	nombre     TEXT    NOT NULL CHECK (length(nombre) BETWEEN 1 AND 100),
	created_at TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	updated_at TEXT    NOT NULL CHECK (updated_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	deleted_at TEXT CHECK (deleted_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
) STRICT;

-- NOCASE compara sin mayúsculas solo en ASCII: el servicio cubre los acentos.
CREATE UNIQUE INDEX rubro_nombre_activo ON rubro (nombre COLLATE NOCASE) WHERE deleted_at IS NULL;

CREATE TRIGGER rubro_sin_reemplazo BEFORE INSERT ON rubro
WHEN EXISTS (SELECT 1 FROM rubro WHERE id = NEW.id)
BEGIN
	SELECT RAISE(ABORT, 'rubro: baja lógica, no se reemplaza');
END;

CREATE TRIGGER rubro_sin_delete BEFORE DELETE ON rubro
BEGIN
	SELECT RAISE(ABORT, 'rubro: baja lógica, no se borra');
END;

-- CATEGORIA (RF-54, RN-17). Maestro: activo = deleted_at nulo.
CREATE TABLE categoria (
	id                 INTEGER PRIMARY KEY CHECK (id > 0),
	rubro_id           INTEGER NOT NULL REFERENCES rubro (id),
	nombre             TEXT    NOT NULL CHECK (length(nombre) BETWEEN 1 AND 100),
	margen_objetivo_pb INTEGER NOT NULL CHECK (margen_objetivo_pb BETWEEN 0 AND 1000000),
	created_at         TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	updated_at         TEXT    NOT NULL CHECK (updated_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	deleted_at         TEXT CHECK (deleted_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
) STRICT;

CREATE UNIQUE INDEX categoria_nombre_activo ON categoria (rubro_id, nombre COLLATE NOCASE) WHERE deleted_at IS NULL;

CREATE TRIGGER categoria_sin_reemplazo BEFORE INSERT ON categoria
WHEN EXISTS (SELECT 1 FROM categoria WHERE id = NEW.id)
BEGIN
	SELECT RAISE(ABORT, 'categoria: baja lógica, no se reemplaza');
END;

CREATE TRIGGER categoria_sin_delete BEFORE DELETE ON categoria
BEGIN
	SELECT RAISE(ABORT, 'categoria: baja lógica, no se borra');
END;

-- PROVEEDOR (RF-66). Maestro: activo = 0 si y solo si deleted_at no es nulo.
CREATE TABLE proveedor (
	id          INTEGER PRIMARY KEY CHECK (id > 0),
	nombre      TEXT    NOT NULL CHECK (length(nombre) BETWEEN 1 AND 100),
	cuit        TEXT CHECK (length(cuit) = 11 AND cuit NOT GLOB '*[^0-9]*'),
	telefono    TEXT CHECK (length(telefono) <= 40),
	contacto    TEXT CHECK (length(contacto) <= 100),
	dias_visita TEXT CHECK (length(dias_visita) <= 100),
	notas       TEXT CHECK (length(notas) <= 500),
	activo      INTEGER NOT NULL DEFAULT 1 CHECK (activo IN (0, 1)),
	created_at  TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	updated_at  TEXT    NOT NULL CHECK (updated_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	deleted_at  TEXT CHECK (deleted_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	CHECK ((activo = 1) = (deleted_at IS NULL))
) STRICT;

CREATE UNIQUE INDEX proveedor_nombre_activo ON proveedor (nombre COLLATE NOCASE) WHERE activo = 1;

CREATE TRIGGER proveedor_sin_reemplazo BEFORE INSERT ON proveedor
WHEN EXISTS (SELECT 1 FROM proveedor WHERE id = NEW.id)
BEGIN
	SELECT RAISE(ABORT, 'proveedor: baja lógica, no se reemplaza');
END;

CREATE TRIGGER proveedor_sin_delete BEFORE DELETE ON proveedor
BEGIN
	SELECT RAISE(ABORT, 'proveedor: baja lógica, no se borra');
END;

-- PRODUCTO (7.2, RN-17, RN-20). Maestro: activo = 0 si y solo si deleted_at no es nulo.
-- referencia: 1–20 dígitos, fuera de los rangos reservados 01–09 (genéricos)
-- y 100–399 (PLU). Reglas por tipo:
--   NORMAL:       precio por unidad; sin genérico, PLU ni precio/kg.
--   PRECIO_LIBRE: genérico y margen estimado; sin precio, precio/kg ni PLU.
--   PESABLE:      PLU y precio/kg; sin precio por unidad ni genérico.
CREATE TABLE producto (
	id                    INTEGER PRIMARY KEY CHECK (id > 0),
	referencia            TEXT CHECK (
		length(referencia) BETWEEN 1 AND 20
		AND referencia NOT GLOB '*[^0-9]*'
		AND NOT (length(referencia) = 2 AND referencia GLOB '0[1-9]')
		AND NOT (length(referencia) = 3 AND referencia GLOB '[1-3][0-9][0-9]')),
	nombre                TEXT    NOT NULL CHECK (length(nombre) BETWEEN 1 AND 100),
	marca                 TEXT CHECK (length(marca) <= 60),
	categoria_id          INTEGER NOT NULL REFERENCES categoria (id),
	proveedor_id          INTEGER REFERENCES proveedor (id),
	tipo                  TEXT    NOT NULL CHECK (tipo IN ('NORMAL', 'PRECIO_LIBRE', 'PESABLE')),
	codigo_generico       TEXT CHECK (length(codigo_generico) = 2 AND codigo_generico GLOB '0[1-9]'),
	plu                   INTEGER CHECK (plu BETWEEN 100 AND 399),
	costo_centavos        INTEGER NOT NULL DEFAULT 0 CHECK (costo_centavos >= 0),
	costo_real            INTEGER NOT NULL DEFAULT 0 CHECK (costo_real IN (0, 1)),
	precio_venta_centavos INTEGER CHECK (precio_venta_centavos >= 0),
	precio_kg_centavos    INTEGER CHECK (precio_kg_centavos >= 0),
	margen_estimado_pb    INTEGER CHECK (margen_estimado_pb BETWEEN 0 AND 1000000),
	precio_actualizado_en TEXT    NOT NULL CHECK (precio_actualizado_en GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	activo                INTEGER NOT NULL DEFAULT 1 CHECK (activo IN (0, 1)),
	created_at            TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	updated_at            TEXT    NOT NULL CHECK (updated_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	deleted_at            TEXT CHECK (deleted_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	CHECK ((activo = 1) = (deleted_at IS NULL)),
	CHECK (
		(tipo = 'NORMAL'
			AND precio_venta_centavos IS NOT NULL AND precio_kg_centavos IS NULL
			AND codigo_generico IS NULL AND plu IS NULL)
		OR (tipo = 'PRECIO_LIBRE'
			AND codigo_generico IS NOT NULL AND margen_estimado_pb IS NOT NULL
			AND precio_venta_centavos IS NULL AND precio_kg_centavos IS NULL AND plu IS NULL)
		OR (tipo = 'PESABLE'
			AND plu IS NOT NULL AND precio_kg_centavos IS NOT NULL
			AND precio_venta_centavos IS NULL AND codigo_generico IS NULL))
) STRICT;

-- Únicos entre activos (7.2, RN-20): un producto dado de baja no choca.
CREATE UNIQUE INDEX producto_referencia_activo ON producto (referencia)
	WHERE referencia IS NOT NULL AND activo = 1;
CREATE UNIQUE INDEX producto_generico_activo ON producto (codigo_generico)
	WHERE codigo_generico IS NOT NULL AND activo = 1;
CREATE UNIQUE INDEX producto_plu_activo ON producto (plu)
	WHERE plu IS NOT NULL AND activo = 1;
CREATE INDEX producto_categoria ON producto (categoria_id);
CREATE INDEX producto_proveedor ON producto (proveedor_id) WHERE proveedor_id IS NOT NULL;

CREATE TRIGGER producto_sin_reemplazo BEFORE INSERT ON producto
WHEN EXISTS (SELECT 1 FROM producto WHERE id = NEW.id)
BEGIN
	SELECT RAISE(ABORT, 'producto: baja lógica, no se reemplaza');
END;

CREATE TRIGGER producto_sin_delete BEFORE DELETE ON producto
BEGIN
	SELECT RAISE(ABORT, 'producto: baja lógica, no se borra');
END;

-- CODIGO_BARRA (RF-34): quitar un código es DELETE real (ADR 0007).
-- Solo dígitos (1–20), fuera de los rangos reservados (resolución 5).
-- Precio de pack solo con más de una unidad.
CREATE TABLE codigo_barra (
	codigo               TEXT    PRIMARY KEY CHECK (
		length(codigo) BETWEEN 1 AND 20
		AND codigo NOT GLOB '*[^0-9]*'
		AND NOT (length(codigo) = 2 AND codigo GLOB '0[1-9]')
		AND NOT (length(codigo) = 3 AND codigo GLOB '[1-3][0-9][0-9]')),
	producto_id          INTEGER NOT NULL REFERENCES producto (id),
	unidades_por_pack    INTEGER NOT NULL DEFAULT 1 CHECK (unidades_por_pack >= 1),
	precio_pack_centavos INTEGER CHECK (precio_pack_centavos >= 0),
	created_at           TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	updated_at           TEXT    NOT NULL CHECK (updated_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	CHECK (precio_pack_centavos IS NULL OR unidades_por_pack > 1)
) STRICT;

CREATE INDEX codigo_barra_producto ON codigo_barra (producto_id);

-- HISTORIAL_PRECIO (RF-37, RN-21): registro de solo agregado. NULL = el
-- campo no aplicaba (cambio de tipo); anterior y nuevo siempre distintos.
CREATE TABLE historial_precio (
	id                      INTEGER PRIMARY KEY CHECK (id > 0),
	producto_id             INTEGER NOT NULL REFERENCES producto (id),
	usuario_id              INTEGER NOT NULL REFERENCES usuario (id),
	campo                   TEXT    NOT NULL CHECK (campo IN ('PRECIO', 'PRECIO_KG', 'COSTO')),
	valor_anterior_centavos INTEGER CHECK (valor_anterior_centavos >= 0),
	valor_nuevo_centavos    INTEGER CHECK (valor_nuevo_centavos >= 0),
	origen                  TEXT    NOT NULL CHECK (origen IN ('MANUAL', 'AUMENTO_MASIVO', 'COMPRA', 'IMPORTACION', 'BOLETA_IA')),
	fecha_hora              TEXT    NOT NULL CHECK (fecha_hora GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	created_at              TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	CHECK (valor_anterior_centavos IS NOT valor_nuevo_centavos),
	-- El costo siempre aplica (NOT NULL en producto): su historial no lleva NULL.
	CHECK (campo <> 'COSTO' OR (valor_anterior_centavos IS NOT NULL AND valor_nuevo_centavos IS NOT NULL))
) STRICT;

CREATE INDEX historial_precio_producto ON historial_precio (producto_id, id);

CREATE TRIGGER historial_precio_sin_reemplazo BEFORE INSERT ON historial_precio
WHEN EXISTS (SELECT 1 FROM historial_precio WHERE id = NEW.id)
BEGIN
	SELECT RAISE(ABORT, 'historial_precio es de solo agregado');
END;

CREATE TRIGGER historial_precio_sin_update BEFORE UPDATE ON historial_precio
BEGIN
	SELECT RAISE(ABORT, 'historial_precio es de solo agregado');
END;

CREATE TRIGGER historial_precio_sin_delete BEFORE DELETE ON historial_precio
BEGIN
	SELECT RAISE(ABORT, 'historial_precio es de solo agregado');
END;

-- Datos iniciales (decisiones del Dueño, 2026-11-30; provisorios: se corrigen
-- por API o con una migración nueva). Fechas como «Caja PC» en 0001.
INSERT INTO rubro (nombre, created_at, updated_at) VALUES
	('Almacén',    strftime('%Y-%m-%dT%H:%M:%fZ', 'now'), strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
	('Fiambrería', strftime('%Y-%m-%dT%H:%M:%fZ', 'now'), strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
	('Panadería',  strftime('%Y-%m-%dT%H:%M:%fZ', 'now'), strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
	('Verdulería', strftime('%Y-%m-%dT%H:%M:%fZ', 'now'), strftime('%Y-%m-%dT%H:%M:%fZ', 'now'));

INSERT INTO categoria (rubro_id, nombre, margen_objetivo_pb, created_at, updated_at)
SELECT r.id, c.nombre, 3000, strftime('%Y-%m-%dT%H:%M:%fZ', 'now'), strftime('%Y-%m-%dT%H:%M:%fZ', 'now')
FROM (
	SELECT 1 AS orden, 'Almacén' AS rubro, 'General' AS nombre
	UNION ALL SELECT 2, 'Almacén', 'Almacén'
	UNION ALL SELECT 3, 'Fiambrería', 'Fiambrería'
	UNION ALL SELECT 4, 'Panadería', 'Panadería'
	UNION ALL SELECT 5, 'Verdulería', 'Verdulería'
) AS c JOIN rubro r ON r.nombre = c.rubro
ORDER BY c.orden;

-- Genéricos 01–06 (RF-59): PRECIO_LIBRE, margen estimado 3000 pb, costo estimado 0.
INSERT INTO producto (nombre, categoria_id, tipo, codigo_generico, costo_centavos, costo_real,
	margen_estimado_pb, precio_actualizado_en, activo, created_at, updated_at)
SELECT g.nombre, c.id, 'PRECIO_LIBRE', g.codigo, 0, 0, 3000,
	strftime('%Y-%m-%dT%H:%M:%fZ', 'now'), 1,
	strftime('%Y-%m-%dT%H:%M:%fZ', 'now'), strftime('%Y-%m-%dT%H:%M:%fZ', 'now')
FROM (
	SELECT '01' AS codigo, 'Fiambres' AS nombre, 'Fiambrería' AS rubro, 'Fiambrería' AS categoria
	UNION ALL SELECT '02', 'Pan', 'Panadería', 'Panadería'
	UNION ALL SELECT '03', 'Facturas', 'Panadería', 'Panadería'
	UNION ALL SELECT '04', 'Verdulería', 'Verdulería', 'Verdulería'
	UNION ALL SELECT '05', 'Huevos', 'Almacén', 'Almacén'
	UNION ALL SELECT '06', 'Oferta', 'Almacén', 'Almacén'
) AS g
JOIN rubro r ON r.nombre = g.rubro
JOIN categoria c ON c.rubro_id = r.id AND c.nombre = g.categoria
ORDER BY g.codigo;
