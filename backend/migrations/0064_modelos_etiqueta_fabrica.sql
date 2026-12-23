-- 0064_modelos_etiqueta_fabrica: modelos de etiqueta que trae el sistema (RF-15, ADR 0077): Precio grande, Oferta,
-- Fiambre y Chica. Son filas de modelo_etiqueta con su SVG y la clave en `fabrica` (NULL = clásica o subido por el
-- Dueño). No cuentan para el tope de 20 subidos y no se dan de baja. Si el Dueño ya tiene un modelo activo con el
-- mismo nombre, queda el suyo. «Fiambre» sirve solo para pesables (lo controla el servicio).
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

ALTER TABLE modelo_etiqueta ADD COLUMN fabrica TEXT CHECK (fabrica IN ('precio-grande', 'oferta', 'fiambre', 'chica'));

DROP TRIGGER modelo_etiqueta_tope;
CREATE TRIGGER modelo_etiqueta_tope BEFORE INSERT ON modelo_etiqueta
WHEN NEW.svg IS NOT NULL AND NEW.fabrica IS NULL AND NEW.activo = 1
  AND (SELECT count(*) FROM modelo_etiqueta WHERE svg IS NOT NULL AND fabrica IS NULL AND activo = 1) >= 20
BEGIN
	SELECT RAISE(ABORT, 'modelo_etiqueta: hay 20 modelos activos');
END;

INSERT OR IGNORE INTO modelo_etiqueta (nombre, svg, alto_px, para_pesables, predeterminado, activo, created_at, updated_at, fabrica) VALUES
('Precio grande', '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 576 248" font-family="Liberation Sans" fill="#000"><text x="16" y="44" font-size="36" font-weight="700" data-ancho="544">{{nombre}}</text><text x="288" y="200" font-size="150" font-weight="700" text-anchor="middle">{{precio}}</text><text x="560" y="238" font-size="18" text-anchor="end">{{fecha}}</text></svg>', 248, 0, 0, 1, '2026-12-22T00:00:00.000Z', '2026-12-22T00:00:00.000Z', 'precio-grande'),
('Oferta', '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 576 276" font-family="Liberation Sans" fill="#000"><rect x="0" y="0" width="576" height="52" fill="#000"/><text x="288" y="39" font-size="36" font-weight="700" text-anchor="middle" letter-spacing="12" fill="#fff">OFERTA</text><text x="16" y="92" font-size="34" font-weight="700" data-ancho="544">{{nombre}}</text><text x="16" y="154" font-size="28">Antes {{antes}}</text><text x="288" y="256" font-size="110" font-weight="700" text-anchor="middle">{{precio}}</text></svg>', 276, 0, 0, 1, '2026-12-22T00:00:00.000Z', '2026-12-22T00:00:00.000Z', 'oferta'),
('Fiambre', '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 576 256" font-family="Liberation Sans" fill="#000"><text x="16" y="44" font-size="36" font-weight="700" data-ancho="544">{{nombre}}</text><text x="560" y="164" font-size="110" font-weight="700" text-anchor="end">{{precio_100g}}</text><text x="560" y="194" font-size="26" text-anchor="end">cada 100 g</text><text x="560" y="238" font-size="36" font-weight="700" text-anchor="end">{{precio}} el kilo</text></svg>', 256, 1, 0, 1, '2026-12-22T00:00:00.000Z', '2026-12-22T00:00:00.000Z', 'fiambre'),
('Chica', '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 576 160" font-family="Liberation Sans" fill="#000"><rect x="1" y="1" width="320" height="158" fill="none" stroke="#000" stroke-width="2"/><text x="12" y="34" font-size="24" font-weight="700" data-ancho="270">{{nombre}}</text><text x="160" y="136" font-size="70" font-weight="700" text-anchor="middle">{{precio}}</text></svg>', 160, 0, 0, 1, '2026-12-22T00:00:00.000Z', '2026-12-22T00:00:00.000Z', 'chica');

CREATE TRIGGER modelo_etiqueta_fabrica_fija BEFORE UPDATE ON modelo_etiqueta
WHEN NEW.fabrica IS NOT OLD.fabrica OR (OLD.fabrica IS NOT NULL AND NEW.activo = 0)
BEGIN
	SELECT RAISE(ABORT, 'modelo_etiqueta: los modelos de fábrica no cambian ni se dan de baja');
END;
