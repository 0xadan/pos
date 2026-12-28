-- 0108_facturas_cierre: la factura automática de los cobros recibidos se pide al Cierre Z (T-NUE-104, RN-23, ADR 0114).

-- Lo que Mercado Pago dice que se devolvió del cobro: solo puede crecer. Con algo devuelto no se factura solo.
ALTER TABLE cobro_recibido ADD COLUMN monto_devuelto_centavos INTEGER NOT NULL DEFAULT 0 CHECK (monto_devuelto_centavos >= 0);

CREATE TRIGGER cobro_recibido_devuelto_no_baja BEFORE UPDATE OF monto_devuelto_centavos ON cobro_recibido
WHEN NEW.monto_devuelto_centavos < OLD.monto_devuelto_centavos
BEGIN
	SELECT RAISE(ABORT, 'cobro_recibido: ese dato no cambia');
END;

-- Por qué un cobro quedó a revisar en vez de facturarse: la causa puede desaparecer después (el ticket se cancela, la
-- caja deja de esperar) y la lista tiene que seguir diciéndola. De solo agregado.
CREATE TABLE cobro_retencion (
	cobro_recibido_id INTEGER PRIMARY KEY REFERENCES cobro_recibido (id),
	motivo            TEXT    NOT NULL CHECK (motivo <> ''),
	created_at        TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
) STRICT;

CREATE TRIGGER cobro_retencion_sin_update BEFORE UPDATE ON cobro_retencion
BEGIN
	SELECT RAISE(ABORT, 'cobro_retencion es de solo agregado');
END;

CREATE TRIGGER cobro_retencion_sin_delete BEFORE DELETE ON cobro_retencion
BEGIN
	SELECT RAISE(ABORT, 'cobro_retencion es de solo agregado');
END;

CREATE TRIGGER cobro_retencion_sin_reemplazo BEFORE INSERT ON cobro_retencion
WHEN EXISTS (SELECT 1 FROM cobro_retencion WHERE cobro_recibido_id = NEW.cobro_recibido_id)
BEGIN
	SELECT RAISE(ABORT, 'cobro_retencion es de solo agregado');
END;
