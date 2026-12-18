# Cierre de etapa PC-4 (2026-12-15) — modo backend

Aprobado por el **Dueño delegado** (modo autónomo). Falta el OK del Dueño real.

## Criterio de la sección 9 (PC-4)
- ✅ Lo automatizable: tareas de backend de PC-4 cerradas (`cerrada salvo [Frontend]`), con sus escenarios `@PC-4` en Go.
- ⏳ [Persona], no bloquea: T-PC4-06 «Dos semanas sin StarPOS», app de Google Cloud de T-PC4-03 (`persona.md`) y T-PC3-10.
- ⏳ [Frontend]: las pantallas esperan `modo: diseno` y la aprobación del Dueño (`docs/tareas/FRONTEND-PENDIENTE.md`).

## Resultado
- Trazabilidad PC-4 (`trazabilidad.py --etapa PC-4`): 19/19 RF/RN cubiertos.
- En `main` (`4a6896a`): `make test` ✅ (Go: 94 paquetes con `ok` en `go test ./...`, Vitest 3669/3669, instalación y kit de agentes); `make lint` ✅ (vet, staticcheck, eslint, svelte-check 924 archivos, 0 errores, 0 avisos); `make test-e2e` ✅ en 3 partes (179 + 133 + 151), pero en dos corridas (partes 1 y 2 juntas, la 3 aparte) y con `caja-modos:298` intermitente por carga de otros carriles (`FIX-20261215-cierre-pc4/ESTADO.md`); repetir `make test-e2e` entero con la máquina libre en la validación final.
- Auditoría (`AUDITORIA-PC-4.md`): bloqueantes H1, H2 y H15 y importantes H3 y H4 corregidos; H5 y H9 corregidos; R1 y R2 (rendimiento) diferidos con condición a `docs/ideas.md`; menores H6–H8 y H10–H14 a la tarea «menores PC-3+PC-4».
- Rendimiento (`RENDIMIENTO-PC-4.md`): 0 bloqueantes (escaneo 15–25 ms, búsqueda 5 ms por nombre, arranque 244 ms, reposo 26 MB).
- Migraciones nuevas de la etapa hasta la 0040 (H4: `nota_turno.turno_origen_id`).

## Diferidos con condición
- R1: búsqueda por artículo con prefijo de un dígito (30–45 ms, límite 50): si en la PC del local pasa de 40 ms, mínimo de caracteres o tope de filas antes de instalar.
- R2: `ListarDeudores` sin paginar: paginar al diseñar la pantalla o si en el local pasa de 300 ms.

## Para la validación final (en la PC del local)
- Medir búsqueda, deudores, COMMIT con `synchronous=FULL` en HDD, RSS con ticket de 50 ítems y tamaño del build.
- Pasos [Persona] de T-PC4-03, T-PC4-06 y T-PC3-10.
- Decisiones del Dueño pendientes: sumar «menores PC-3+PC-4» al plan; propuesta 0036 (modelo de backup) y `operador_usuario_id` en 7.2; nombres `creada_por`/`hecha_por`/`dispositivo_id` de `nota_turno` (H4b).

## Confirmación del Dueño delegado
**VEREDICTO: APROBADO** (Dueño delegado, 2026-12-15). Corrió H1, H15 y H2 en el cierre, verificó la migración 0040 en `main` y el historial del maestro (solo propuestas aprobadas, v3.9). R1, R2 e I-menores diferidos con condición en `docs/ideas.md`. Tag `backend-pc-4` sobre el commit de este cierre. Falta el OK del Dueño real.


---

# Cierre completo de PC-4 con pantallas (2026-12-18)

