# Propuesta 0042 — Listas de corredores con IA: CU-03 sin `cantidad`, paso 5 que no corre para listas y tablas de soporte

- Estado: aprobada y aplicada (2026-12-16, Dueño; maestro v3.13)
- Detectada en: T-PC6-01 (ADR 0067)
- Sección del documento maestro: CU-03 (JSON de la lectura y paso 5), 7.2 (modelo de datos) y RN-24 (tope de lecturas)

## Motivo
RF-17 pide que la IA lea listas de corredores (PDF o foto) y compare proveedores. CU-03 describe la lectura de boletas, con `cantidad` en el JSON y con el paso 5, que actualiza costos, precios y etiquetas. Aplicar ese paso a una lista rompe RN-17: una cotización de corredor no es un costo real de compra. Además, 7.2 no tiene tablas para las lecturas de listas, el historial de cargas ni la idempotencia, y RN-24 no fija tope propio para las listas.

## Texto propuesto
- CU-03, JSON de cada línea de una lista de corredor: **sin `cantidad`**. La lista es una cotización por presentación (pack), no una compra. La línea trae `descripción`, `código`, `precio` (texto literal), `pack` (texto literal) y `confianza`.
- CU-03, paso 5 (actualizar costos, precios y etiquetas): **no corre para listas de corredores** (RN-17). Lo que se confirma queda como cotización por proveedor y vigencia; no cambia `costo_centavos`, precios de venta ni etiquetas, ni se escribe en el historial de costos ni en `LOG_AUDITORIA`. Para cambiar un costo real, la compra o la boleta siguen su camino.
- 7.2, sumar tres tablas de solo agregado:
  - `LECTURA_LISTA` (token, proveedor, usuario, dispositivo, sha256 del archivo, tipo MIME, modelo, fecha y hora), que registra cada llamada a la IA por lista.
  - `LECTURA_LISTA_RESULTADO` (código, líneas, descartadas), uno por lectura, también cuando la IA falla.
  - `LISTA_PROVEEDOR_CARGA` (token, `clave_solicitud` única, hash de la solicitud, proveedor, usuario, dispositivo, `vigencia_desde`, cantidad de ítems), que guarda cada lista confirmada. Las cotizaciones de cada carga van a `LISTA_PROVEEDOR_ITEM` (ya en 7.2, con `carga_id` y `created_at`).
- RN-24, tope propio para listas: `lista_lecturas_por_dia` (30 por defecto, de 1 a 500, en `config/ia.json`), contado por día local, independiente de `boleta_lecturas_por_dia`. Las lecturas que fallan cuentan para el tope.

## Impacto
- Ya implementado en T-PC6-01 (migración 0049, `0049_listas_proveedores`; ADR 0067). Sin esta propuesta el maestro queda detrás del código en esos puntos.
- Sin el paso 5 explícito, un lector podría entender que una lista de corredor actualiza costos, lo que contradice RN-17.
- Mismo camino que las propuestas 0036 y 0038: las tablas viven en el ADR hasta que el Dueño apruebe esta propuesta.

## Alternativas
- Dejar CU-03 tal cual y tratar las listas como boletas: se descartó porque la boleta es una compra y la lista es una cotización; mezclarlas viola RN-17.
- Guardar las cotizaciones en `PRODUCTO.costo_centavos` con una marca de «estimado»: se descartó porque RN-17 pide no mezclar cotización con costo real y el historial de costos no tiene vigencia.
- No registrar las lecturas de listas: se descartó, RN-24 pide tope y rastro.
