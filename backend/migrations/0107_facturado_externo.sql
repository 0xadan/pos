-- T-NUE-102: lo facturado fuera del sistema (web de ARCA) por CUIT y mes, para el tope del monotributo (RF-11, RN-02).
-- Es configuración que carga el Dueño (PIN + auditoría con el valor anterior), no una tabla de registro: se edita y se borra.

CREATE TABLE facturado_externo (
	id             INTEGER PRIMARY KEY CHECK (id > 0),
	cuit           TEXT    NOT NULL REFERENCES cuit_monotributo (cuit),
	mes            TEXT    NOT NULL CHECK (mes GLOB '[0-9][0-9][0-9][0-9]-[0-1][0-9]' AND substr(mes, 6, 2) BETWEEN '01' AND '12'),
	monto_centavos INTEGER NOT NULL CHECK (monto_centavos BETWEEN 1 AND 100000000000),
	created_at     TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	updated_at     TEXT    NOT NULL CHECK (updated_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	UNIQUE (cuit, mes)
) STRICT;
