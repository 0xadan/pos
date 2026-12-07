-- 0011_compras: compras manuales a proveedores (T-PC1-21).
-- Documento maestro 7.2 (COMPRA, COMPRA_ITEM), RF-65, RN-21, RNF-12, RNF-14,
-- RNF-15, ADR 0022.
-- compra.clave_solicitud es la clave idempotente del alta (ADR 0022).
-- compra y compra_item son tablas de registro de solo agregado (sin UPDATE,
-- sin DELETE, sin REPLACE/UPSERT).
-- fecha es la del comprobante, en día local (YYYY-MM-DD); created_at es UTC.
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

CREATE TABLE compra (
	id                 INTEGER PRIMARY KEY CHECK (id > 0),
	proveedor_id       INTEGER NOT NULL REFERENCES proveedor (id),
	usuario_id         INTEGER NOT NULL REFERENCES usuario (id),
	fecha              TEXT    NOT NULL CHECK (fecha GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]'),
	numero_comprobante TEXT,
	total_centavos     INTEGER NOT NULL CHECK (total_centavos >= 0),
	origen             TEXT    NOT NULL CHECK (origen IN ('MANUAL', 'BOLETA_IA')),
	archivo_path       TEXT,
	clave_solicitud    TEXT    NOT NULL UNIQUE CHECK (length(clave_solicitud) > 0),
	created_at         TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
) STRICT;

CREATE INDEX compra_proveedor_numero ON compra (proveedor_id, numero_comprobante);

CREATE TABLE compra_item (
	id                      INTEGER PRIMARY KEY CHECK (id > 0),
	compra_id               INTEGER NOT NULL REFERENCES compra (id),
	producto_id             INTEGER NOT NULL REFERENCES producto (id),
	descripcion             TEXT    NOT NULL,
	cantidad_milesimas      INTEGER NOT NULL CHECK (cantidad_milesimas > 0),
	unidades_por_pack       INTEGER NOT NULL CHECK (unidades_por_pack >= 1),
	costo_unitario_centavos INTEGER NOT NULL CHECK (costo_unitario_centavos >= 0),
	created_at              TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	UNIQUE (compra_id, producto_id)
) STRICT;

-- REPLACE borra antes de insertar (y sin recursive_triggers no dispara el
-- trigger de DELETE): se rechaza antes del INSERT.
CREATE TRIGGER compra_sin_reemplazo BEFORE INSERT ON compra
WHEN EXISTS (SELECT 1 FROM compra WHERE id = NEW.id OR clave_solicitud = NEW.clave_solicitud)
BEGIN
	SELECT RAISE(ABORT, 'compra es de solo agregado');
END;

CREATE TRIGGER compra_sin_update BEFORE UPDATE ON compra
BEGIN
	SELECT RAISE(ABORT, 'compra es de solo agregado');
END;

CREATE TRIGGER compra_sin_delete BEFORE DELETE ON compra
BEGIN
	SELECT RAISE(ABORT, 'compra es de solo agregado');
END;

CREATE TRIGGER compra_item_sin_reemplazo BEFORE INSERT ON compra_item
WHEN EXISTS (SELECT 1 FROM compra_item WHERE id = NEW.id)
  OR EXISTS (SELECT 1 FROM compra_item WHERE compra_id = NEW.compra_id AND producto_id = NEW.producto_id)
BEGIN
	SELECT RAISE(ABORT, 'compra_item es de solo agregado');
END;

CREATE TRIGGER compra_item_sin_update BEFORE UPDATE ON compra_item
BEGIN
	SELECT RAISE(ABORT, 'compra_item es de solo agregado');
END;

CREATE TRIGGER compra_item_sin_delete BEFORE DELETE ON compra_item
BEGIN
	SELECT RAISE(ABORT, 'compra_item es de solo agregado');
END;
