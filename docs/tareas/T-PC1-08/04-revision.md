# Revisión — T-PC1-08 (ronda 1)

Revisores: alcance, datos, caja, seguridad. Base: 8849bc9.

| Revisor | Veredicto | Bloqueantes | Importantes | Menores |
| :--- | :--- | :-: | :-: | :-: |
| alcance | CAMBIOS (proceso) | 0 | 2 | 3 |
| datos | APROBADO | 0 | 0 | 2 |
| caja | CAMBIOS | 0 | 3 | 3 |
| seguridad | CAMBIOS | 0 | 1 | 4 |

## A corregir en ronda 1
| # | Sev. | Origen | Hallazgo | Acción |
| :-: | :--- | :--- | :--- | :--- |
| 1 | IMPORTANTE | seguridad | `vite.config.ts` reescribe Origin siempre: anula `ProtegerOrigen` en `make dev` | Reescribir solo si falta o es `http://127.0.0.1:5173`; prueba con Origin ajeno |
| 2 | IMPORTANTE | caja | `Ctrl+Shift+Supr/Retroceso/A` no se bloquean (borraría la cookie) | Bloquear Ctrl+Shift salvo flechas/Inicio/Fin/Ctrl+Shift+V; pruebas |
| 3 | IMPORTANTE | caja | Lista CP-46 sin Ctrl+Tab, Ctrl+1..9, Ctrl+0, Ctrl+L/T/N/U, Ctrl+Shift+Supr, Shift+F10 | Sumarlas al grupo `bloqueada` |
| 4 | IMPORTANTE | caja | Sin indicador de conexión en PruebaTeclas; Emparejar no avisa sin conexión | Agregarlos |
| 5 | MENOR (barato) | datos | `MarcarUso` sin `activo=1 AND deleted_at IS NULL` | Filtrar |
| 6 | MENOR (barato) | datos | `cajaPC` de terminal con criterio distinto al de sesión | Un solo criterio |
| 7 | MENOR (barato) | seguridad | Carrera WS al reemparejar | Re-verificar tras `Registrar` |
| 8 | MENOR (barato) | seguridad | CSP sin `base-uri 'none'` ni `form-action 'self'` | Agregar + prueba |
| 9 | MENOR (barato) | seguridad | `bajoTemporal` con TMPDIR manipulable | Exigir no bajo dir de producción y prefijo `pos-e2e.` |
| 10 | MENOR | seguridad/caja | ADR: cookie sin separar por puerto, `--password-store=basic`, Alt+F4/Tab/Super a T-PC1-26, Tab y Ctrl+= abiertos, AltGr | Anotar en ADR 0001/0010 |

## Para la parada 2 (alcance)
- No tildar la tarea: queda "cerrada salvo [Persona]" (parte c).
- Listar al Dueño los desvíos visibles: estado "Conectando…", textos de Emparejar, `make dev` ahora backend+Vite (`make dev-backend` solo backend), `make build-tauri`, enlaces de prueba en Inicio, botón "Empezar de nuevo" y contador en PruebaTeclas, total fijo del ticket simulado, `medir-ram.sh` con búsqueda de PIDs/`filas.md`/aviso.
- CHANGELOG (F6) debe mencionar `make dev` y la sesión por dispositivo.
- Menor aceptado: extras de `medir-ram.sh`/`kiosco.sh`.

## Ronda 2
- caja: APROBADO (ítems 2, 3, 4, 10; 498 pruebas Vitest en verde). Menores: ADR 0001 no menciona cookie por puerto (está en 0010); posición estética del indicador.
- seguridad: APROBADO (ítems 1, 7, 8, 9, 10). Menor opcional: `POS_DIR_SECRETOS` de `e2e-semilla` solo pasa por `bajoTemporal` (sin prefijo `pos-e2e`); aceptado, solo binario `-tags e2e`.
- datos: ítems 5 y 6 corregidos por dev-backend (go test -race 2070 en verde).
