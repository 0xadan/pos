# Plan de pantalla — T-PC4-03 Backup a Google Drive (parte b, modo frontend)

El backend está cerrado (`02-plan.md`, ADR 0051). Esta parte programa la sección «Backup» de Configuración sobre la API existente, sin tocar Go, y la compara contra los dibujos de Almacén del mismo nombre (`../pos-rediseno/almacen/project/Backup*.dc.html`, render en `almacen/render/`), que son los 11 estados aprobados por el Dueño el 2026-12-15 (`diseno.md`) ya en estilo Almacén (ADR 0076, `docs/diseno/GUIA-ALMACEN.md`).

## Alcance
- Escenario `@PC-4` «Backup del Cierre Z en Drive» (HU-06), RF-25, RN-07, CP-19: la parte que se ve en pantalla.
- Sin teclas nuevas: `config/atajos.json` y la ayuda `H` no cambian.
- Fuera: el resultado del Z con la línea de backup (`CierreZCerradoDrive`, es de T-PC6-14/T-PC4-04), la frase del backup (T-PC6-14), avisos de salud (T-PC4-04), la cuenta de Gmail y subir a mano (ideas, decisiones del Dueño 2 y 4).

## Contrato que se consume (`backend/internal/backups/adaptadores/http/rutas.go`)
- `GET /api/backups/drive` → `{estado: DESCONECTADA|CONECTADA|REAUTORIZAR, tiene_cliente, conexion: {codigo_usuario, url_verificacion, vence_en} | null}`.
- `POST /api/backups/drive/conectar {pin, client_id?, client_secret?}` → 202 con `conexion`; errores con su `codigo` y mensaje (`pin_rechazado`, `sin_internet` 503, `cliente_rechazado` 400, validación 400).
- `POST /api/backups/drive/conectar/cancelar` → 204. `POST /api/backups/drive/desconectar {pin}` → 204.
- `GET /api/backups?limite=10` → `[{id, turno_id, estado: CREADO|FALLIDO|SIN_FRASE, archivo, tamano_bytes, error, creado_en, subida: {estado: PENDIENTE|SUBIENDO|SUBIDO|ERROR, ultimo_error, intentos, proximo_intento, subido_en} | null}]`.
- `POST /api/backups/{id}/reintentar` → 204 (solo desde `ERROR`).

## Archivos
| Archivo | Qué |
| :--- | :--- |
| `frontend/src/lib/backupsApi.ts` (+ test) | cliente de las 6 rutas con el `api` común; tipos. El PIN y el secreto viajan solo en el cuerpo, nunca en estado global ni `localStorage`. |
| `frontend/src/lib/backupDrive.ts` (+ test) | lógica pura: insignia de cada fila (Subiendo, Pendiente, Falló, Subido, Sin backup, Solo en esta PC), segunda línea («Turno 214 · 3,2 MB» + «vuelve a probar 21:52» o motivo), motivos de `ultimo_error` (decisión 7 de `diseno.md`), fecha y hora en Buenos Aires, tamaño en MB con coma, «Vence 22:10», vencido, cuándo sondear (solo con código vigente). Sin validación local del ID de cliente: manda el 400 `cliente_rechazado` del backend, con su texto. |
| `frontend/src/components/configuracion/BackupDrive.svelte` | la sección: tarjeta Google Drive (estados Desconectada sin y con datos, Conectada, Reautorizar), errores al conectar, lista «Últimos backups» (10), vacío, «No se pudo cargar el backup.» + Reintentar. |
| `frontend/src/components/configuracion/BackupEsperando.svelte` | modal 640×460 con el código grande, la URL sin `https://www.`, «Vence HH:MM», Cancelar y ✕ (mismo efecto); sondea `GET /api/backups/drive` cada 3 s mientras está abierto; se reabre si al cargar hay `conexion`. |
| `frontend/src/views/Configuracion.svelte` | ítem «Backup» antes de «Opciones» y montaje de la sección (una línea de menú + una de montaje). |
| `frontend/e2e/configuracion-backup-drive.spec.ts` | Playwright con `POS_DRIVE=falso`; carga la frase con `FRASE_BACKUP_E2E` de `e2e/ayudas.ts` antes de los Z (ADR 0063: sin frase la fila sale `SIN_FRASE`). |
| PIN | se reutiliza `ModalPIN.svelte` con la línea «Conectar Google Drive» / «Desconectar Google Drive»; PIN incorrecto «✕ PIN incorrecto.» como T-PC4-02. |

