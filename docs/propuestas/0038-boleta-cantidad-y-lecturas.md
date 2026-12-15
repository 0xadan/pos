# Propuesta 0038 — Boletas con IA: `cantidad` en el JSON y registro de lecturas

- Estado: aprobada y aplicada (2026-12-15, Dueño; maestro v3.10)
- Detectada en: T-PC5-09
- Sección del documento maestro: CU-03 (JSON de la lectura), 7.2 (modelo de datos) y RN-24

## Motivo
CU-03 no lista la cantidad entre los campos que lee la IA, pero `COMPRA_ITEM` la necesita. RN-24 pide límite y registro de las llamadas a la IA, y 7.2 no tiene tablas para eso.

## Texto propuesto
- CU-03: el JSON de cada línea incluye `cantidad` (texto literal, como el precio; el sistema lo convierte). Sin cantidad, la propuesta trae 1 y la línea queda dudosa.
- 7.2: sumar `LECTURA_BOLETA` (token, proveedor, usuario, dispositivo, sha256 de la imagen, función, modelo, fecha) y `LECTURA_BOLETA_RESULTADO` (código, líneas, descartadas), ambas de solo agregado, y el tope diario `boleta_lecturas_por_dia`.

## Impacto
- Ya implementado en T-PC5-09 (migración 0044, ADR 0057). Sin esta propuesta el maestro queda detrás del código en esos dos puntos.

## Alternativas
- No registrar lecturas: se descartó, RN-24 pide tope y rastro.
