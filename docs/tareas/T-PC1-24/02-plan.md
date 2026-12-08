# Plan — T-PC1-24 Pantalla de Configuración

Estado: aprobado por el Dueño (2026-12-08)

## Resumen
Enlace "Configuración" (sin tecla): flags, modo de impresión, comercio, impresora, genéricos 01–09, CUITs y cuentas Manual, atajos y PIN. Cada "Guardar" con cambios pide PIN y audita (sección, clave, antes, después). `impresion_*`, comercio e impresora al instante; el resto "Se aplica al reiniciar".

## Archivos
### Tanda 1: dominio y servicios (bajo `backend/internal/`)
- `shared/archivo/atomico.go` (nuevo): temporal, fsync, rename, 0644.
- `shared/flags/flags.go`: `Decodificar`, `Serializar`, `Catalogo()` (clave, etapa, editable, cuándo aplica).
- `shared/flags/vigente.go` (nuevo): valores en caliente (`atomic.Pointer`).
- `shared/atajos/atajos.go`: exportar `Validar` y `Serializar`.
- `hardware/servicio/{config,manejadores,etiquetas}.go`: decodificar/serializar y `FijarComercio`/`FijarConfig` con mutex.
- `pos/servicio/servicio.go`: `FijarImpresion(modo, def)` con mutex.
- `shared/usuarios/servicio.go`: `CambiarPINDueno(actual, nuevo)`, acción `PIN_DUENO_CAMBIADO` en la misma tx.
- `shared/configuracion/servicio.go` (nuevo): secciones (decodificar, validar, serializar, aplicar), diferencia, huella, PIN, escritura, auditoría.
- `catalogo/servicio/genericos.go`, `catalogo/adaptadores/usuarios/pin.go` (nuevos): genéricos con puerto `AutorizadorPIN`.
### Tanda 2: integración
- `shared/configuracion/http.go`, `catalogo/adaptadores/http/genericos.go` (nuevos).
- `shared/flags/http.go`: lee `Vigente`.
- `backend/cmd/server/{main,configuracion}.go`: armado y aviso WS `configuracion_cambiada`.
- `Makefile`, `frontend/e2e/servidor.sh`: copia de `config/` (no escribir en el repo).
### Tanda 3: pantalla (bajo `frontend/src/`)
- `views/Configuracion.svelte`, `stores/ruta.svelte.ts`, `App.svelte`: ruta `#/configuracion`.
- `components/configuracion/{Flags,Impresion,Comercio,Impresora,Genericos,Cuits,CuentasCobro,Atajos,PinDueno,ModalPIN}.svelte`.
- `lib/configuracionApi.ts`, `lib/cuentasApi.ts`, `teclado/capturaTecla.ts`, `views/CajaPC.svelte` (recarga features).

## Diseño
- Escritura: validar con las reglas de carga → sin cambios: `sin_cambios`, sin PIN → huella sha256 (409) → PIN (`PIN_RECHAZADO`) → temporal; en la tx auditar `CONFIGURACION_CAMBIADA` y rename; si falla el commit, restaurar → aplicar y avisar. Mutex por sección. El PIN nunca se registra.
- `pendiente_reinicio`: el GET compara el archivo con lo cargado al arrancar.
- Flags editables: `impresion_modo`, `impresion_default` (al instante); `fiado_enabled`, `agrupar_escaneos`, `lector_umbral_ms` (1–500), `mas_usados`, `redondeo_precio_multiplo_centavos`, `ia_module_enabled` (al reiniciar). El resto deshabilitado con su etapa (la del RF que lo usa).
- Atajos: `atajos.Validar` (CP-46); "Restaurar" guarda `PorDefecto()`.
- Genéricos: sin migración; baja = `activo=0`.
- API (`ProtegerOrigen` + `sesion.Exigir`): `GET /api/configuracion`; `PUT /api/configuracion/{flags|comercio|impresora|atajos}` `{huella, pin, ...}`; `POST .../atajos/restaurar`; `POST .../pin-dueno`; `GET|POST .../genericos`, `PUT .../genericos/{codigo}`, `POST .../genericos/{codigo}/baja`. CUITs y cuentas: rutas existentes.
- Sin estados, outbox ni dependencias nuevas.

## Plan de pruebas
Go `*_test.go` junto a cada paquete; `t.TempDir()`, impresora falsa.
- Tanda 1: escritura atómica; flags decodificar/catálogo/vigente (RNF-10, umbral 1–500); atajos validar (RF-27, CP-46); `CambiarPINDueno` (RF-26, RNF-04); guardar con PIN/auditoría/sin cambios/huella/falla (RN-21); comercio e impresora en caliente, golden (RF-39); `FijarImpresion` (RF-05, RF-47, HU-04); genéricos (RF-59, RN-17, RN-20).
- Tanda 2: API de configuración y genéricos (401, origen, 409); proceso: persiste al reiniciar, `pendiente_reinicio`, aviso WS, atajos guardar/restaurar (CP-46, RN-15).
- Tanda 3: Vitest `capturaTecla` (CP-46, lector RN-15) y `configuracionApi`; Playwright `e2e/configuracion.spec.ts`: Acepta (preguntar → siempre, PIN malo y bueno, cobro sin pregunta, persiste), flags deshabilitados y sin cambios, atajo prohibido, genérico, CUIT y cuenta.

## Verificación
`make test`, `make lint`, `make test-e2e`.

## Decisiones
ADR 0025 (escritura y auditoría, huella, instante/reinicio, editor de atajos que cambia ADR 0013, PIN, genéricos, copia de config). Sin propuestas al maestro.

## Revisores
alcance, verificador, seguridad, datos, caja, pagos (setter en el cobro).

## Fuera de alcance
Backups (PC1-25), actualización y primer arranque (PC1-26), cajeros (PC-4), certificados y topes (PC-3), MP (PC-2), `ia.json`, clave de Gemini, PIN olvidado, reiniciar desde la pantalla.

## Riesgos
Tamaño (si no entra, separar el editor de atajos como T-PC1-24b); `Serializar` cambia el formato del JSON; ventana entre rename y commit; atajo o umbral mal puesto (validación + Restaurar).
