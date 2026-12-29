# Implementación — T-AND1-01

## Tanda 1: dominio (2026-12-29)
**Hecho:** configuración de la entrada remota, control de origen y Funnel, código de vinculación, alta, lista y baja de celulares, operador y llave del Dueño, lista de rutas del celular y filtro de avisos. Sin migración y sin tocar `cmd/server`.

**Rojo previo:** con las firmas vacías, las pruebas fallaban por aserción; en `sesion`, por un panic de la ayuda `otroCodigo` sobre el código vacío.

**Resultado**
- `go test ./...`: 137 paquetes, 95 en verde, 40 sin pruebas y 2 con falla (`usuarios` y `permisos`). La de `usuarios` se corrigió después y ese paquete se volvió a correr solo con `-run 'Celular|CambiarOperador|Exento'`: en verde.
- Con `-race`: `config`, `servidor` y `sesion` completos; en `usuarios`, `permisos` y `tiemporeal`, solo las pruebas nuevas. `cmd/server` y `usuarios` completo no se terminaron con `-race`.
- En rojo a propósito hasta la tanda 2: `TestVedadas_Dispositivos`.

**Pruebas corregidas**
- `sesion/entrada_celular_test.go`: una condición que `go vet` rechazaba; comprueba lo mismo.
- `usuarios/celular_test.go`, `TestCelular_PINMaloYBloqueo`: esperaba el bloqueo en el quinto PIN malo. El quinto da «incorrecto» y deja bloqueado (ADR 0052 y `TestCambiarOperador_BloqueaAlElegido`). Ahora comprueba además que el PIN correcto no entra.

**Decisiones fuera del plan**
- El origen remoto se rechaza también con mayúsculas o con `:443` escrito: nunca coincidiría con lo que manda el navegador.
- `RequierePIN` no vuelve a anotar a un Dueño ya verificado, para no quitarle el vencimiento en el celular.
- `DISPOSITIVO_VINCULADO` queda a nombre del Dueño, con el celular nuevo como dispositivo.
- El nombre se compara contra todos los dispositivos activos, también el visor.

**Pasa a la tanda 2:** entradas de `Vedadas` y `Permitidas`; cortar el WebSocket al cambiar de persona, salir, dar de baja a la persona y vencer los 15 minutos.

## Tandas 3 y 4: pruebas en rojo (2026-12-29, qa-pruebas)
| Prueba | Rojo hoy por |
| :--- | :--- |
| `instalacion_test.sh`, 5 bloques `test_celulares_*` | falta `configurar-celulares.sh` (pasan contra un guion de mentira) |
| `generar_test.py`, 6 de 24 | falta la columna «Celular», el «Destino» de cada aviso y `AvisosSoloCaja` |
| `dispositivosApi.test.ts`, `celular/lib/{apiCelular,estado,enlace,inactividad,actualizacion}` | no existe el módulo |
| `celular/lib/manifest.test.ts` | faltan el manifest y los íconos |
| `gestion.test.ts`, `gestion.configuracion.test.ts` | falta la sección «Dispositivos» |
| `e2e/dispositivos.spec.ts` | sin correr (solo eslint y tipos) |

`e2e/servidor.sh` enciende la entrada de celulares en el puerto de la caja + 100.

## Tanda 4: app del celular (2026-12-29)
**Hecho:** `celular.html`, `public/celular/`, `src/celular/`, dos entradas con manifest de Vite, `make dev-celular`. `make test-frontend` en verde (7592 pruebas). Sin correr Playwright.

**Fuera de la tabla del plan:** `lib/ws.ts` suma `alSaludo` (la versión del «hola»); `app.css` excluye `celular/` de Tailwind.

**Desvíos de las láminas**
- «Cajero» siempre (no hay dato para «Cajera»).
- «Pasaron 15 minutos sin usar la app.» no sale al reabrir la app cerrada.
- «Vinculado» sale de lo guardado en el celular (la API no lo da); sin dato, no se muestra.
- Sin lámina: aviso «Hay una versión nueva. · Actualizar» y error al cargar las personas («Probar de nuevo»).

**Peso de la caja (JS):** 1.076.912 B con una sola entrada y 1.080.190 B con dos (+3,3 kB; +2 kB con gzip).

**Pasa a la tanda 5:** `docs/sistema/` (`frontend/celular.md`, `make dev-celular`).

## Tanda 2: integración (2026-12-29)
**Hecho:** rutas de la PC y del celular, segundo listener, app y `sw.js`, desvinculación al restaurar, textos de auditoría, renglón 14 del diagnóstico, `rsc.io/qr v0.2.0` y los tres datos de las láminas. Sin migración.

**Cortes del WebSocket:** el servicio de usuarios avisa (`AlCambiarCelular` → `difusor.CerrarDispositivo`) al cambiar de persona, salir, dar de baja a la persona o ver vencido al Dueño; un reloj de 1 s llama a `VencerCelulares` solo con la entrada abierta.