## Recarga de datos
- `GET /api/backups/drive` y `GET /api/backups?limite=10`: al entrar a la sección, al pasar a «Conectada», tras desconectar y tras «Reintentar».
- Sondeo periódico solo a la API local (127.0.0.1): `GET /api/backups/drive` cada 3 s mientras el modal de código está abierto, y `GET /api/backups?limite=10` cada 5 s mientras la sección está a la vista y alguna fila está `PENDIENTE` o `SUBIENDO`. Se cortan al salir de la sección.

## Fila `SIN_FRASE` (Dueño delegado)
Sin texto nuevo: insignia «✕ Sin backup» y segunda línea solo «Turno N», sin motivo (decisiones 5 y 6 del Dueño en `diseno.md`). Se lista como diferencia para el Dueño al cierre.

## Pruebas (deben fallar antes de implementar)
- Vitest `backupDrive.test.ts`: tabla de insignias y segundas líneas para cada combinación de `estado` × `subida.estado` × `ultimo_error`; «Solo en esta PC» con `subida: null` y `CREADO`; «Sin backup / No se pudo crear» con `FALLIDO`; «Sin backup» + «Turno N» con `SIN_FRASE`; fecha 14/12 21:40 desde un UTC; 3,2 MB; vencido; sondear sí/no; cuándo sondear la lista.
- Vitest `backupsApi.test.ts`: URL, método y cuerpo de cada ruta; el PIN no queda guardado.
- Playwright `configuracion-backup-drive.spec.ts` (`// RF-25 RN-07 CP-19 @PC-4 HU-06`), todo con mouse (ADR 0028):
  1. Desconectada sin datos: cargar ID y secreto → «Conectar Google Drive · PIN» → PIN malo muestra «✕ PIN incorrecto.» → PIN bueno → modal con `FALS-OK12` y la URL → solo pasa a «✓ Conectada» (sondeo).
  2. Cierre Z por la API con Drive conectado → la fila del turno llega a «✓ Subido».
  3. Desconectar · PIN → «Desconectada»; un Z sin Drive → fila «Solo en esta PC» (CP-19: el Z no depende de internet).
  4. Estados que el falso no produce desde la interfaz (`Pendiente` con «vuelve a probar», `Falló` + «Drive lleno» + Reintentar → `POST …/reintentar`, `Sin backup`, `REAUTORIZAR`, `sin_internet`, `cliente_rechazado`, la lista que no carga): con `page.route` sobre la respuesta de la API, sin agregar ganchos de prueba al backend. Incluye una secuencia en la que la misma fila pasa de «! Pendiente» a «✓ Subido» al recargarse la lista (CP-19 en pantalla). Las respuestas simuladas van tipadas con los tipos de `backupsApi.ts`. Esto reemplaza la «inyección sin red» de la Tanda D de `02-plan.md` y de `FRONTEND-PENDIENTE.md`: la cola sin red y la subida al volver ya están probadas contra el servicio real en Go (`TestZ_SinInternet_Offline_CP19`, `TestSubidor_VuelveInternet_Sube_CP19`).
- Capturas de los 11 estados a 1366×768 para comparar contra `almacen/render/Backup*.png`.

## Tandas
1. Lógica y API (`lib/`) con Vitest rojo → verde. `make test-frontend`.
2. Sección, modal y menú; e2e de la sección (solo esa spec); capturas y comparación lado a lado con un comparador aparte (`fable`). Cada diferencia se corrige o se lista para el Dueño.
3. F5 una sola vez: `make test`, `make lint`, `make test-e2e` completo.

## Revisores
revisor-alcance, revisor-caja (sección visible y mensajes), revisor-seguridad (formulario con el secreto de cliente y el PIN), comparación de diseño; verificador.

## Riesgos
- T-PC4-02 (otro carril) agrega «Usuarios» al mismo menú: zona `pantalla-configuracion` tomada por esta tarea; el conflicto, si aparece, es aditivo.
- El falso autoriza al 2.º sondeo: el e2e espera «Conectada» con el sondeo de 3 s (hasta ~10 s).
