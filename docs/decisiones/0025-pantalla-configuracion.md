# 0025 — Pantalla de Configuración: escritura, auditoría, atajos y genéricos

- Estado: aceptada (2026-12-08)
- Tarea: T-PC1-24
- Requisitos: RF-05, RF-07, RF-26, RF-27, RF-39, RF-47, RF-59, RN-15, RN-16, RN-17, RN-20, RN-21, RNF-04, RNF-05, RNF-10, HU-04, CP-46; documento maestro §10.1, §10.5 y §11

## Contexto
El documento maestro (§11) pide una pantalla para editar la configuración vigente. Hasta T-PC1-23 la configuración se cambiaba a mano en `config/` y las altas de CUITs y cuentas solo existían por API. ADR 0013 dejaba el editor de atajos fuera de PC-1; el plan de la tarea lo incluye.

Hubo que decidir cuándo rige cada cambio, cómo se escribe el archivo sin dejarlo a medias, qué se audita, qué pasa con los flags de etapas futuras, cómo se protegen los genéricos y los atajos, y cómo se evita que la pantalla de desarrollo y las pruebas toquen `config/` del repositorio.

## Opciones
| Tema | Opción A (elegida) | Opción B (descartada) | Por qué |
| :--- | :--- | :--- | :--- |
| Momento de aplicación | `impresion_*`, comercio e impresora al instante; el resto (flags, atajos, umbral) al reiniciar, con aviso | Todo al instante, o todo al reiniciar | Cambiar la impresión en caliente es lo que necesita la caja; los demás flags se inyectan en varios servicios al arrancar y en caliente agrandaba la tarea |
| Escritura y auditoría | Temporal con fsync, rename dentro de la transacción y auditoría en la misma tx; si el commit falla, se restaura el archivo anterior | Escribir y después auditar | Un cambio sin rastro no es aceptable (RN-21); una falla de auditoría no deja el archivo cambiado |
| Conflicto entre pantallas | Huella sha256 del archivo. Si no coincide: 409 y se vuelve a cargar | Guardar a ciegas (último que guarda gana) | Evita pisar un cambio hecho desde otra pantalla |
| Guardar sin cambios | Se decide en la pantalla (sin pedido ni PIN); el backend lo valida igual | Pedir PIN siempre | Sin cambios no hay nada que autorizar ni que auditar |
| Auditoría por cambio | `CONFIGURACION_CAMBIADA` con sección, clave, valor anterior y nuevo. El PIN nunca se registra | Un registro por guardado sin detalle | Permite saber qué se cambió (RN-21) sin guardar secretos (RNF-04) |
| Flags de etapas futuras | Se muestran, deshabilitados, con la etapa del RF que los usa | Ocultarlos | El Dueño ve lo que viene, y no se editan efectos que todavía no existen |
| Atajos | Editor con `atajos.Validar` (las mismas reglas del arranque), aplica al reiniciar, botón **Restaurar** (guarda `PorDefecto()`) | Solo lectura | Pedido del Dueño; cambia la línea de ADR 0013 (ver abajo) |
| Umbral del lector | Desde la pantalla, de 20 a 100 ms, solo al guardar un valor distinto. El arranque y `GET /api/caja/teclado` siguen con 1–500 | Mismo rango en todos lados | Decisión del Dueño (hallazgo 5 de la revisión): un valor fuera de 20–100 deja la caja difícil de operar. El arranque no se cambia para no rechazar archivos que hoy son válidos |
| PIN del Dueño | Cambio con PIN actual y nuevo dos veces, en el mismo formulario (`PIN_DUENO_CAMBIADO` en la misma tx) | Usar el modal de PIN | El modal pide el PIN y no el cambio |
| Genéricos `01`–`09` | Editar nombre, categoría y margen; alta (07–09) y baja (`activo = 0`), con PIN en Configuración. Sin migración | Editarlos solo en Productos | Decisión del Dueño. Desde Productos se siguen editando sin PIN (ver consecuencias) |
| CUIT en cuentas | CUIT bloqueado al editar en pantalla; el backend rechaza cambiarlo si la cuenta tiene cobros (`ErrCuentaConCobros`, RN-16) | Permitir el cambio | Una cuenta con cobros no puede pasar a otro CUIT emisor |
| Copia de `config/` en dev y e2e | `make dev-config` copia `config/*.json` a `.dev-data/config` sin pisar archivos existentes. `servidor.sh` copia a una carpeta temporal y fuerza `redondeo_precio_multiplo_centavos` en 0 en la copia | Escribir en `config/` del repositorio | La pantalla escribe archivos; el repositorio no se toca ni en desarrollo ni en pruebas. El redondeo en 0 mantiene los escenarios de precios de las pruebas e2e existentes |

