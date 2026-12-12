-- T-PC3-09: tope anual del monotributo por categoría (RF-11, RN-02) e índice del acumulado de los últimos 12 meses.
-- Sin semilla: los topes los carga el Dueño (PIN + auditoría). No es tabla de registro: se edita, no se borra.

CREATE TABLE tope_monotributo (
	id                  INTEGER PRIMARY KEY,
	categoria           TEXT    NOT NULL CHECK (categoria GLOB '[A-K]'),
	tope_anual_centavos INTEGER NOT NULL CHECK (tope_anual_centavos > 0),
	vigencia_desde      TEXT    NOT NULL CHECK (vigencia_desde GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]'),
	created_at          TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	updated_at          TEXT    NOT NULL CHECK (updated_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	UNIQUE (categoria, vigencia_desde)
) STRICT;

CREATE INDEX comprobante_fiscal_tope ON comprobante_fiscal (cuit, fecha_cbte)
	WHERE tipo_cbte IN (11, 13) AND estado NOT IN ('RechazadaARCA', 'Descartado');
