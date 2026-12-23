# 0085 — Transferencias hechas antes de anotar el pago y pendientes de la auditoría

- Estado: aceptada (2026-12-23; el Dueño delegó las decisiones)
- Origen: propuesta 0072 y los límites de los ADR 0083 y 0084
- Requisitos: RN-03, RN-04, RN-19, RN-21, RN-23.3, RF-25, RF-32, RF-74, RF-92

## 1. La transferencia pudo hacerse mucho antes
La ventana de RN-03 no cambia: solo dentro de ella un pago se une solo a un cobro recibido. Si el pago confirmado a mano quedó sin unir, se buscan cobros de la misma cuenta y el mismo monto exacto de los **7 días** anteriores, y su factura espera en `transferencia_a_elegir` (ADR 0084, sección 5):
- **Cobro de cuenta (`Alt+W`)**: alcanza con que haya uno, facturado o no. Es el caso común (el cliente transfiere y avisa más tarde).
- **Venta**: solo si ese cobro ya se facturó, tiene «Facturar» pedido o su factura automática está en la cola. Si no, cada monto repetido frenaría la factura de una venta común.
- Se elige en la misma pantalla y con la misma API de las transferencias iguales. El pago se suelta solo si el último candidato se une a otro pago o se marca «No es venta».
- **Al revés** (la PC estuvo apagada y la transferencia aparece después de anotar el pago): el cobro queda `ARevisar` y no se factura solo.

**Límites:** más de 7 días antes no se pregunta. Una venta con un cobro igual sin facturar no espera: si después alguien toca «Facturar» en ese cobro, salen dos facturas; esa pantalla pregunta antes de facturar.

## 2. Una factura detenida que ya estaba en ARCA
Completa el ADR 0083. «Destrabar» acepta `numero_arca`, solo para una detenida. Se consulta `FECompConsultar` con ese número en la serie del comprobante y se adopta el CAE si coinciden tipo, monto, receptor (y factura asociada en una NC), la fecha no es anterior al comprobante y ningún otro comprobante del sistema usa el número. No es un estado nuevo: es `PendienteCAE → FacturadaCAE` recuperado con la consulta (7.4). PIN y auditoría `SERIE_DESTRABADA` con `recuperada: true`. Sin `numero_arca`, igual que antes.

- Errores (409): `no_detenida`, `numero_usado`, `numero_no_esta`, `otra_factura`, `serie_ocupada`, `consulta_fallida`, `consulta_ambigua`.
- **Límite:** dos facturas iguales del mismo día a Consumidor Final no se distinguen; el número lo elige el Dueño.

## 3. Aviso mensual de la restauración de prueba
`POST /api/backups/prueba-restauracion` `{pin}` → 204: el Dueño declara que probó restaurar en otra PC y el aviso se apaga 30 días. El sistema no lo comprueba. Se audita `CONFIGURACION_CAMBIADA`. Una restauración en esta PC se sigue anotando sola.

## 4. El Cajero no ve cómo pasa los precios un proveedor
`GET /api/proveedores` no le manda `costo_sin_impuestos`, `iva_pb`, `otros_impuestos_pb` ni `pedido_minimo_centavos`: la clave no viene (el pedido mínimo viene `null`).
