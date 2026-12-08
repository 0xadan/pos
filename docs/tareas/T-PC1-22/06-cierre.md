# Cierre — T-PC1-22 Consultar ventas e informe básico

## Qué se hizo
- Informe de ventas (RF-64, CP-42) en `Alt+Z`: pestañas Día, Medio, Producto y Rubro con el mismo neto, y CSV de la pestaña visible (`;`, coma decimal, BOM, protección contra fórmulas).
- `Alt+T` con filtro por fechas y número de ticket (tope 200) y reimprimir cualquier venta confirmada (RF-47, RN-13): línea «REIMPRESIÓN», fecha original, auditoría `TICKET_REIMPRESO` sin PIN.
- Migración `0012_devolucion_items.sql` (`devolucion_item`, solo agregado): las devoluciones nuevas guardan sus líneas en la misma transacción.
- Ayuda `H` con `Alt+Z` habilitada; `config/atajos.json` ya coincidía con la sección 5.
- Descarga CSV en Tauri con `on_download` (solo del backend local).
- Documentación: ADR `docs/decisiones/0023-informe-ventas-reimpresion-devolucion-items.md`; propuestas `0014` (RN-13, aviso «reimprimilo desde Alt+T») y `0015` (7.2, `DEVOLUCION_ITEM`), listas para aplicar; índices y CHANGELOG.
- Revisión: rondas 1 y 2 aprobadas (datos, seguridad y caja). Se corrigieron el índice de ítems ajustados, el tope sin aviso y el foco de `P`.
- Verificación (05): `make test`, `make lint` y `make test-e2e` (122) en verde; guardarraíles y trazabilidad OK.

## Qué quedó fuera
- NC, factura y `wa.me` (PC-3); RF-48 (PC-5); RF-76 y resumen diario (PC-4); ganancia y margen; medios digitales (T-PC1-23).
- Devoluciones anteriores a 0012 no tienen detalle: van a «Devoluciones sin detalle» (ADR 0023, limitación con señas viejas).
- Supuesto a revisar en PC-2: reintegro de una devolución sin pagos cuenta como Fiado.
- Plan B de descarga (guardar en `<POS_DIR_DATOS>/exportaciones`) solo si falla la prueba en Mint.

## Entrada de CHANGELOG
```markdown
- T-PC1-22: ya tenés el **informe de ventas** (`Alt+Z`), podés **consultar cualquier venta** (`Alt+T`) y reimprimirla, todo sin internet y sin PIN.
```
(Entrada completa en `CHANGELOG.md`, sección «Sin publicar».)

## Mensaje de commit propuesto
```text
T-PC1-22: informe de ventas, consulta y reimpresión desde Alt+T

Co-Authored-By: Claude Sonnet 5.5 <noreply@anthropic.com>
```

## Pasos [Persona]
1. `make dev`, abrir `http://127.0.0.1:5173/`: hacer tres ventas (mixta, fiada, con descuento), una seña y una devolución parcial.
2. `Alt+Z`: los totales de Día, Medio, Producto y Rubro tienen que coincidir con las ventas menos devoluciones.
3. Descargar el CSV de cada pestaña y abrirlo en LibreOffice: mismos totales que la pantalla. **Dentro de la ventana Tauri en Mint** (`on_download`).
4. `Alt+T`: buscar un ticket viejo y reimprimirlo con `P`: aparece «REIMPRESIÓN». Con la impresora apagada, aviso «reimprimilo desde Alt+T» y la venta sin cambios.
5. Filtro «Desde/Hasta» (`type=date`) en la pantalla táctil de Mint (WebKitGTK).
6. Cortar la red y repetir el paso 2 (sin errores). Con un modal abierto, pasar el lector: lectura ignorada con sonido de error.
7. Si el Dueño aprueba las propuestas 0014 y 0015: `POS_DOC_APROBADO=1 git commit -m "Docs: aplica propuesta 0014"` y lo mismo con 0015, en commits aparte.

## Aprobación
- Dueño aprobó: sí (2026-12-07) · Commit: `T-PC1-22: informe de ventas, consulta y reimpresión desde Alt+T`