## En corto
- Las pantallas de PC-4 ya están programadas: el cierre se rehízo entero (auditoría, cajero simulado, rendimiento, `make test`, `make lint` y la e2e entera).
- Quedó corregido el único hallazgo importante de la auditoría (H16): un Cajero que cambia el límite de fiado de un cliente ve ahora la ventana del PIN del Dueño.
- Falta decidir tuyo: el panel «PIN del Dueño» del cobro con fiado sobre el límite no tiene teclado en pantalla (solo se puede con teclado físico). Es pantalla de cobro, y el diseño del cobro lo aprobás vos.
- **Sin tag `etapa-pc-4`:** el CI de GitHub no arranca por facturación de la cuenta (no es código); por tu orden no se pone el tag sin CI. Con el CI andando: `git tag -a etapa-pc-4 -m "Cierre de PC-4"` sobre el commit de este cierre.
- Siguen tuyos los pasos [Persona]: T-PC4-03 (app de Google Cloud), T-PC4-06 (dos semanas sin StarPOS) y T-PC3-10.

## Resultado
- Trazabilidad PC-4: 19/19 RF/RN cubiertos. Tareas: 6/7 tildadas (T-PC4-03 `cerrada salvo [Persona]`).
- `make test` ✅ (Go 104 paquetes `ok`, Vitest 5995/5995 en 266 archivos, kit de agentes 77, salida 0) y `make lint` ✅ (svelte-check 1390 archivos, 0 errores y 0 avisos), corridos a las 08:34, antes del arreglo H16 (08:51). Después del arreglo corrió `make test-frontend` ✅ (Vitest, eslint y svelte-check); alcanza porque el arreglo es solo de frontend.
- `make test-e2e` entera: 846 pasan (297 + 268 + 281), 2 fallan, 5 no corrieron y 19 salteadas (876 pruebas). Las que fallaron son `publicar.spec.ts:232` y `caja-pesables-foto.spec.ts:116`; las 5 que no corrieron son 3 de `caja-pesables-foto` y 2 de `publicar`. Repetidas solas pasan: `publicar` 6/6 y `caja-pesables-foto` 5/5. Con el arreglo de H16 se sumó una spec (`operador-cajero` 9/9). El Dueño delegado vio además fallar `publicar.spec.ts:173` (portapapeles) en una corrida suya y pasar sola: es una spec de PC-5 que sale intermitente bajo carga; queda como corrección de estabilidad en «Para el Dueño».
- Auditoría (`AUDITORIA-PC-4.md`, H16–H22): 0 bloqueantes; H16 importante corregido; H20 corregido en los ADR 0051/0052; H17–H19, H21 y H22 menores quedan anotados. Dos decisiones del Dueño siguen abiertas (H22: avisos de salud a mitad del turno y un Z sin Drive).
- Cajero simulado: 0 bloqueantes. Importante: PIN del cobro sin teclado en pantalla (ADR 0028) → al Dueño (cobro). Menores: la cancelación de ticket no entra en el informe de control (¿es lo querido?), texto «El descuento pide el PIN del Dueño» con el Dueño ya verificado, sin aviso con una etiqueta de balanza de $99.999, y sin teclado en pantalla en el conteo de billetes.
- Rendimiento (`RENDIMIENTO-PC-4.md`): sin bloqueantes; escaneo 7,5 ms, búsqueda 15 ms, arranque ~100 ms, reposo 32 MB. R1 cerrado (13 ms). R2 (`ListarDeudores`) sigue sin paginar: 51 ms con 8.000 filas, 484 ms con 100.000: sigue diferido con su condición. N1: pico de 72 MB al emparejar con el PIN (Argon2id), bajo 100 MB.

## Confirmación del Dueño delegado
**VEREDICTO: APROBADO** (Dueño delegado, 2026-12-18, tras una vuelta de CAMBIOS que pidió solo corregir las cifras de este documento). 0 bloqueantes; H16 corregido con prueba (comprobó `clientesApi.test.ts` 18/18 y `operador-cajero` 9/9); los diferidos (PIN del cobro sin teclado en pantalla, R2, N1) no tocan dinero, cobros duplicados, facturas ni permisos. Maestro intacto. Tag `etapa-pc-4` sin poner por el CI de GitHub (orden del Dueño del 2026-12-18).
