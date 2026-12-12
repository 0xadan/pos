# Cierre — T-PC4-01 Etiquetas de balanza y exportación de PLU

## Qué se hizo
- **Lectura de etiquetas de balanza en la caja** (RF-03, HU-02 `@PC-4`): EAN-13 con prefijo de `balanza_ean` → pesable con el importe o el peso de la etiqueta; cantidad derivada al gramo (RN-06); dígito verificador obligatorio; sin precio o sin PLU cargado, aviso. Un EAN exacto en `CODIGO_BARRA` gana al prefijo (decisión del Dueño, ver propuesta 0035).
- **Exportación de PLU** (10.4): archivo completo `generico-1` (CSV `;`, UTF-8 sin BOM, CRLF) por outbox ante cambios de PLU, nombre, precio por kg o estado de un pesable; aumento masivo en un solo evento; botón «Exportar a la balanza» en Productos; escritura atómica.
- **Configuración → Balanza**: carpeta del archivo en `config/balanza.json` (`archivo_plu`, `formato_plu`); cambiar la ruta pide PIN; ruta limpia `.csv`/`.txt`, fuera de secretos, config y base.
- **Ticket**: pesables con nombre y peso en `text-3xl` (pedido del Dueño, ADR 0028).
- **Correcciones de la revisión (ronda 1)**: B1 (prueba de formatos no por defecto), I1 (ruta segura), I2 (exportación al arrancar y al cambiar la ruta), I3 (outbox sin tope), I4 (bordes PLU 100 y 399), I5 (texto de Balanza).
- **Guardarraíles**: los 9 ERROR de «carpetas temporales» quedaron corregidos (rutas de prueba en `/mnt/balanza`). Corrida: 0 errores, 5 avisos.
- **Docs de F6**: `CHANGELOG.md` (entrada en Sin publicar), `docs/decisiones/0050-balanza-etiquetas-plu.md`, `docs/propuestas/0035-rn20-codigo-exacto-gana.md` (con fila en el índice de `docs/propuestas/README.md`), línea de Balanza en `CLAUDE.md` (y `AGENTS.md` regenerado), skill `teclado-lector` alineada con la nueva regla de RN-20 (`python3 scripts/agentes/generar.py` corrido).
- **Atajos**: `config/atajos.json` y la ayuda `H` (`frontend/src/components/ModalAyuda.svelte`) no cambian: no hay teclas nuevas. Confirmado con `git diff`.
- `docs/analisis-funcional.md`: **no se tocó**.

## Evidencia
| Comando | Resultado |
| :--- | :--- |
| `make test` | ✅ verde (F5) |
| `make lint` | ✅ verde (F5) |
| `make test-e2e SPEC="e2e/caja-balanza.spec.ts e2e/productos-balanza.spec.ts"` | ✅ 3 passed (`@PC-4` HU-02, exportación PLU, PIN) |
| `make test-e2e SPEC=e2e/caja-pesables.spec.ts` | ✅ 5 passed en aislado |
| `make test-e2e` completo | ❌ en F5: `caja-pesables.spec.ts:540` (flake bajo carga). **En reverificación**; sin resultado en este registro |
| `guardarrailes.py --base 63237e9` | ✅ 0 errores, 5 avisos (IDs del documento en 5 pruebas nuevas) |
| `trazabilidad.py --tarea T-PC4-01` | ✅ 2/2 (RF-03, HU-02) |

Detalle en `05-verificacion.md` (con la sección de actualización de F6).

## Qué quedó fuera
- **Peso en vivo por puerto serie** (`balanza_serie_enabled`, CP-03): fuera de la fase PC.
- **Formato contra iTegra o Qendra**: `generico-1` es un supuesto. No está probado contra el software del fabricante ni contra la balanza, que todavía no se compró.
- **Propuesta 0035** (RN-20.1 y 10.4 del documento maestro): pendiente de aprobación del Dueño. Hasta entonces, el código sigue la decisión y el maestro dice lo contrario.
- **Flake de `caja-pesables.spec.ts:540`**: reverificación pendiente. Mientras no haya `make test-e2e` completo en verde, la tarea no se cierra.
- **Avisos de guardarraíles**: 5 pruebas nuevas sin ID del documento (`archivo_test.go`, `balanza_reinicio_test.go`, `politica_test.go`, `ExportarPLU.test.ts`, `balanza.test.ts`). No bloquean; se pueden citar el ID en una pasada.
- **Menores de la revisión sin cambio** (no bloquean): archivo temporal huérfano en una falla rara de escritura, campo `Archivo` en la respuesta, importador sin PLU, mensaje largo en pantalla.

## Entrada de CHANGELOG
```markdown
- T-PC4-01: **etiquetas de balanza y exportación de PLU** (balanza etiquetadora, PC-4). Etiquetas EAN-13 leídas en la caja con importe o peso; un EAN exacto en el catálogo gana al prefijo; archivo de PLU completo para iTegra o Qendra con botón «Exportar a la balanza»; carpeta en Configuración → Balanza (cambiarla pide PIN). Pesables del ticket en letra más grande.
```

## Mensaje de commit propuesto
```text
T-PC4-01: etiquetas de balanza y exportación de PLU

Co-Authored-By: Claude Haiku 5.5 <noreply@anthropic.com>
```

## Pasos [Persona]
1. **Probar con la balanza real cuando se compre** (10.4: «comprarla cuando se encare la PC-4»): imprimir una etiqueta con importe y otra con peso, leerlas en la caja y confirmar que el ticket cobra lo que marca la etiqueta. Si el dígito verificador o el prefijo no coinciden, avisar para ajustar `balanza_ean` en `config/features.json`.
2. **Importar el archivo en iTegra o Qendra**: exportar desde Productos → «Exportar a la balanza», abrir `<datos>/balanza/plu.csv` en el software del fabricante y confirmar que importa los PLU, nombres y precios por kg (separador `;`, coma decimal, UTF-8). Si pide otro formato, avisar para agregar un `formato_plu` nuevo.
3. **Confirmar la regla de RN-20** (propuesta 0035): decidir si el maestro se ajusta a «el EAN exacto gana» o si se vuelve a la regla literal.

## Aprobación
- Dueño aprobó: pendiente · Commit: pendiente (el orquestador tilda la tarea en el plan con la aprobación del Dueño; este cierre no la tilda).
