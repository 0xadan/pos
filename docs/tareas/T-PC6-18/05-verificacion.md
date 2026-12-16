# Verificación — T-PC6-18 (Carteles de ofertas con los modelos del Dueño)

Commit base: `0efa0f4` (merge-base con main `13384e7`) · Verificado sobre: HEAD `2e4e884` + documentación de F6 · Fecha: 2026-12-16 · Modo backend

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` | ✅ exit 0 · 105 paquetes Go «ok» · Vitest 122 archivos / 3669 pruebas OK · Python 71 OK |
| `make lint` | ✅ exit 0 · go vet (+ tag e2e) · staticcheck · `go build` sin CGO · eslint · svelte-check 924 archivos, 0 errores, 0 avisos |
| `make test-e2e` (completa, 3 partes; precisión 1 de la Parada 1) | ✅ exit 0 · parte 1/3: 179 OK (7.0 min) · parte 2/3: 133 OK (9.8 min) · parte 3/3: 151 OK (8.4 min) · **463 pasaron, 0 fallas** |
| `guardarrailes.py --base 13384e7` | ✅ 56 archivos · 0 errores · 0 avisos |
| `trazabilidad.py --tarea T-PC6-18` | ✅ RF-16 en 24 archivos · «Cubiertos: 1/1» |

CP-73 citado en `TestCPNuevo0043_CartelCantidadPorLaCola` (`ofertas/adaptadores/http/carteles_test.go`): oferta 3 × $2.500 de un producto de $1.000 con 500 g → antes 300000, ahorro 50000, 16 %, 166667 centavos por kg; PNG de 576 px con esa versión → IMPRESA y `GS v 0` en la impresora falsa.

Pruebas de mutación (riesgo alto, `04-revision.md`): 7 mutaciones; 5 murieron en la ronda 1, la de la ventana de doble clic muere tras la corrección (comprobado a mano) y la del tope del servicio la frena el trigger de la base (aceptado).

## Definición de terminado
- [x] Criterio del plan cubierto por las pruebas de las tres tandas (partes, contenido neto, raster, golden ESC/POS, cola, PDF, HTTP).
- [x] RF-16 y CP-73 citados en pruebas (trazabilidad 1/1).
- [x] Dinero en centavos `int64`; redondeos solo en `shared/dinero` (`PorcentajeHaciaAbajo`, `PrecioCadaUna`, `PrecioPorMedida`); topes contra desborde.
- [x] Idempotencia de la impresión: huella única entre PENDIENTE, doble clic < 10 s, `intento_en` / `puede_haber_salido`, un `Enviar` por copia fuera de toda transacción.
- [x] Offline: sin red externa.
- [x] Auditoría/PIN: no aplica (ADR 0068); rutas vedadas al Cajero con prueba.
- [x] Ninguna prueba usa la impresora real ni servicios externos.
- [x] `make test`, `make lint` y `make test-e2e` en verde.
- [x] Sin teclas nuevas: `config/atajos.json` y `frontend/` sin cambios.
- [x] `CHANGELOG.md`, ADR 0068, `CLAUDE.md`, skill `escpos-tm-t20`, `docs/ideas.md` y `FRONTEND-PENDIENTE.md` actualizados.
- [x] `docs/analisis-funcional.md` sin tocar (0 líneas de diff).
- [ ] [Frontend] pantalla en T-PC5-03. [ ] [Persona] primera impresión real del cartel en la TM-T20II.
