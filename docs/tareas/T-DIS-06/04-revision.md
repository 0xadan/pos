# Revisión — T-DIS-06

Diff revisado: `573a1cc..f205551` (integración de carriles y API)
Revisores: alcance, seguridad, fiscal, caja · Ronda: 1 (F4) · Correcciones: commit «T-DIS-06: correcciones de la revisión (lector, PIN, secretos, reintentar)»

## Hallazgos consolidados
| # | Sev. | Archivo:línea | Hallazgo | Regla | Revisor | Resolución |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| 1 | IMPORTANTE | views/Clientes.svelte | Sin lector instalado: con ModalCliente o ModalCobroCuenta abiertos, una ráfaga se escribía en monto o nota y su Enter enviaba el cobro | RN-15 | caja | corregido: `instalarLector` como Facturación pendiente (error, aviso, campos restaurados). e2e `gestion-revision` «clientes» |
| 2 | IMPORTANTE | views/Productos.svelte:113 | En Aumento y Categorías la lectura se perdía en silencio; con «Quitar código» abierto llegaba al formulario de abajo | RN-15 | caja | corregido: error con sonido en Aumento/Categorías y con cualquier diálogo que no sea «Etiquetas pendientes»; alta y ficha sin modal siguen llenando el código. e2e «productos» |
| 3 | MENOR | productos/ModalEtiquetas.svelte:28, AumentoMasivo.svelte:235 | Solo Esc cerraba; Alt+V no; no respetaban a otro oyente | RN-15 | caja | corregido: `esTeclaVolver`/`teclaModal` y `teclaUsada`. Hallazgo nuevo al probar: el bloqueo de atajos (RNF-16) cancela Alt+V siempre, así que `defaultPrevented` lo descartaba en ModalPIN y MarcoGestion. `instalar.bloqueadaPorNavegador` + `volver.teclaUsada/usarTecla` lo distinguen. e2e «Alt+V» y «datos fiscales» |
| 4 | MENOR | gestion/MarcoGestion.svelte:38 | Esc con foco en un campo no hacía nada | ADR 0028 | caja | corregido: el primero suelta el campo, el segundo vuelve. e2e «Esc con el foco» |
| 5 | MENOR | configuracion/Balanza.svelte:49,53 | Filas de 38 px | ADR 0028 | caja | sin cambio: son `dt`/`dd` de solo texto, sin controles |
| 6 | IMPORTANTE | marco/VentanaPin.svelte | Con `pin_bloqueado` seguía dejando escribir y aceptar | RN-21 | seguridad | corregido: «Aceptar», teclado y campo deshabilitados con el mensaje; ✕/Esc/Alt+V cierran. Caja y gestión (`errorPinDe`). Vitest `ventanaPin`, `pinGestion`; e2e `gestion-diseno-d` «PIN bloqueado» |
| 7 | IMPORTANTE | configuracion/DatosFiscalesCuit.svelte | Certificado y clave pegados quedaban al cancelar el PIN o fallar | RNF-04 | seguridad | corregido: `olvidarSecretos` tras intentar cargar (bien, mal o cancelado) y al desmontar; también vacía los `input[type=file]` |
| 8 | MENOR | configuracion/ConexionMP.svelte | El token se borraba antes del PIN: cancelar obligaba a pegarlo de nuevo | RNF-04 | seguridad | corregido: se vacía al conectar bien o al cerrar; sigue sin bind, `password`, `autocomplete=off`. `cuentas-mp.spec` ajustada |
| 9 | MENOR | fiscal/servicio/reintentar.go | Muchos clics adelantaban cada falla: gastaban los intentos del outbox | ADR 0045 | fiscal | corregido: < 30 s desde el último intento → `200 EN_CURSO` sin tocar `proximo_intento` (deducido de `proximo_intento − Espera`). Prueba de tabla; 03-api.md §3 |
| 10 | MENOR | lib/pendientes.ts | «Se vuelve a probar ahora.» prometía algo que no siempre pasa (serie ocupada, EN_CURSO) | — | fiscal | corregido: textos sin «ahora» según la respuesta |
| 11 | MENOR | views/CobrosRecibidos.svelte:170 | Pausar varias cuentas: una falla a mitad no decía cuáles quedaron | RN-21 | fiscal | corregido: `textoCambioParcial` («Se pausó … 1 de 3 cuentas (…). Quedaron sin pausar: …»). Vitest y e2e |
| 12 | MENOR | CHANGELOG.md | Faltaba «Pausar o reanudar la facturación desde Cobros recibidos (pide PIN)» | alcance | alcance | agregado; **el Dueño lo confirma al cierre** |

## Veredictos
- revisor-alcance: APROBADO con el punto 12 a confirmar por el Dueño.
- revisor-seguridad, revisor-fiscal, revisor-caja: hallazgos corregidos; pendiente la suite completa de F5.
