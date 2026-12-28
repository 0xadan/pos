-- 0115_correccion_deuda_inicial: corrección de la deuda inicial de un cliente (T-NUE-122, RF-21, RN-01, RN-21, ADR 0120).
-- Cada fila acompaña al AJUSTE que lleva la diferencia. Solo agregado: no se toca ninguna fila existente.
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

CREATE TABLE correccion_deuda_inicial (
	movimiento_id      INTEGER PRIMARY KEY REFERENCES movimiento_cc (id),
	cliente_id         INTEGER NOT NULL REFERENCES cliente (id),
	anterior_centavos  INTEGER NOT NULL CHECK (anterior_centavos BETWEEN 0 AND 10000000000),
	nueva_centavos     INTEGER NOT NULL CHECK (nueva_centavos BETWEEN 0 AND 10000000000 AND nueva_centavos <> anterior_centavos),
	motivo             TEXT    NOT NULL CHECK (length(motivo) BETWEEN 1 AND 120),
	clave_solicitud    TEXT    NOT NULL UNIQUE CHECK (length(clave_solicitud) BETWEEN 1 AND 100),
	usuario_id         INTEGER NOT NULL REFERENCES usuario (id),
	autorizado_por     INTEGER NOT NULL REFERENCES usuario (id),
	created_at         TEXT    NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
) STRICT;
CREATE INDEX correccion_deuda_inicial_cliente ON correccion_deuda_inicial (cliente_id);

CREATE TRIGGER correccion_deuda_inicial_alta BEFORE INSERT ON correccion_deuda_inicial
BEGIN
	SELECT RAISE(ABORT, 'correccion_deuda_inicial es de solo agregado')
	WHERE EXISTS (SELECT 1 FROM correccion_deuda_inicial WHERE movimiento_id = NEW.movimiento_id OR clave_solicitud = NEW.clave_solicitud);
	SELECT RAISE(ABORT, 'correccion_deuda_inicial: tiene que ser un AJUSTE del cliente, sin venta, por la diferencia')
	WHERE NOT EXISTS (
		SELECT 1 FROM movimiento_cc m WHERE m.id = NEW.movimiento_id AND m.cliente_id = NEW.cliente_id AND m.tipo = 'AJUSTE'
			AND m.venta_id IS NULL AND m.monto_centavos = NEW.nueva_centavos - NEW.anterior_centavos);
	SELECT RAISE(ABORT, 'correccion_deuda_inicial: la anterior no es la deuda inicial vigente')
	WHERE NEW.anterior_centavos <>
		COALESCE((SELECT SUM(monto_centavos) FROM movimiento_cc WHERE cliente_id = NEW.cliente_id AND tipo = 'SALDO_INICIAL'), 0)
		+ COALESCE((SELECT SUM(nueva_centavos - anterior_centavos) FROM correccion_deuda_inicial WHERE cliente_id = NEW.cliente_id), 0);
END;

CREATE TRIGGER correccion_deuda_inicial_sin_update BEFORE UPDATE ON correccion_deuda_inicial
BEGIN
	SELECT RAISE(ABORT, 'correccion_deuda_inicial es de solo agregado');
END;

CREATE TRIGGER correccion_deuda_inicial_sin_delete BEFORE DELETE ON correccion_deuda_inicial
BEGIN
	SELECT RAISE(ABORT, 'correccion_deuda_inicial es de solo agregado');
END;
