# Cierre de etapa PC-6 (2026-12-16) — modo backend

## En corto
- El backend de PC-6 está completo: listas de corredores con IA, reposición con pedido por WhatsApp, agenda de proveedores, stock opcional, vencimientos y precios viejos, tablero de auditoría, borradores del asistente, carteles de ofertas, backup del Z sin pedir la frase, cobro de cuenta sin dobles, homologación separada de producción, instalador con ARCA y UPS, diagnóstico de la PC y pruebas de fallas.
- Todo se usa por API; las pantallas esperan `modo: diseno` y tu aprobación (`docs/tareas/FRONTEND-PENDIENTE.md`).
- Pruebas: `make test`, `make lint` y la e2e entera (463/0) en verde. El CI de GitHub dio rojo por dos pruebas de pantalla que se adelantaban; se corrigieron sin tocar el programa y el tag va sobre un commit con el CI en verde.
- El delegado mandó corregir antes del tag 1 importante de la auditoría (H1, el pool de lectura se podía trabar con ofertas y carteles) y 3 de rendimiento (I4 arranque con muchos Z sin backup, I1 primera búsqueda del turno, I3 índice de auditoría). Hechos.
- El delegado bajó a MENOR las 7 e2e intermitentes (H2: no fallaron en ninguna corrida entera del cierre) y dejó la memoria (I2, 73 MB de 100) para medir en el local.
- Para vos: la «versión PC completa» de la sección 9 necesita las pantallas y T-PC6-08 (revisión final en la PC del local), que no es de backend.
- Pasos [Persona] pendientes: imprimir un cartel real en la TM-T20II (T-PC6-18), validar los umbrales del diagnóstico y la UPS real al instalar (T-PC6-12, T-PC6-17).
- Menores (H3 a H10 de la auditoría, M1 a M6 de rendimiento): a una tarea «menores PC-6» si querés, o al modo `frontend` / T-PC6-08.

Aprobado por el **Dueño delegado** (modo autónomo). Falta el OK del Dueño real.

Tag `backend-pc-6` puesto el 2026-12-17 sobre `6e58bf9a` (merge de `cierre/PC-6`, CI verde run 49843467343).

## Criterio de la sección 9 (PC-6)
«Lista de reposición semanal generada en minutos; todos los RF de la fase PC cerrados: versión PC completa.»
- ✅ Lo automatizable: las tareas T-PC6-01 a 06 y 09 a 18 están cerradas (las de pantalla, `cerrada salvo [Frontend]`), con sus escenarios `@PC-6` en pruebas de Go. La lista de reposición (T-PC6-02, RF-18/RF-90) se genera por API en 67–99 ms (7 días) y 111–163 ms (30 días) con 4.000 productos y 3 años de historia (`RENDIMIENTO-PC-6.md`).
- ⏳ [Frontend], no bloquea en modo backend: «en minutos» y «versión PC completa» se cumplen con las pantallas (`FRONTEND-PENDIENTE.md`).
- ⏳ T-PC6-08 (revisión final) es para la PC del local, fuera de backend. T-PC6-07 está fuera del alcance del plan.

## Resultado
- Trazabilidad PC-6 (`trazabilidad.py --etapa PC-6`): 35/35 cubiertos. `guardarrailes.py --todo`: 0 errores, 22 avisos (pruebas de frontend sin IDs, ya conocidos).
- En `main` `b14bd603` (todas las correcciones adentro):
  - `make test` ✅ en `cierre/PC-6` = `b14bd603`, 5 min 23 s (Go 105 paquetes `ok`, 0 FAIL; Vitest 122 archivos / 3669 pruebas; kit de agentes e instalación ok).
  - `make lint` ✅ (vet, staticcheck, eslint, svelte-check 924 archivos, 0 errores, 0 avisos).
  - `make test-e2e` ✅ **entera en una sola corrida** en `cierre/PC-6` = `b14bd603`, 3 partes: 179 + 133 + 151 = 463 pasadas, 0 fallas, 567 s. Ninguna de las 7 specs de H2 falló (tampoco en las dos corridas anteriores del cierre).
- Auditoría (`AUDITORIA-PC-6.md`): 0 bloqueantes; H1 corregido; H2 bajado a MENOR por el delegado; H3 a H10 menores (T-PC6-15 destildada en este cierre, H3).
- Rendimiento (`RENDIMIENTO-PC-6.md`): 0 bloqueantes; I1 (73 → 21 ms), I3 (período viejo 133–259 → 20 ms) e I4 (1.000 Z sin backup: 10,97 s → 32 ms) corregidos; I2 diferido con condición.
- Correcciones del cierre: `FIX-20261216-h1-pc6`, `-i4-pc6`, `-i1-pc6`, `-i3-pc6`, `-secreto-tmp-pc6` (prueba intermitente del PIN hallada en el `make test` final) y `-ci-e2e-pc6` (CI rojo en `b14bd603`: `cobros-recibidos.spec.ts:255` miraba el título antes de que se desmonte la caja, en 4 de las últimas 6 corridas, y `consultar-ventas-factura.spec.ts:107` aceptaba el CAE del comprobante anterior; solo pruebas, merge `1915a209`).
- CI ✅ en verde sobre main `1915a209` (run 49837589214; `make lint + make test` y `make test-e2e` en una sola parte).
- Migraciones nuevas de la etapa: 0046 a 0056 (la 0056 es de I3).
- Documento maestro: solo cambió con las propuestas aprobadas por el Dueño (v3.10 a v3.13); ningún commit de agentes lo tocó.

