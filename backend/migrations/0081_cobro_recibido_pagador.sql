-- RF-80, ADR 0100: nombre corto de quien pagó («Juan P.») y medio (QR o Point) de un cobro recibido, solo si Mercado Pago
-- los informa. Se guardan al insertar y no cambian.
ALTER TABLE cobro_recibido ADD COLUMN nombre_pagador TEXT CHECK (nombre_pagador IS NULL OR length(nombre_pagador) BETWEEN 1 AND 60);
ALTER TABLE cobro_recibido ADD COLUMN medio TEXT CHECK (medio IS NULL OR medio IN ('qr', 'point'));

CREATE TRIGGER cobro_recibido_pagador_inmutable BEFORE UPDATE OF nombre_pagador, medio ON cobro_recibido
BEGIN
	SELECT RAISE(ABORT, 'cobro_recibido: ese dato no cambia');
END;

-- «Quién lo marcó» se lee de la auditoría por entidad.
CREATE INDEX log_auditoria_entidad ON log_auditoria (entidad, entidad_id);
