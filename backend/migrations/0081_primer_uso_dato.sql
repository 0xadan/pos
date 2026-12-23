-- T-NUE-67 (ADR 0087): lo que la guía del primer uso tiene que recordar: qué trajo StarPOS y qué pasos se
-- saltaron. Es estado de la pantalla, no un registro.
CREATE TABLE primer_uso_dato (
  clave TEXT PRIMARY KEY CHECK (clave IN ('starpos', 'saltados')),
  valor TEXT NOT NULL CHECK (json_valid(valor)),
  updated_at TEXT NOT NULL
) STRICT;