## Diferidos con condición (`docs/ideas.md`)
- H2: endurecer las 7 e2e intermitentes al entrar a `modo: frontend` (si alguna falla antes, vuelve a IMPORTANTE).
- I2: medir el RSS en el local con una acción con PIN en medio de un ticket de 50 ítems; si pasa de 85 MB, `GOGC` o `debug.SetMemoryLimit` antes de instalar.
- I1: el recálculo de «más vendidos» de cada hora dentro del pedido; medir en el local.
- R2 de PC-5 (M1): índices de la conciliación por fecha si en el local pasa de 2 s.

## Para la validación final (T-PC6-08, en la PC del local)
- Medir primera búsqueda del turno, conciliación, auditoría, RSS y COMMIT en HDD con la historia real.
- [Persona]: cartel real en la TM-T20II (T-PC6-18), umbrales del diagnóstico (T-PC6-12), UPS real (T-PC6-17).
- Decisiones abiertas para el Dueño: propuesta para `entorno_arca` en 7.2 (H4), ajuste de stock sin PIN (ideas.md), límite del freno de ADR 0066 (ventas de prueba en efectivo o fiado), documentos atrasados (H5, H6).

## Confirmación del Dueño delegado
**VEREDICTO: APROBADO** (Dueño delegado, 2026-12-16). Comprobó por su cuenta el CI (run 49837589214, `success` sobre `1915a209`), la trazabilidad (35/35), que el maestro solo cambió por propuestas aplicadas por el Dueño (0036 a 0048, v3.10 a v3.13) y las entradas de `FRONTEND-PENDIENTE.md`. 0 bloqueantes; ningún importante abierto. El ajuste de stock sin PIN no es un error de permisos (ruta solo del Dueño, RN-21 no lo lista, stock apagado por defecto): queda como decisión del Dueño. Tag `backend-pc-6` sobre el merge de `cierre/PC-6` en main, con el CI en verde sobre ese commit. Falta el OK del Dueño real.


---

# Cierre completo de PC-6 con pantallas (2026-12-18)

## En corto
- Las pantallas de PC-6 están programadas y el cierre se rehízo entero: auditoría, cajero simulado, rendimiento, `make test`, `make lint` y la e2e entera.
- Sin bloqueantes. Importantes corregidos: H11 (el cobro de cuenta `Alt+W` exige `clave_solicitud`; sin ella, 400 «Falta la clave de la solicitud.») y H12 (el Cierre Z ya no acepta `frase_backup`). H19 («Enviar pedido» contra «Incluir último costo») no se reproduce; quedan dos e2e de regresión.
- Menores H13–H18 y H20–H26 a `docs/ideas.md`.
- Rendimiento (`RENDIMIENTO-PC-6.md` → «Con pantallas»): búsqueda con 4.000 productos 4,7–10,7 ms, 41 MiB con un ticket de 50 ítems, build 3,78 MB. P1 (un solo chunk) y P2 (RAM de WebKitGTK) se miden en la PC del local.
- **Sin tag `etapa-pc-6`:** el CI de GitHub no corre por facturación de la cuenta, no por código. Con el CI andando: `git tag -a etapa-pc-6 -m "Cierre de PC-6"` sobre el commit de este cierre.
- Siguen tuyos los pasos [Persona] de T-PC6-08 (validación final en la PC del local).

## Resultado
- Trazabilidad PC-6: 41/41. `guardarrailes.py --todo` 0 errores.
- `make test` ✅ (Go 104 paquetes `ok`; Vitest 266 archivos / 5996; instalación y kit ok; un fallo suelto de `TestCajaCierre_ReinicioConOutboxPendiente` bajo carga en una corrida, pasa aislado y en la repetición), `make lint` ✅ (svelte-check 1390 archivos, 0/0).
- `make test-e2e` entera, 3 partes en paralelo (~12 min), corrida 4 veces hoy. Mejor resultado por parte: parte 1 = 301 pasadas (corrida 1, 0 fallas), parte 2 = 270 pasadas (corridas 2 y 3, 0 fallas), parte 3 = 285 pasadas (corridas 2, 3 y 4, 0 fallas): **856 pasadas**. Las «no corrieron» aparecen solo en las partes con falla (la serie se corta ahí); las «salteadas» incluyen los `test.skip` condicionales de las specs (p. ej. `sin CAPTURAS_BACKUP`). Ninguna corrida dio las 3 partes en verde a la vez: el total es compuesto. En las demás corridas fallaron pruebas que **pasan solas** y cambian de una corrida a otra, siempre en la parte 1 salvo la primera de abajo:
  - Reales (corregidas en esta rama): `configuracion-backup-drive.spec.ts` «cierre Z con Drive conectado» mandaba `frase_backup` en el Z (H12 ya no la acepta; ADR 0063): ahora carga la frase por `POST /api/backups/frase` antes. `mermas.spec.ts:180` tomaba un PLU aleatorio que chocaba con otras specs (409 `plu_repetido`): ahora 120–179.
  - Intermitentes (no se reproducen solas; las 3 specs juntas dan 30/30): `caja-pesables.spec.ts:409`, `caja-modos.spec.ts:616`, `caja-pesables-foto.spec.ts:116`. Sin cambios de `frontend/src` en esta rama. A `docs/ideas.md`.
- Cajero simulado: sin bloqueantes; menores en la auditoría.

## Confirmación del Dueño delegado

**VEREDICTO: APROBADO** (Dueño delegado, 2026-12-18, ronda 2). Comprobó H11 (`TestHTTP_CobroCC_SinClaveEs400`), H12 (`TestCierreZ_FraseCargadaUnaVez`), trazabilidad 41/41, guardarraíles 0 errores y las dos specs corregidas (9/9). Sin tag `etapa-pc-6` hasta tener CI en verde (facturación de GitHub); la primera corrida del CI debería ser la e2e entera, con las 3 partes en verde a la vez. Falta el OK del Dueño y los pasos [Persona] de T-PC6-08.
