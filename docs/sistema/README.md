# Cómo está hecho el POS

Puerta de entrada para quien va a agregar, cambiar o corregir algo sin conocer el proyecto.
Leelo antes de tocar código. De acá se pasa a un módulo o flujo y a una receta, nada más.
No sirve para saber qué tiene que hacer el sistema: eso está en `docs/analisis-funcional.md`.
Lo marcado «falta» todavía no está escrito; el orden está en `AVANCE.md`.

## Qué es

Un punto de venta para un almacén, con verdulería y fiambrería. Un solo programa en Go sirve la
API, el WebSocket (avisos al instante hacia la pantalla) y la interfaz en Svelte ya compilada.
Los datos están en una base SQLite en la misma PC. Se cobra y se vende aunque no haya internet;
facturar en ARCA y cobrar con Mercado Pago necesitan conexión.

## Cómo se levanta

1. `make frontend-deps`, una sola vez.
2. `make dev` y abrir `http://127.0.0.1:5173/`. Usa impresora, Mercado Pago, ARCA e IA falsos y
   datos en `.dev-data/`.
3. `make dev-pin` carga el PIN del Dueño en esos datos de desarrollo.

Los demás comandos están en `CLAUDE.md`.

## Si querés cambiar X, leé Y

| Quiero cambiar | Documento | Código | Reglas (`.claude/rules/`) |
| :--- | :--- | :--- | :--- |
| El ticket, la venta, una devolución | falta (tanda 4) | `backend/internal/pos/` | `cobros.md`, `dinero.md` |
| Un medio de cobro, QR, Point, transferencia | falta (tanda 5) | `backend/internal/pagos/`, `pos/servicio/cobro*.go` | `cobros.md` |
| Fiado, clientes, turnos, Cierre Z | falta (tanda 6) | `backend/internal/contabilidad/` | `cobros.md` |
| Facturas y notas de crédito | falta (tanda 7) | `backend/internal/fiscal/` | `arca.md` |
| Productos, precios, stock, compras | falta (tanda 8) | `backend/internal/catalogo/` | `dinero.md` |
| Ofertas y combos | falta (tanda 9) | `backend/internal/ofertas/` | `dinero.md` |
| Tickets impresos, cajón, etiquetas, carteles, balanza | falta (tanda 9) | `backend/internal/hardware/` | `impresion.md` |
| Lectura de boletas y listas, asistente | falta (tanda 9) | `backend/internal/compras_ia/` | `consultas-externas.md` |
| PIN, permisos, sesión, auditoría | falta (tanda 10) | `backend/internal/shared/` | `seguridad.md` |
| Copias, restauración, actualización | falta (tanda 10) | `backend/internal/backups/`, `scripts/` | `instalacion.md` |
| Una pantalla, un atajo, el lector | falta (tanda 11) | `frontend/src/` | `pantalla.md` |
| La base de datos | falta (tanda 3) | `backend/migrations/` | `base-de-datos.md` |
| El arranque, los workers, cómo se conecta todo | falta (tanda 2) | `backend/cmd/server/main.go` | `base-de-datos.md` |
| Un paso a paso para un cambio común | falta (tanda 12) | | |

## Dónde está cada tipo de información

- **Qué tiene que hacer:** `docs/analisis-funcional.md`, buscando el `RF-XX` o `RN-XX` con grep.
- **Por qué se decidió así:** `docs/decisiones/`.
- **Qué no se puede romper:** `CLAUDE.md` (una línea cada regla) y `.claude/rules/` (el detalle).
  Cada regla se carga sola en Claude Code al leer o editar un archivo de su tema; con otra
  herramienta hay que leerla a mano.
- **Cómo se escribe el código acá:** `.agents/skills/`.
- **Cómo se ve:** el lienzo «POS desde cero», `docs/diseno/desde-cero/`.
- **Todas las rutas con su permiso:** `backend/internal/shared/permisos/rutas.go`.
- **Qué módulo es dueño de cada tabla:** `backend/internal/cruces_tablas_test.go`.

## Cómo se mantiene

- El documento se corrige en el mismo commit que el cambio, también al eliminar algo.
- Cada dato vive en un solo lugar; en los demás va un enlace.
- Se cita archivo y función, nunca número de línea.
- Tamaño máximo: este archivo, 100 líneas; los demás, 200.
- Lo raro o dudoso que aparece al documentar va a `HALLAZGOS.md`, no se arregla de paso.
