# 0079 — Clave de la IA y asistente desde la pantalla de Configuración

- Estado: aceptada (Dueño, 2026-12-18: «Asistente no puedo configurar»; T-DIS-16 sumada al plan sin parada de plan ni de diseño).
- Tarea: T-DIS-16
- Requisitos: RF-82 (asistente; necesita `ia_module_enabled` y `asistente_enabled`), RN-21 (PIN del Dueño y `LOG_AUDITORIA`), RNF-04 (secretos cifrados, nunca en la API ni en logs). Relacionadas: T-PC1-07 (clave de la IA), ADR 0058/0059 (asistente), ADR 0029 y 0037 (otros secretos por pantalla).

## Contexto
El Dueño no podía prender el asistente: `asistente_enabled` es editable en el backend (`shared/flags/catalogo.go`, `AplicaReinicio`), pero «Asistente e IA» solo dibujaba `ia_module_enabled`. La clave de Gemini solo se cargaba por terminal (`pos-server llm-clave`). Además, en «Caja y teclas» y «Cuentas de cobro» las tarjetas de llaves que vinieron de «Opciones» (T-DIS-10) quedaban arriba del título de la sección.

Al revisar el backend: T-PC1-07 ya expone la clave por la API, con el mismo servicio que la terminal:
- `GET /api/ia/estado` → `{habilitada, clave: "configurada"|"falta"|"danada", modelo, lote}` (nunca la clave).
- `PUT /api/ia/clave` `{clave, pin}` → 204. `POST /api/ia/clave/borrar` `{pin}` → 204.
- Ambas llaman a `compras_ia/servicio.GuardarClave` / `BorrarClave`, las mismas que `llm-clave`: `dominio.ValidarClave` (1 a 256 bytes ASCII visibles, sin espacios), PIN del Dueño con `RequierePIN` (acción `CONFIGURACION_CAMBIADA`), cifrado AES-256-GCM con la clave de datos y el mismo propósito/AAD (`llm.clave_api`), y auditoría `CONFIGURACION_CAMBIADA` con detalle `{ajuste: "ia_clave", operacion: cargada|reemplazada|borrada, origen: api|terminal}`. Los campos van como `registro.Secreto` (el log los tapa) y el error de decodificación no se registra.
- Cada uso de la IA (asistente, boleta, lista, fondo, categorización) lee la clave de la base en el momento.

## Opciones
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. Endpoints nuevos en otro módulo (como las cuentas de cobro) | Simetría con ADR 0029 | Duplica rutas que ya existen, con su validación, PIN y auditoría |
| B. La pantalla usa las rutas de T-PC1-07 | Cero código nuevo en el backend; una sola función de guardado y borrado para terminal y pantalla; ya probadas | Ninguno relevante |

## Decisión
Opción B.
1. **Backend sin cambios de código.** Se suman pruebas de integración con el servicio de usuarios real (`compras_ia/adaptadores/http/clave_pantalla_test.go`): sin PIN y PIN vacío → 400 `pin_formato`; PIN mal → 403 `pin_incorrecto`; clave solo en la URL → 400 `clave_invalida` (la clave nunca se lee de la URL); carga, cambio y borrado → 204 con auditoría `cargada/api`, `reemplazada/api`, `borrada/api`; sin sesión de dispositivo → 500 sin guardar ni auditar; la clave no aparece en respuestas, log ni `log_auditoria`.
2. **Recarga en caliente, sin aviso de reinicio para la clave:** como cada uso lee la clave de la base, cargarla, cambiarla o borrarla rige en el próximo pedido. No se toca el adaptador de Gemini.
3. **Pantalla** (`configuracion/AsistenteIA.svelte` + `ClaveIA.svelte`, cliente `lib/iaApi.ts`):
   - Casilla «Asistente de consultas» (`asistente_enabled`) junto a «Ayuda con IA», con el mismo «Guardar · PIN» (`guardarSeccion`, PUT `/api/configuracion/flags`) y el aviso «Se aplica al reiniciar el programa.» que ya muestran las llaves `AplicaReinicio`. Con «Ayuda con IA» desmarcada, la nota «El asistente necesita también la «Ayuda con IA» prendida.».
   - Tarjeta «Clave de la IA», **solo con el Dueño** (rol `DUENO`, como «Frase del backup»): insignia «✓ Clave cargada», «✕ Sin clave» o «! No se puede leer» (nunca el valor, ni parcial) y «Cargar clave» / «Cambiar clave» / «Borrar clave», cada una con la ventanita del PIN del Dueño.
   - La clave se escribe en un campo `type="password"`, `autocomplete="off"`, que se vacía al enviar (antes de pedir el PIN) y al salir de la sección; viaja solo en el cuerpo del PUT; no va a ningún store ni a `localStorage`.
4. **Orden:** en «Caja y teclas» y «Cuentas de cobro» la tarjeta de llaves («Lector y búsqueda», «Cobro con Mercado Pago») va debajo del contenido principal, con el título de la sección arriba.
5. **Sin «Probar clave»:** quedaría una llamada a Gemini nueva fuera de los usos permitidos por CLAUDE.md (Red); el primer uso real ya informa una clave mala. Se puede sumar con otra decisión.

## Consecuencias
- `CLAUDE.md` (stack y Secretos) dice que el asistente tiene sus llaves «apagadas por defecto» y no menciona la carga de la clave por pantalla; la API ya existía desde T-PC1-07, así que no cambia ninguna regla. Si el Dueño quiere, se agrega una línea: «la clave de la IA se carga por terminal (`pos-server llm-clave`) o desde Configuración › Asistente e IA (ADR 0079)».
- Sin migraciones, sin dependencias nuevas, sin consultas nuevas a Gemini.
- Se revierte quitando la tarjeta: las rutas siguen siendo las de T-PC1-07.

## Enmienda (2026-12-27, auditoría B-105)

Cargar, cambiar o borrar la clave sin PIN (o con el PIN vacío) responde 409 `pin_requerido`, no 400 `pin_formato` (enmienda de ADR 0133).
