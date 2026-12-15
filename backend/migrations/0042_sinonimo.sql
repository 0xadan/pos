-- 0042: sinónimos de búsqueda (RF-87, 7.2 SINONIMO). Editables por el Dueño.
-- «termino» y «equivalente» van normalizados (minúsculas, sin tildes) y de una
-- sola palabra. PALABRA: el término equivale a otra palabra (en los dos
-- sentidos si ambos_sentidos = 1). CATEGORIA: el término lleva a una
-- categoría. «activo» = 0 lo apaga sin borrarlo.
CREATE TABLE sinonimo (
	id             INTEGER PRIMARY KEY CHECK (id > 0),
	termino        TEXT    NOT NULL CHECK (length(termino) BETWEEN 1 AND 50 AND termino NOT GLOB '*[ 	]*'),
	tipo           TEXT    NOT NULL CHECK (tipo IN ('PALABRA', 'CATEGORIA')),
	equivalente    TEXT    CHECK (equivalente IS NULL OR (length(equivalente) BETWEEN 1 AND 50 AND equivalente NOT GLOB '*[ 	]*')),
	categoria_id   INTEGER REFERENCES categoria (id),
	ambos_sentidos INTEGER NOT NULL DEFAULT 0 CHECK (ambos_sentidos IN (0, 1)),
	activo         INTEGER NOT NULL DEFAULT 1 CHECK (activo IN (0, 1)),
	created_at     TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	updated_at     TEXT    NOT NULL CHECK (updated_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	CHECK (
		(tipo = 'PALABRA' AND equivalente IS NOT NULL AND categoria_id IS NULL AND equivalente <> termino)
		OR (tipo = 'CATEGORIA' AND equivalente IS NULL AND categoria_id IS NOT NULL AND ambos_sentidos = 0)
	)
) STRICT;

-- Un mismo sinónimo no se carga dos veces (apagado o no).
CREATE UNIQUE INDEX sinonimo_unico ON sinonimo (termino, tipo, COALESCE(equivalente, ''), COALESCE(categoria_id, 0));
