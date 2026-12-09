-- 0014_cuentas_cobro_mp: conexión de cuentas de cobro con Mercado Pago (T-PC2-02).
-- RF-07, RN-16. Sin columnas nuevas: usa las de CUENTA_COBRO (0013).
-- Una vez aplicada, esta migración NO se edita: los cambios van en una nueva.

CREATE UNIQUE INDEX cuenta_cobro_mp_user_activo ON cuenta_cobro (mp_user_id)
	WHERE activo = 1 AND tipo = 'MP';

CREATE TRIGGER cuenta_cobro_mp_datos_insert BEFORE INSERT ON cuenta_cobro
WHEN (NEW.tipo = 'MP' AND (COALESCE(NEW.token_cifrado, '') = '' OR COALESCE(NEW.mp_user_id, '') = ''))
  OR (NEW.mp_external_pos_id IS NOT NULL AND NEW.mp_store_id IS NULL)
BEGIN
	SELECT RAISE(ABORT, 'cuenta_cobro: datos de Mercado Pago incompletos');
END;

-- Sin esto, OR REPLACE borraría la otra cuenta al chocar con el índice único.
CREATE TRIGGER cuenta_cobro_mp_repetida_insert BEFORE INSERT ON cuenta_cobro
WHEN NEW.tipo = 'MP' AND NEW.activo = 1
  AND EXISTS (SELECT 1 FROM cuenta_cobro WHERE mp_user_id = NEW.mp_user_id AND tipo = 'MP' AND activo = 1)
BEGIN
	SELECT RAISE(ABORT, 'cuenta_cobro: mp_user_id activo repetido');
END;

CREATE TRIGGER cuenta_cobro_mp_datos_update BEFORE UPDATE ON cuenta_cobro
WHEN (NEW.tipo = 'MP' AND (COALESCE(NEW.token_cifrado, '') = '' OR COALESCE(NEW.mp_user_id, '') = ''))
  OR (NEW.mp_external_pos_id IS NOT NULL AND NEW.mp_store_id IS NULL)
BEGIN
	SELECT RAISE(ABORT, 'cuenta_cobro: datos de Mercado Pago incompletos');
END;

-- Sin esto, OR REPLACE borraría la otra cuenta al chocar con el índice único.
CREATE TRIGGER cuenta_cobro_mp_repetida_update BEFORE UPDATE ON cuenta_cobro
WHEN NEW.tipo = 'MP' AND NEW.activo = 1
  AND EXISTS (SELECT 1 FROM cuenta_cobro WHERE mp_user_id = NEW.mp_user_id AND tipo = 'MP' AND activo = 1 AND id <> OLD.id)
BEGIN
	SELECT RAISE(ABORT, 'cuenta_cobro: mp_user_id activo repetido');
END;
