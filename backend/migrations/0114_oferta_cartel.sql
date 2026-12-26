-- 0114_oferta_cartel: de qué ofertas hay un cartel impreso, para avisar «Sacá el cartel» cuando terminan (RF-16, 7.2,
-- propuesta 0134, ADR 0119). Va aparte porque una oferta FINALIZADA no se puede modificar. Una fila por oferta: imprimir de
-- nuevo la actualiza y borra la marca de sacado. Sin estados: el aviso se calcula.
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

CREATE TABLE oferta_cartel (
	oferta_id  INTEGER PRIMARY KEY REFERENCES oferta (id),
	impreso_en TEXT    NOT NULL CHECK (impreso_en GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	sacado_en  TEXT    CHECK (sacado_en GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	sacado_por INTEGER REFERENCES usuario (id),
	CHECK ((sacado_en IS NULL) = (sacado_por IS NULL))
) STRICT;

CREATE TRIGGER oferta_cartel_sin_delete BEFORE DELETE ON oferta_cartel
BEGIN
	SELECT RAISE(ABORT, 'oferta_cartel no se borra');
END;

-- Las ofertas que siguen vigentes y ya tienen cartel de la Epson. Las terminadas no, para no llenar Hoy de avisos viejos.
INSERT INTO oferta_cartel (oferta_id, impreso_en)
SELECT c.oferta_id, max(c.impresa_en) FROM cola_cartel c JOIN oferta o ON o.id = c.oferta_id
WHERE c.estado = 'IMPRESA' AND o.estado = 'ACTIVA' AND o.deleted_at IS NULL AND o.vigencia_hasta >= strftime('%Y-%m-%dT%H:%M:%fZ', 'now')
GROUP BY c.oferta_id;
