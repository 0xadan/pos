# Propuesta 0019 — El visor no muestra el QR: el QR está impreso en la caja (CP-16, RF-52)

- Estado: propuesta (pendiente de aprobación del Dueño)
- Detectada en: T-PC2-03 (cierre, F6)
- Sección del documento maestro: CP-16, RF-52 y la tabla de pantallas (línea 1812)

## Motivo
La propuesta 0018 cambió el QR a estático: el QR está impreso en la caja y el visor solo muestra el total y «Escaneá el QR de la caja». Ya quedaron alineados RF-08, CU-01, 7.3, 7.4 y HU-13 (`@PC-5`), pero CP-16, RF-52 y la tabla de pantallas siguen hablando de un QR a pantalla completa en `/visor-cliente`. Un CP que pida QR en el visor contradice el Gherkin de HU-13.

## Texto actual
> CP-16: «Ítems en vivo y QR a pantalla completa.»
>
> RF-52: «Segunda pantalla `/visor-cliente` (ítems, total, QR) por WebSocket, solo lectura.»
>
> Tabla de pantallas: «Visor cliente (`/visor-cliente`) | Ítems, total, QR | PC-5»

## Texto propuesto
> CP-16: «Ítems en vivo, total y «Escaneá el QR de la caja» al cobrar con QR.»
>
> RF-52: «Segunda pantalla `/visor-cliente` (ítems, total y el aviso «Escaneá el QR de la caja» al cobrar con QR) por WebSocket, solo lectura.»
>
> Tabla de pantallas: «Visor cliente (`/visor-cliente`) | Ítems, total, aviso de QR | PC-5»

## Impacto
- Requisitos / CP: CP-16 y RF-52. HU-13 (`@PC-5`) ya tiene el texto propuesto. RF-55 («QR en visor») se refiere al QR del comprobante y no cambia.
- Tareas del plan: visor de PC-5. No hay código del visor todavía, así que no hay nada que rehacer.
- Código ya hecho: ninguno del visor. El QR de la caja ya se maneja en `EsperaQR` (T-PC2-03), sin visor.

## Alternativas
- Dejar CP-16 como está y que el visor muestre un QR dinámico: contradice la propuesta 0018 y el ADR 0030 (QR estático impreso).
- Mostrar el QR de la caja en el visor (la imagen que trae MP): obliga a guardar y dibujar la imagen dos veces, y el local ya la tiene impresa.
