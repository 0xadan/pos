-- 0146_modelos_etiqueta_fabrica_sin_marco: los modelos de etiqueta de fábrica ocupan los 72 mm imprimibles (576 puntos),
-- sin marco y con la letra más grande (FIX-20261231-prueba-real). Solo cambia las filas de fábrica cuyo SVG sigue siendo
-- el de 0064; los modelos que subió el Dueño no se tocan. «Volver a poner» uno eliminado reactiva su fila, así que
-- también trae el diseño nuevo. Una vez aplicada, esta migración NO se edita.

-- El disparador de «no se edita» se saca solo para este cambio y vuelve igual que en 0059.
DROP TRIGGER modelo_etiqueta_inmutable;

UPDATE modelo_etiqueta SET alto_px = 332, updated_at = strftime('%Y-%m-%dT%H:%M:%fZ','now'),
	svg = '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 576 332" font-family="Liberation Sans" fill="#000"><text x="288" y="46" font-size="48" font-weight="700" text-anchor="middle" data-ancho="572">{{nombre}}</text><text x="288" y="262" font-size="210" font-weight="700" text-anchor="middle">{{precio}}</text><text x="572" y="328" font-size="24" text-anchor="end">{{fecha}}</text></svg>'
WHERE fabrica = 'precio-grande' AND svg = '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 576 248" font-family="Liberation Sans" fill="#000"><text x="16" y="44" font-size="36" font-weight="700" data-ancho="544">{{nombre}}</text><text x="288" y="200" font-size="150" font-weight="700" text-anchor="middle">{{precio}}</text><text x="560" y="238" font-size="18" text-anchor="end">{{fecha}}</text></svg>';

UPDATE modelo_etiqueta SET alto_px = 356, updated_at = strftime('%Y-%m-%dT%H:%M:%fZ','now'),
	svg = '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 576 356" font-family="Liberation Sans" fill="#000"><rect x="0" y="0" width="576" height="76" fill="#000"/><text x="288" y="59" font-size="60" font-weight="700" text-anchor="middle" letter-spacing="16" fill="#fff">OFERTA</text><text x="288" y="122" font-size="44" font-weight="700" text-anchor="middle" data-ancho="572">{{nombre}}</text><text x="288" y="208" font-size="36" text-anchor="middle">Antes {{antes}}</text><text x="288" y="328" font-size="150" font-weight="700" text-anchor="middle">{{precio}}</text></svg>'
WHERE fabrica = 'oferta' AND svg = '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 576 276" font-family="Liberation Sans" fill="#000"><rect x="0" y="0" width="576" height="52" fill="#000"/><text x="288" y="39" font-size="36" font-weight="700" text-anchor="middle" letter-spacing="12" fill="#fff">OFERTA</text><text x="16" y="92" font-size="34" font-weight="700" data-ancho="544">{{nombre}}</text><text x="16" y="154" font-size="28">Antes {{antes}}</text><text x="288" y="256" font-size="110" font-weight="700" text-anchor="middle">{{precio}}</text></svg>';

UPDATE modelo_etiqueta SET alto_px = 336, updated_at = strftime('%Y-%m-%dT%H:%M:%fZ','now'),
	svg = '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 576 336" font-family="Liberation Sans" fill="#000"><text x="288" y="44" font-size="46" font-weight="700" text-anchor="middle" data-ancho="572">{{nombre}}</text><text x="288" y="228" font-size="180" font-weight="700" text-anchor="middle">{{precio_100g}}</text><text x="288" y="276" font-size="34" text-anchor="middle">cada 100 g</text><text x="288" y="323" font-size="54" font-weight="700" text-anchor="middle">{{precio}} el kilo</text></svg>'
WHERE fabrica = 'fiambre' AND svg = '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 576 256" font-family="Liberation Sans" fill="#000"><text x="16" y="44" font-size="36" font-weight="700" data-ancho="544">{{nombre}}</text><text x="560" y="164" font-size="110" font-weight="700" text-anchor="end">{{precio_100g}}</text><text x="560" y="194" font-size="26" text-anchor="end">cada 100 g</text><text x="560" y="238" font-size="36" font-weight="700" text-anchor="end">{{precio}} el kilo</text></svg>';

UPDATE modelo_etiqueta SET alto_px = 172, updated_at = strftime('%Y-%m-%dT%H:%M:%fZ','now'),
	svg = '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 576 172" font-family="Liberation Sans" fill="#000"><text x="288" y="28" font-size="30" font-weight="700" text-anchor="middle" data-ancho="572">{{nombre}}</text><text x="288" y="149" font-size="120" font-weight="700" text-anchor="middle">{{precio}}</text></svg>'
WHERE fabrica = 'chica' AND svg = '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 576 160" font-family="Liberation Sans" fill="#000"><rect x="1" y="1" width="320" height="158" fill="none" stroke="#000" stroke-width="2"/><text x="12" y="34" font-size="24" font-weight="700" data-ancho="270">{{nombre}}</text><text x="160" y="136" font-size="70" font-weight="700" text-anchor="middle">{{precio}}</text></svg>';

CREATE TRIGGER modelo_etiqueta_inmutable BEFORE UPDATE ON modelo_etiqueta
WHEN NEW.id IS NOT OLD.id
  OR NEW.nombre IS NOT OLD.nombre
  OR NEW.svg IS NOT OLD.svg
  OR NEW.alto_px IS NOT OLD.alto_px
  OR NEW.para_pesables IS NOT OLD.para_pesables
  OR NEW.created_at IS NOT OLD.created_at
BEGIN
	SELECT RAISE(ABORT, 'modelo_etiqueta: el modelo no se edita, se sube otro');
END;
