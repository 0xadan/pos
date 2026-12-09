-- 0016_cobros_recibidos: cobros recibidos sin venta en cuentas MP (T-PC2-09, RF-80, RN-23, 7.2, 7.4).
-- cobro_recibido es de solo agregado: cambia de estado (y puede vincular pago_id una vez), nunca se borra.
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

CREATE TABLE cobro_recibido (
	id              INTEGER PRIMARY KEY CHECK (id > 0),
	cuenta_cobro_id INTEGER NOT NULL REFERENCES cuenta_cobro (id),
	id_externo      TEXT    NOT NULL UNIQUE,
	monto_centavos  INTEGER NOT NULL CHECK (monto_centavos > 0),
	fecha_pago      TEXT    NOT NULL CHECK (fecha_pago GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	tipo            TEXT    NOT NULL CHECK (tipo IN ('TRANSFERENCIA_CVU', 'ENVIO_MP', 'OTRO_INGRESO')),
	estado          TEXT    NOT NULL CHECK (estado IN ('Recibido', 'ARevisar', 'AFacturar', 'NoEsVenta')),
	pago_id         INTEGER REFERENCES pago (id),
	e2e_fin         TEXT,
	created_at      TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
) STRICT;

CREATE UNIQUE INDEX cobro_recibido_pago ON cobro_recibido (pago_id) WHERE pago_id IS NOT NULL;
CREATE INDEX cobro_recibido_cuenta_fecha ON cobro_recibido (cuenta_cobro_id, fecha_pago DESC, id DESC);

CREATE TRIGGER cobro_recibido_sin_delete BEFORE DELETE ON cobro_recibido
BEGIN
	SELECT RAISE(ABORT, 'cobro_recibido es de solo agregado');
END;

CREATE TRIGGER cobro_recibido_sin_reemplazo BEFORE INSERT ON cobro_recibido
WHEN EXISTS (SELECT 1 FROM cobro_recibido WHERE id = NEW.id
	OR id_externo = NEW.id_externo
	OR (NEW.pago_id IS NOT NULL AND pago_id = NEW.pago_id))
BEGIN
	SELECT RAISE(ABORT, 'cobro_recibido es de solo agregado');
END;

CREATE TRIGGER cobro_recibido_inmutable BEFORE UPDATE ON cobro_recibido
WHEN NEW.id IS NOT OLD.id
  OR NEW.cuenta_cobro_id IS NOT OLD.cuenta_cobro_id
  OR NEW.id_externo IS NOT OLD.id_externo
  OR NEW.monto_centavos IS NOT OLD.monto_centavos
  OR NEW.fecha_pago IS NOT OLD.fecha_pago
  OR NEW.tipo IS NOT OLD.tipo
  OR NEW.e2e_fin IS NOT OLD.e2e_fin
  OR NEW.created_at IS NOT OLD.created_at
  OR (OLD.pago_id IS NOT NULL AND NEW.pago_id IS NOT OLD.pago_id)
  OR (NEW.pago_id IS NOT NULL AND NEW.pago_id IS NOT OLD.pago_id
      AND EXISTS (SELECT 1 FROM cobro_recibido WHERE pago_id = NEW.pago_id AND id <> OLD.id))
BEGIN
	SELECT RAISE(ABORT, 'cobro_recibido: ese dato no cambia');
END;

CREATE TRIGGER cobro_recibido_transicion BEFORE UPDATE OF estado ON cobro_recibido
WHEN NEW.estado IS NOT OLD.estado AND NOT (
	(OLD.estado = 'Recibido' AND NEW.estado IN ('ARevisar', 'AFacturar', 'NoEsVenta'))
	OR (OLD.estado = 'ARevisar' AND NEW.estado IN ('AFacturar', 'NoEsVenta'))
	OR (OLD.estado = 'NoEsVenta' AND NEW.estado = 'ARevisar'))
BEGIN
	SELECT RAISE(ABORT, 'cobro_recibido: transición no permitida');
END;

-- Estado de la última consulta por cuenta (persiste al reiniciar y sin conexión).
CREATE TABLE cobro_recibido_consulta (
	cuenta_cobro_id    INTEGER PRIMARY KEY REFERENCES cuenta_cobro (id),
	ultima_consulta_en TEXT    CHECK (ultima_consulta_en GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	ultimo_intento_en  TEXT    NOT NULL CHECK (ultimo_intento_en GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	estado_consulta    TEXT    NOT NULL CHECK (estado_consulta IN ('OK', 'SIN_CONEXION', 'TOKEN_RECHAZADO'))
) STRICT;

-- Flags de monitoreo y sonido para cobros recibidos en cuenta_cobro.
ALTER TABLE cuenta_cobro ADD COLUMN ver_cobros INTEGER NOT NULL DEFAULT 0 CHECK (ver_cobros IN (0, 1));
ALTER TABLE cuenta_cobro ADD COLUMN sonido_cobros INTEGER NOT NULL DEFAULT 1 CHECK (sonido_cobros IN (0, 1));

-- Índice para excluir pagos de órdenes QR de caja sin barrer toda la tabla.
CREATE INDEX IF NOT EXISTS intento_cobro_order ON intento_cobro (mp_order_id) WHERE mp_order_id IS NOT NULL;