**Decisiones fuera del plan**
- El PIN de Dispositivos no deja al Dueño verificado en la caja (`Solicitud.SoloEstaAccion`): si no, pedir un código cambiaba el operador de la caja.
- La baja quedó como el resto de la PC (ADR 0133): no vuelve a pedir el PIN que el Dueño ya puso. La primera versión lo exigía y la pantalla lo ocultaba: habría fallado. Lo cubre `TestDispositivos_BajaConElDuenoVerificado`.
- El diagnóstico en pantalla muestra «Celulares» solo si está configurado o caído.
- `celulares_desvinculados` se omite si es 0.
- `informe_fallas.txt` no cambia: su caso no llega al renglón 14.

**Pruebas corregidas:** `TestCelular_Baja_CP104` pedía la auditoría sin período (`desde` y `hasta` son obligatorios).

**Agregado durante la tanda:** `intentos_restantes`, `caja` y `codigo_anulado_por_errores`; `sw.js` atiende `{tipo:'activar'}`; `tiemporeal.AvisosSoloCaja`.

**Resultado**
- `gofmt` y `go vet ./...` limpios; sin etiquetas `go:build tanda2`.
- Sin `-race`, partido por el tiempo y la carga: `internal/shared`, el resto de `internal/` (`pos/servicio` aparte, 464 s) y `cmd/server` en verde.
- Con `-race`, solo las pruebas nuevas de vincular, baja, avisos y cortes: en verde.
- Vitest: solo `auditoriaVista.test.ts` (31 en verde). Sin `make lint`, Playwright ni `docs/sistema/` (tanda 5).
- `POS_ORIGEN_REMOTO` de `e2e/servidor.sh`: comprobado leyendo `config.go`; el arranque de prueba del binario quedó sin permiso.

## Tandas 3 y 4: pantallas (2026-12-29)
- **PC:** `Dispositivos.svelte` y `dispositivosApi.ts`. `e2e/dispositivos.spec.ts`: 10 de 10 contra el servidor de verdad. Margen del QR de 4 cuadros (la lámina tenía 2).
- **Celular:** `celular.html` y `src/celular/`. Corregido: `ws.ts` declaraba `alSaludo` y no lo llamaba. Dos láminas sumadas (versión nueva y lista que no cargó).
- **Peso del JS de la caja:** de 330.614 a 332.656 bytes con gzip, medido por dev-frontend.

## Tanda 3: instalación y documentación generada (2026-12-29)
- `configurar-celulares.sh` y el runbook `celulares-tailscale.md`. Además del plan: corta con el 443 ocupado o sin certificados HTTPS, y si falla a mitad vuelve a como estaba.
- `generar.py`: columnas «Celular» (rutas) y «Destino» (avisos); un aviso sin destino corta.
- **Prueba corregida:** `test_ruta_nueva_sin_clasificar_se_ve` renombraba la ruta y no el mapa del celular de ejemplo.
- `instalacion_test.sh`: 17 de 18. `test_volver_atras_y_restaurar_pc_nueva` falló porque `/tmp` llegó a su cuota de disco; sola y con `TMPDIR=/var/tmp` pasa.
- Solo se comprueba con Tailscale de verdad: `CertDomains` vacío sin HTTPS, `serve … off` y `--set-path=/ off`, qué hace `serve` si falta habilitar algo, y que el usuario `pos` pueda leer el estado.

## Tanda 5: recorrido del celular (2026-12-29)
- `e2e/celular.spec.ts`: 16 pruebas. Con `dispositivos.spec.ts`, 26 de 26.
- **Corregido:** el foco no se veía en los renglones con borde recortado («Instalar la app» y la lista de personas), y «Sin conexión con el local» salía dos veces si la lista no cargaba.
- **No se puede probar así:** cámara e instalación en un celular real, WebSocket y certificado por Tailscale, cookie `__Host-` en el navegador (cubierta en Go) y el cambio entre dos versiones reales de la app.
- **Distinto del supuesto P7:** Compras muestra lo mismo al Dueño y al Cajero; «solo Faltantes» para el Cajero no está en las láminas aprobadas y queda para cuando la sección tenga contenido.

## Correcciones de la ronda 1 de F4 (2026-12-29)
- **Servidor:** `usuarios/pin_celular.go` (cuenta, bloqueo y turno del PIN en celulares), llave atada al `pin_hash`, candado propio `mcel`, Funnel en `Foreground`, `--peers=false`.
- **Decisiones:** con el turno tomado, el intento cuenta aunque el celular corte; mientras se escribe el cambio de persona ese celular queda sin Dueño, y si falla sigue así; si el tic no puede leer la base, saca a los Dueños de los celulares.
- **Pantallas:** ver los hallazgos 10 a 20 de `04-revision.md`.

## Ronda 2 de revisión
- `pin_celular.go`: un PIN malo se cuenta antes de escribir la auditoría.
- App: vencer o la baja con la guía de instalación abierta deja bien el botón Atrás; un QR leído con la pantalla abierta pasa el foco al nombre.
- Dispositivos: con la baja fallida, el lector también avisa.
- Pruebas: `celular_pin_carrera_test.go` y cuatro bloques en `instalacion_test.sh`. Más plazo para el arranque de las pruebas de `cmd/server`.
