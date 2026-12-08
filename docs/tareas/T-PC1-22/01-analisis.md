# Análisis — T-PC1-22 Consultar ventas e informe básico

*Acepta:* CP-42. Marcas: ninguna.

## En alcance
- RF-64: ventas por día, medio, producto y rubro, con CSV.
- `Alt+T`: buscar y reimprimir cualquier venta (devolver ya está; NC es PC-3).
- `Alt+Z`: solo el informe de RF-64.
- RF-47 / RN-13 / 11.1: reimpresión con «REIMPRESIÓN», fecha original, ventana de 120 s.
- RN-08: ajuste total prorrateado en producto y rubro. RF-35: señas y envases fuera del informe.
- RN-21: `TICKET_REIMPRESO` auditado, sin PIN. RN-15/RNF-16 en ambos modales.
- Escenarios @PC-1: HU-19 "Informe del día coincide con las ventas"; HU-17 "Seña y envase no son ventas" (parte informe).

## Reglas
Centavos y prorrateo en `shared/dinero`; todo por API; offline; solo agregado; día = America/Argentina/Buenos_Aires;
reimpresión por outbox idempotente; `FakeImpresora`; ayuda `H`, `CHANGELOG`, `make test-e2e`.

## Ya existe
`GET /api/ventas`, `GET /api/ventas/{id}`, devoluciones; `ModalConsultarVentas.svelte` (sin reimpresión);
`ReimprimirUltimo`; `ProrratearItemsVenta`; atajos `consultar_ventas` y `reportes` (`Alt+Z` deshabilitada,
`mapa.test.ts` lo espera); CSV de referencia en `catalogo/adaptadores/http/importador.go`.

## Fuera de alcance
NC/factura/wa.me (PC-3), RF-48 (PC-5), RF-76 y resumen diario (PC-4), ganancia y margen, medios digitales (T-PC1-23).

## Preguntas al Dueño (propuesta por defecto)
1. Devolución de venta anterior: resta el día de la devolución.
2. Total por medio: solo ventas (sin `Alt+W`; señas y envases restados en renglón aparte); fiado es un medio.
3. Período: desde/hasta, por defecto hoy, día calendario.
4. `Alt+Z`: pestañas Día, Medio, Producto, Rubro; CSV de la pestaña visible.
5. CSV: `;`, coma decimal, UTF-8 con BOM.
6. `Alt+T`: filtro por fecha (por defecto hoy) y número de ticket.
7. Reimprimir: botón y `P` con foco en la lista, cualquier venta listada.
8. Aviso de falla de una venta vieja: "…reimprimilo desde Alt+T" (requiere propuesta sobre RN-13).

## Supuestos
Sin PIN para informes; funciona sin turno abierto; Producto/Rubro netos; "Sin rubro"; canceladas y en espera no cuentan.

## Riesgos
- `devolucion` guarda solo el monto: para restar por producto en su día hacen falta líneas por devolución (migración).
- Producto y rubro deben cuadrar con Día. La descarga CSV en Tauri hay que verificarla.

## Respuesta del Dueño (2026-12-07)
"sí": se aceptan las 8 propuestas por defecto (incluye el cambio de aviso en RN-13, vía docs/propuestas/).
