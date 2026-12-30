# testdata

Datos de prueba compartidos (documento maestro 10.1). Las pruebas los leen; nunca los modifican.

| Carpeta | Contenido | Llega en |
| :--- | :--- | :--- |
| `starpos/` | CSV reales de StarPOS (Windows-1252, separadores `,` y `;`) para el importador | T-PC1-06 (pendiente 10 de 10.6) |
| `dinero/` | `pesables.json`: casos de prueba para cálculo de pesables (`ImporteLinea`, `GramosPorImporte`, `/100 g`, `CP-40`), vector compartido Go ↔ Vitest | T-PC1-12 |
| `teclado/` | `catalogo.json`: catálogo de acciones de teclado (sección 5), vector compartido Go ↔ Vitest | T-PC1-11 |
| `ofertas/` | `ticket.json`: tickets con ofertas paso por paso; los genera Go y los comprueba también el motor del celular (RF-95) | T-AND2-04 |
| `escpos/` | Archivos "golden" con los bytes ESC/POS que escribe `FakeImpresora` (`*.bin`) y su volcado legible (`*.txt`) | T-PC1-17, T-PC1-18 |

## Golden ESC/POS (`escpos/`)

Cada `nombre.bin` tiene al lado `nombre.txt`: comandos entre corchetes (`[ESC @]`, `[ESC a 1]`, `[GS V 66 0]`, `[ESC p 0 25 250]`), texto decodificado de PC858 y un renglón por `[LF]`. Se versionan los dos; `TestGolden_Escpos` falla si el `.txt` no es el volcado del `.bin`. En una revisión se lee el `.txt`.

Regenerar (solo a mano, nunca en `make test`):

```bash
cd backend
go test ./internal/hardware/dominio -run TestGolden -args -actualizar
git diff ../testdata/escpos   # leer el volcado nuevo línea por línea
```

- Todo cambio en un golden se justifica en `docs/tareas/<ID>/03-implementacion.md` con el volcado revisado.
- Con `-actualizar` la prueba igual verifica a mano las líneas clave de cada caso (total, vuelto, leyenda, acentos, sin pulso en el ticket): un golden mal generado no se escribe en verde.
- Los golden de tickets y `solo-pulso` de T-PC1-17 se generaron con un oráculo independiente (códec `cp858` de Python) a partir de la especificación de `ticket_test.go` y `escpos_test.go`, antes de la implementación Go. Después de implementar, `-actualizar` no tiene que cambiarlos. `pagina-prueba` se genera con la implementación y se revisa.
- T-PC1-18 suma los impresos de caja, a 42 y 48 columnas (`-42`, `-48`): tickets internos `retiro`, `ingreso` y `pago-proveedor`, y cierres `cierre-x`, `cierre-z-faltante`, `cierre-z-sobrante` y `cierre-z-reimpresion`. Se generan con la implementación (`-run 'TestGolden_Escpos/(retiro|ingreso|pago-proveedor|cierre-)'`) y se revisan; ninguno lleva `ESC p`.

Reglas:
- Sin datos personales reales ni secretos (tokens, certificados, claves).
- Las pruebas usan carpetas temporales, nunca la carpeta de datos de producción.
