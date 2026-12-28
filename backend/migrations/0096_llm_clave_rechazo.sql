-- T-NUE-64 (RF-82, RNF-04): si Google rechazó la clave de la IA guardada. Es estado, no un registro: hay a lo
-- sumo una fila, vale solo mientras la clave sea la misma (clave_cargada_en = secreto.updated_at) y se borra
-- cuando la IA vuelve a contestar. No guarda nada de la clave.
CREATE TABLE llm_clave_rechazo (
  id INTEGER PRIMARY KEY CHECK (id = 1),
  clave_cargada_en TEXT NOT NULL,
  rechazada_en TEXT NOT NULL
) STRICT;
