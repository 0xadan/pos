# Propuesta 0117 — Lo facturado fuera del sistema cuenta para el tope del Monotributo

- Estado: aprobada por el Dueño (2026-12-24); pendiente de aplicar al maestro
- Detectada en: T-NUE-102
- Sección del documento maestro: RF-11, RN-02
- Decisión técnica: ADR 0112

## Motivo
El tope sumaba solo comprobantes propios y el Dueño facturaba en la web de ARCA: el número quedaba corto.

## Cambio en RN-02
**Texto actual (primera oración):** «**RN-02 (Tope anual de Monotributo):** El facturado de cada CUIT se calcula sumando sus comprobantes (Facturas − NC) de los últimos 12 meses.»

**Texto nuevo:** «**RN-02 (Tope anual de Monotributo):** El facturado de cada CUIT se calcula sumando sus comprobantes (Facturas − NC) de los últimos 12 meses, más lo que el Dueño cargue como facturado fuera del sistema: un total por CUIT y mes, que suma mientras algún día de ese mes esté dentro de esos 12 meses. Cargarlo, cambiarlo y borrarlo pide PIN y queda auditado. La pantalla muestra el total y cuánto es de acá y cuánto de afuera.»

El resto de RN-02 queda igual («El facturado oficial suma facturas con CAE…» se refiere a la parte del sistema).

## Impacto
- Requisitos: RF-11, RN-02, RN-21 (queda dentro de «Cambio de configuración»).
- Código: hecho (backend); falta la pantalla.

## Alternativas
- Un solo número «ya facturado» por CUIT: no sale solo de la ventana.
