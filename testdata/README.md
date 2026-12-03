# testdata

Datos de prueba compartidos (documento maestro 10.1). Las pruebas los leen; nunca los modifican.

| Carpeta | Contenido | Llega en |
| :--- | :--- | :--- |
| `starpos/` | CSV reales de StarPOS (Windows-1252, separadores `,` y `;`) para el importador | T-PC1-06 (pendiente 10 de 10.6) |
| `dinero/` | `pesables.json`: casos de prueba para cálculo de pesables (`ImporteLinea`, `GramosPorImporte`, `/100 g`, `CP-40`), vector compartido Go ↔ Vitest | T-PC1-12 |
| `teclado/` | `catalogo.json`: catálogo de acciones de teclado (sección 5), vector compartido Go ↔ Vitest | T-PC1-11 |
| `escpos/` | Archivos "golden" con los bytes ESC/POS que escribe `FakeImpresora` | T-PC1-17 |

Reglas:
- Sin datos personales reales ni secretos (tokens, certificados, claves).
- Las pruebas usan carpetas temporales, nunca la carpeta de datos de producción.
