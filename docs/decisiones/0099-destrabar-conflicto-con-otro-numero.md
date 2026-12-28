# 0099 — Destrabar un conflicto de número con el número que le dio ARCA

- Estado: aceptada (2026-12-23; el Dueño delegó las decisiones)
- Origen: lienzo «POS desde cero», lámina I-Conflicto-de-numero
- Requisitos: RN-10, RN-19, RN-21
- Amplía la sección 2 del ADR 0085 (que aceptaba `numero_arca` solo en una factura detenida)

`POST /api/fiscal/comprobantes/{id}/destrabar` con `numero_arca` acepta también una factura `PendienteCAE` trabada (o con más de 24 h) cuyo número guardado ARCA tiene con otros datos. Se consulta el número propio para confirmar el conflicto y después el que dio el Dueño; se adopta su CAE solo si coinciden tipo, monto, receptor (y factura asociada en una NC), la fecha no es anterior al comprobante y ningún otro comprobante del sistema usa el número.

Un número guardado no se reemplaza en la base: en una sola transacción se libera (`PendienteCAE → RechazadaARCA`), vuelve a `PendienteCAE` y se le guarda el número nuevo con su CAE. No hay estados ni transiciones nuevas. La auditoría `SERIE_DESTRABADA` guarda `numero`, `numero_anterior` y `recuperada`.

No se piden los 10 minutos de ADR 0039: no se vuelve a enviar nada, y el número propio ya es de otra cosa en ARCA.
