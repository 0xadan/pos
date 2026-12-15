-- T-PC4-02 (RF-32, RN-21): operador de cada dispositivo. NULL = el Dueño
-- (opera sin verificar, como en PC-1). Un Cajero dado de baja vuelve a NULL.
ALTER TABLE dispositivo ADD COLUMN operador_usuario_id INTEGER REFERENCES usuario(id);
