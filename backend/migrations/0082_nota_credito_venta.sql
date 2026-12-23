-- 0082_nota_credito_venta: Nota de Crédito de una venta sin devolución (T-NUE-40, RF-38, ADR 0093). Registro de solo
-- agregado: qué factura se corrigió, por cuánto, por qué y con qué clave de envío. El saldo de la factura lo cuidan los
-- triggers de comprobante_fiscal (0025, 0026, 0031). No devuelve plata: no hay PAGO ni movimiento.

CREATE TABLE nota_credito_venta (
	id              INTEGER PRIMARY KEY CHECK (id > 0),
	venta_id        INTEGER NOT NULL REFERENCES venta (id),
	-- La factura (tipo 11) que corrige la NC.
	comprobante_id  INTEGER NOT NULL REFERENCES comprobante_fiscal (id),
	nota_credito_id INTEGER NOT NULL UNIQUE REFERENCES comprobante_fiscal (id),
	monto_centavos  INTEGER NOT NULL CHECK (monto_centavos > 0),
	-- 1 = se pidió «todo lo que queda».
	total           INTEGER NOT NULL CHECK (total IN (0, 1)),
	motivo          TEXT    NOT NULL CHECK (length(motivo) BETWEEN 1 AND 500),
	clave_solicitud TEXT    NOT NULL UNIQUE CHECK (length(clave_solicitud) BETWEEN 1 AND 100),
	usuario_id      INTEGER NOT NULL REFERENCES usuario (id),
	autorizado_por  INTEGER NOT NULL REFERENCES usuario (id),
	created_at      TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
) STRICT;

CREATE INDEX nota_credito_venta_comprobante ON nota_credito_venta (comprobante_id);

CREATE TRIGGER nota_credito_venta_alta BEFORE INSERT ON nota_credito_venta
WHEN EXISTS (SELECT 1 FROM nota_credito_venta WHERE id = NEW.id OR nota_credito_id = NEW.nota_credito_id OR clave_solicitud = NEW.clave_solicitud)
BEGIN
	SELECT RAISE(ABORT, 'nota_credito_venta es de solo agregado');
END;

CREATE TRIGGER nota_credito_venta_sin_update BEFORE UPDATE ON nota_credito_venta
BEGIN
	SELECT RAISE(ABORT, 'nota_credito_venta es de solo agregado');
END;

CREATE TRIGGER nota_credito_venta_sin_delete BEFORE DELETE ON nota_credito_venta
BEGIN
	SELECT RAISE(ABORT, 'nota_credito_venta es de solo agregado');
END;
