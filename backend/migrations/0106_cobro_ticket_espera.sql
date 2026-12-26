-- 0106_cobro_ticket_espera: cobros recibidos que no se facturan solos porque coinciden con un ticket sin cobrar
-- (T-NUE-103, RN-23, RF-80, ADR 0113). De solo agregado: es lo que explica por qué el cobro quedó a revisar.

CREATE TABLE cobro_ticket_espera (
	cobro_recibido_id INTEGER NOT NULL REFERENCES cobro_recibido (id),
	venta_id          INTEGER NOT NULL REFERENCES venta (id),
	created_at        TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	PRIMARY KEY (cobro_recibido_id, venta_id)
) STRICT, WITHOUT ROWID;

CREATE TRIGGER cobro_ticket_espera_sin_update BEFORE UPDATE ON cobro_ticket_espera
BEGIN
	SELECT RAISE(ABORT, 'cobro_ticket_espera es de solo agregado');
END;

CREATE TRIGGER cobro_ticket_espera_sin_delete BEFORE DELETE ON cobro_ticket_espera
BEGIN
	SELECT RAISE(ABORT, 'cobro_ticket_espera es de solo agregado');
END;

CREATE TRIGGER cobro_ticket_espera_sin_reemplazo BEFORE INSERT ON cobro_ticket_espera
WHEN EXISTS (SELECT 1 FROM cobro_ticket_espera WHERE cobro_recibido_id = NEW.cobro_recibido_id AND venta_id = NEW.venta_id)
BEGIN
	SELECT RAISE(ABORT, 'cobro_ticket_espera es de solo agregado');
END;
