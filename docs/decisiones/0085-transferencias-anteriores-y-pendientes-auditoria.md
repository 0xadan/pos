# 0085 — Transferencias hechas antes de anotar el pago y pendientes de la auditoría

- Estado: aceptada (2026-12-23; el Dueño delegó las decisiones)
- Origen: propuesta 0072 y los límites de los ADR 0083 y 0084
- Requisitos: RN-03, RN-04, RN-19, RN-21, RN-23.3, RF-25, RF-32, RF-74, RF-92

## 1. La transferencia pudo hacerse mucho antes
La ventana de RN-03 no cambia: solo dentro de ella un pago se une solo a un cobro recibido.
- **Cobro de cuenta (`Alt+W`)**: si no se unió, se buscan cobros de la misma cuenta y el mismo monto exacto de los **7 días** anteriores, facturados o no. Con uno alcanza para que su factura espere en `transferencia_a_elegir` (ADR 0084, sección 5). Es el caso común: el cliente transfiere y avisa más tarde.
- **Venta**: sigue la regla del ADR 0084, dentro de la ventana de RN-03. Con 7 días y la facturación automática prendida, casi todo monto repetido frenaría la factura y la devolución de una venta común.
- Se elige con la misma API de las transferencias iguales. El pago se suelta solo si el candidato se une a otro pago, se marca «No es venta» o su factura ya no va a salir; se revisa en cada consulta a Mercado Pago.
- **Al revés** (la PC estuvo apagada y la transferencia aparece después de anotar el pago): el cobro queda `ARevisar` con el motivo `pago_anotado` y no se factura solo. «Facturar» a mano da 409 `pago_anotado` hasta que se manda `confirmar: true`; la auditoría guarda `pago_anotado`.

**Límite:** en una venta, si el cliente transfirió fuera de la ventana de RN-03 (minutos antes de cobrar) y ese cobro ya se facturó solo, salen dos facturas. Lo mismo en un cobro de cuenta con más de 7 días. Se corrige con la nota de crédito del cobro.

## 2. Una factura detenida que ya estaba en ARCA
Completa el ADR 0083. «Destrabar» acepta `numero_arca`, solo para una detenida. Se consulta `FECompConsultar` con ese número en la serie del comprobante y se adopta el CAE si coinciden tipo, monto, receptor (y factura asociada en una NC), la fecha no es anterior al comprobante y ningún otro comprobante del sistema usa el número. No es un estado nuevo: es `PendienteCAE → FacturadaCAE` recuperado con la consulta (7.4). PIN y auditoría `SERIE_DESTRABADA` con `recuperada: true`. Sin `numero_arca`, igual que antes.

- Errores (409): `no_detenida`, `numero_usado`, `numero_no_esta`, `otra_factura`, `serie_ocupada`, `consulta_fallida`, `consulta_ambigua`.
- **Límite:** dos facturas iguales del mismo día a Consumidor Final no se distinguen; el número lo elige el Dueño.

## 3. Aviso mensual de la restauración de prueba
`POST /api/backups/prueba-restauracion` `{pin}` → 204: el Dueño declara que probó restaurar en otra PC y el aviso se apaga 30 días. El sistema no lo comprueba. Se audita `CONFIGURACION_CAMBIADA`. Una restauración en esta PC se sigue anotando sola.

## 4. El Cajero no ve cómo pasa los precios un proveedor
`GET /api/proveedores` no le manda `costo_sin_impuestos`, `iva_pb`, `otros_impuestos_pb` ni `pedido_minimo_centavos`: la clave no viene (el pedido mínimo viene `null`).