## Decisión
1. **Ruta y API** (`ProtegerOrigen` y `sesion.Exigir`): `GET /api/configuracion`; `PUT /api/configuracion/{flags|comercio|impresora|atajos}` con `{huella, pin, ...}`; `POST /api/configuracion/atajos/restaurar`; `POST /api/configuracion/pin-dueno`; genéricos en `GET|POST /api/configuracion/genericos`, `PUT /api/configuracion/genericos/{codigo}` y `POST /api/configuracion/genericos/{codigo}/baja`. CUITs y cuentas usan las rutas de ADR 0024.
2. **Escritura** (`shared/configuracion`): valida con las reglas de carga; si no hay cambios responde `sin_cambios`; si la huella no coincide, 409; pide el PIN (`PIN_RECHAZADO` si es incorrecto); escribe el temporal antes de la transacción; dentro de la transacción registra `CONFIGURACION_CAMBIADA` por cambio y hace el rename. Si el commit falla, restaura el archivo anterior. Un mutex por sección.
3. **Aplicación:** `impresion_modo` e `impresion_default` se fijan en el servicio de la caja (`FijarImpresion`). Comercio e impresora se fijan en `hardware`. Si el cambio no se pudo aplicar en caliente, queda para el reinicio y se avisa. `pendiente_reinicio` compara el archivo con lo cargado al arrancar.
4. **Flags editables:** `impresion_modo`, `impresion_default` (instante); `fiado_enabled`, `agrupar_escaneos`, `lector_umbral_ms`, `mas_usados`, `redondeo_precio_multiplo_centavos`, `ia_module_enabled` (reinicio). El resto se muestra con su etapa: `politica_facturacion`, `arca_*`, `monotributo_alerta_pct`, `multi_cuit_enabled`, `pendiente_cae_alerta_horas`, `cert_arca_alerta_dias` (PC-3); `terminales`, `mp_*`, `transferencia_ventana` (PC-2); `balanza_*` (PC-4, `balanza_serie_enabled` incluido); `pin_intentos_max` (PC-4); `visor_cliente_enabled`, `alerta_costo_pb` (PC-5); `stock_control_global`, `listas_precios_enabled`, `reparto_enabled`, `precio_desactualizado_dias` (PC-6). Esa asignación sigue el RF que usa cada flag.
5. **Atajos:** `PUT` valida con `atajos.Validar`, que son las mismas reglas que al arrancar (ADR 0013). Un atajo prohibido (fijo, eliminado, reservado o bloqueado) se rechaza antes de escribir.
6. **Umbral:** entre 20 y 100 ms al guardar un valor distinto del actual (`shared/configuracion/secciones.go`). El rango de 1 a 500 de la carga no cambia.
7. **Genéricos:** sin migración. La baja es `activo = 0`. Cada cambio de un genérico se audita en la misma transacción (`CONFIGURACION_CAMBIADA`, con el valor anterior y el nuevo). Los genéricos no mandan aviso WS.
8. **Auditoría y secretos:** el PIN del Dueño nunca entra en logs ni en la auditoría (RNF-04). Cambiar el PIN audita `PIN_DUENO_CAMBIADO` en la misma transacción.
9. **Copia de `config/`:** `make dev-config` (la llaman `dev`, `dev-backend` y `dev-pin`) copia los `.json` a `.dev-data/config` una sola vez. `frontend/e2e/servidor.sh` usa una carpeta temporal con la misma copia.

## Consecuencias
- Sin dependencias nuevas, sin migración, sin estados nuevos, sin outbox y sin cambios en el dinero.
- **Ventana entre rename y commit.** Si el proceso se corta después del rename y antes del commit, el archivo queda con el valor nuevo sin la auditoría. La restauración ante un fallo del commit está implementada pero **sin prueba**: no hay costura para provocar el fallo. Se acepta; lo cubre el rename dentro de la misma transacción.
- **Auditoría de `ModificarCuenta` sin valor anterior.** El registro de la modificación de un CUIT guarda CUIT, razón social y `accion: modificacion`, sin el valor anterior. Lo mismo vale para la modificación de una cuenta de cobro. Se acepta (hallazgo 15 de la revisión) hasta que una tarea pida el antes y el después en cuentas.
- **Genéricos desde Productos sin PIN.** Por decisión del Dueño, Productos sigue editando nombre, categoría y margen de los genéricos sin PIN (hallazgo 1). La pantalla de Configuración sí pide PIN para los mismos campos.
- **Atajos y arranque.** Un `config/atajos.json` que el programa no acepta impide arrancar (ADR 0013). Si una versión futura suma teclas prohibidas, el archivo inválido hay que corregirlo a mano o borrarlo: sin él, el programa usa las teclas por defecto. Por eso la pantalla no sirve para corregir un archivo que no arranca.
- **Copia de desarrollo.** `.dev-data/config` no suma claves nuevas de `config/`: si `config/` agrega una clave, hay que borrar el archivo de `.dev-data/config` o agregarla a mano.
- **Asignación de etapas.** La etapa de cada flag futuro sale del RF que lo usa. Algunas asignaciones (`listas_precios_enabled` y `reparto_enabled` en PC-6, `balanza_serie_enabled` en PC-4) son criterio de implementación y se revisan al llegar a esa etapa.
- **Umbral en dos rangos.** La pantalla acepta 20–100 ms y la carga acepta 1–500. Un valor de 1 a 19 o de 101 a 500 entra al archivo a mano y se usa igual.
- **Atajos y ADR 0013.** Se reemplaza la línea de la sección Consecuencias de ADR 0013 que decía que no hay edición desde la pantalla (ver la nota agregada en ese ADR).
- **Cambios en `CLAUDE.md`:** ninguno. Las reglas de `config/` (valores por defecto en el repositorio, vigentes en `/var/lib/pos/config/`) y las de teclado siguen valiendo. No se regenera ningún adaptador.

## Cómo se revierte
1. Quitar las rutas de `/api/configuracion`, `/api/caja/genericos` y el enlace `#/configuracion` (`cmd/server`, `frontend/src/views/Configuracion.svelte`, `components/configuracion/`).
2. Los archivos de `config/` siguen siendo JSON válido y se leen igual al arrancar; no hay que restaurarlos.
3. Volver a ADR 0013 para la edición de atajos (cambiar `config/atajos.json` a mano y reiniciar).
4. No hay migraciones que deshacer.
