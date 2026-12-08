# Análisis — T-PC1-24 Pantalla de Configuración

## En alcance
| ID | Parte de esta tarea |
| :--- | :--- |
| §11 Configuración, §10.1 | Editar la config vigente; sin backups, actualización ni Cajeros |
| §10.5 / RNF-10 | Flags desde pantalla, con auditoría (pregunta 2) |
| RN-21 | PIN y auditoría en cada cambio |
| RF-26 | Cambio de PIN del Dueño |
| RF-27 / §5 | Atajos (pregunta 3) |
| RF-59 / RN-17 / RN-20 | Genéricos 01–09: rubro y margen |
| RF-07 | Pantalla de CUITs y cuentas MANUAL (API ya existe) |
| RF-05 / RF-47 | `impresion_modo`, `impresion_default` |
| RF-39 / §11.1 | `impresora.json`, `comercio.json` |
| RNF-04 | PIN nunca en logs ni auditoría |

## Pruebas del criterio Acepta
- Sin CP propio: `impresion_modo` con PIN → el cobro siguiente lo respeta, persiste tras reiniciar, queda `CONFIGURACION_CAMBIADA`.
- PIN incorrecto: no cambia nada, queda `PIN_RECHAZADO`.
- CP-46: no se asigna una tecla bloqueada, eliminada o reservada.
- No romper HU-04 (modo Preguntar).

## Reglas de CLAUDE.md
RN-21, RN-15 (lector en modales), offline, todo por API, solo 127.0.0.1, sin secretos, centavos y puntos básicos.

## Qué ya existe
- `shared/flags`: carga estricta al arrancar, sin escritura; `GET /api/caja/features` expone 3 flags.
- Atajos: carga y validación, `GET /api/caja/teclado`; sin escritura.
- `impresora.json`, `comercio.json`: se leen al arrancar, los servicios reciben copias.
- PIN: `RequierePIN`, `FijarPINDueno` (solo el primero; ADR 0006).
- `/api/cuits`, `/api/cuentas-cobro` con PIN y auditoría (ADR 0024).
- Genéricos: productos `PRECIO_LIBRE`, editables en Productos sin PIN.
- No existe `#/configuracion`.

## Fuera de alcance
Backups y frase (T-PC1-25); actualización y primer arranque (T-PC1-26); cajeros y bloqueo por intentos (PC-4); certificados, topes, `CUIT_RUBRO` (PC-3); MP (PC-2); `ia.json`, `importador_starpos.json`.

## Preguntas bloqueantes (recomendación)
1. Aplicación: en caliente `impresion_*`, comercio e impresora; el resto al reiniciar con aviso.
2. Flags: editables los que hoy tienen efecto; los demás visibles, deshabilitados con su etapa.
3. Atajos: ADR 0013 deja el editor fuera de PC-1 y el plan lo incluye. Rec.: editor con validación, al reiniciar, con "restaurar".
4. y 5. Genéricos: PIN solo en Configuración; editar nombre, categoría, margen; alta 07–09 y baja.

## No bloqueantes (se toman estos defaults)
6. Entrada por enlace, sin tecla. 7. PIN en cada "Guardar". 8. PIN actual + nuevo dos veces. 9. PIN olvidado: fuera de alcance, pendiente. 10. Impresora: `columnas` y `cajon_pin`. 11. CUITs (CUIT y razón social) desde acá. 12. Sin clave de Gemini. 13. Auditoría: sección, clave, valor anterior y nuevo. 14. Guardar sin cambios no pide PIN ni audita.

## Riesgos
- `make dev` y e2e apuntan `POS_DIR_CONFIG` al `config/` del repo: usar copia temporal.
- Validar con las reglas de carga y escribir atómico; definir orden archivo/auditoría.
- Flags inyectados al arrancar en varios servicios: en caliente agranda la tarea.
- Un atajo o `lector_umbral_ms` mal puesto puede dejar la caja sin operar.
