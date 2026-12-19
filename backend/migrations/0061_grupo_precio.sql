-- 0061_grupo_precio: grupos de precio (T-DIS-23, RF-93, propuesta 0063, ADR 0081). Un grupo es un nombre
-- con el precio, el costo y el margen que comparten sus productos NORMAL. Cada producto agrupado lleva
-- una COPIA de los importes del grupo (la caja, la búsqueda, las ofertas y las etiquetas siguen leyendo
-- el producto); el servicio los cambia todos en la misma transacción (cambiarPreciosTx).
-- grupo_precio no es tabla de registro: se renombra y se borra vacío. Con el grupo vacío, el precio, el
-- costo y el margen son NULL; margen_pb es el implícito sobre el costo (NULL sin costo).
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

CREATE TABLE grupo_precio (
	id                    INTEGER PRIMARY KEY AUTOINCREMENT CHECK (id > 0),
	nombre                TEXT    NOT NULL CHECK (length(nombre) BETWEEN 1 AND 60 AND nombre = trim(nombre)),
	costo_centavos        INTEGER CHECK (costo_centavos IS NULL OR costo_centavos >= 0),
	costo_real            INTEGER NOT NULL DEFAULT 0 CHECK (costo_real IN (0, 1)),
	margen_pb             INTEGER CHECK (margen_pb IS NULL OR margen_pb >= -10000),
	precio_venta_centavos INTEGER CHECK (precio_venta_centavos IS NULL OR precio_venta_centavos >= 0),
	created_at            TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	updated_at            TEXT    NOT NULL CHECK (updated_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
) STRICT;

-- Un nombre por grupo, sin distinguir mayúsculas ni tildes (igual que modelo_cartel_nombre_activo).
CREATE UNIQUE INDEX grupo_precio_nombre ON grupo_precio (
	lower(replace(replace(replace(replace(replace(replace(replace(
	replace(replace(replace(replace(replace(nombre,
	'Á', 'á'), 'É', 'é'), 'Í', 'í'), 'Ó', 'ó'), 'Ú', 'ú'), 'Ñ', 'ñ'), 'Ü', 'ü'),
	'á', 'a'), 'é', 'e'), 'í', 'i'), 'ó', 'o'), 'ú', 'u'))
);

-- Máximo un grupo por producto; NULL = sin grupo.
ALTER TABLE producto ADD COLUMN grupo_precio_id INTEGER REFERENCES grupo_precio (id);

CREATE INDEX producto_grupo_precio ON producto (grupo_precio_id) WHERE grupo_precio_id IS NOT NULL;

-- Respaldo de la regla: solo los productos NORMAL van en un grupo (RF-93).
CREATE TRIGGER producto_grupo_solo_normal_ins BEFORE INSERT ON producto
WHEN NEW.grupo_precio_id IS NOT NULL AND NEW.tipo <> 'NORMAL'
BEGIN
	SELECT RAISE(ABORT, 'producto: solo los productos normales van en un grupo de precio');
END;

CREATE TRIGGER producto_grupo_solo_normal_upd BEFORE UPDATE ON producto
WHEN NEW.grupo_precio_id IS NOT NULL AND NEW.tipo <> 'NORMAL'
BEGIN
	SELECT RAISE(ABORT, 'producto: solo los productos normales van en un grupo de precio');
END;
