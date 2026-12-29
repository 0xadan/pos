# Estado — T-AND1-01 PWA instalable por Tailscale

| Campo | Valor |
| :--- | :--- |
| Fase actual | F7 — cerrada salvo [Persona] |
| Próximo paso | Ver «Para seguir en otra sesión», al final |
| Plan aprobado | sí (Dueño, 2026-12-29) |
| Commit base | eecead74b09087e3c52355bb292f773e429fe73e |
| Etapa | AND-1 |
| Marcas | [Persona]: instalar Tailscale en la PC y en un celular real, y abrir la app instalada |
| Riesgo | alto (red, sesión, permisos) |
| Diseño | aprobado (Dueño, 2026-12-29), con un pedido: sin texto explicativo repetido |
| Revisores previstos | alcance, verificador, seguridad, datos, pruebas, caja, disenador |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- (Dueño, 2026-12-29) Seguir aunque T-PC4-03, T-PC5-03, T-PC6-18, T-PC6-21 y T-PC6-08 estén sin tildar: solo les falta la parte [Persona].
- (Dueño, 2026-12-29) Orden nuevo: después de T-AND1-02 van T-AND2-01 y T-AND2-04, antes que el asistente.
- (Dueño, 2026-12-29) Lo que no tenga lámina se dibuja y lo aprueba el Dueño antes de programar.
- El código para vincular vence a los 10 minutos (RF-23); el «5 minutos» de `docs/diseno/android/02-app-flow.md` está viejo.
- La app tiene que abrir con la PC apagada (sin datos todavía: la copia es T-AND2-01). Va en esta tarea.
- Al cobrar, el celular manda siempre `venta_id` y `total_centavos` (`docs/sistema/modulos/pos-cobro.md`). Se programa en T-AND1-02.
- `SIM-20261228`, `SIM-20261229` y `propuestas-2026-12-29` son del Dueño: no se borran ni se suman a un commit.

- (Dueño, 2026-12-29, Parada 1) HTTPS con `tailscale serve` hacia un segundo listener en 127.0.0.1, tratado siempre como remoto (`01b-investigacion.md`). El backend sigue solo en loopback: pide una propuesta para RNF-04.
- (Dueño, 2026-12-29, Parada 1) Supuestos P3 a P11 de `01-analisis.md`; P1 = opción b (el PIN del Dueño se vuelve a pedir al cerrar la app o tras 15 minutos sin uso).

- (Dueño, 2026-12-29, Parada 1) Diseño: el QR lo lee la cámara del teléfono (sin botón de escanear en «Vincular»); lista y baja solo en la PC; un solo botón «Cambiar de persona»; cerrar la ventana del código lo anula (pide una ruta más que las del plan).
- (Dueño, 2026-12-29, Parada 1) «Sí, decidí vos»: PIN del Dueño de 15 minutos en el celular, restaurar desvincula, `rsc.io/qr` v0.2.0, propuestas 0170 y 0171. Tailscale pago: se contrata recién al usarlo en el local.
- Textos finales de pantalla: los de las láminas recortadas. Nombre repetido: «Ya hay un celular con ese nombre. Poné otro.» (contrato). Código anulado por errores: mismo aviso que el vencido.
- (Dueño, 2026-12-29) Pantallas sin texto explicativo redundante: cada cosa una vez y corta.

## Láminas que faltaban
- PC: Configuración › Dispositivos (lista, código con QR, baja con PIN).
- Celular: código vencido o usado, celular dado de baja, sin conexión al abrir, invitación a instalar.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-29 | Claude Code | F0 | Revisión previa pedida por el Dueño: huecos del corte de luz (propuesta 0170) y láminas faltantes |
| 2026-12-29 | analista-requisitos | F1 | `01-analisis.md`: 8 hallazgos del código; el más grave, un celular recién vinculado operaría como Dueño sin PIN |
| 2026-12-29 | investigador-apis | F1 | `01b-investigacion.md`: `tailscale serve` recomendado; el plan gratis de Tailscale dice ser para uso no comercial |
| 2026-12-29 | arquitecto | F2 | `02-plan.md`: sin migración, segundo puerto local para los celulares, 5 tandas |
| 2026-12-29 | disenador | F2 | Láminas dibujadas: 7 estados en la PC, 13 en el celular; correcciones pedidas |
| 2026-12-29 | Claude Code | F2 | Propuesta 0171 escrita |
| 2026-12-29 | qa-pruebas | F2 | Plan de pruebas en `02-plan.md`; cinco puntos flojos del plan corregidos |
| 2026-12-29 | Claude Code | F2 | Parada 1 presentada; sin código ni commit |
| 2026-12-29 | Dueño | F2 | Plan, láminas y propuestas aprobados. Maestro v3.47 aplicado, sin commit |
| 2026-12-29 | disenador, Claude Code | F3 | Textos recortados; 13 láminas sumadas al lienzo «POS en el celular» y una reemplazada. Las de la PC quedan en `propuestas-2026-12-29-dispositivos` |
| 2026-12-29 | qa-pruebas | F3 | Pruebas de la tanda 1 escritas. En rojo por símbolos que faltan; solo `TestEntradaLocal_RechazaPWA` se vio fallar por aserción |
| 2026-12-29 | Claude Code | F3 | Lanzados dev-backend (tanda 1) y qa-pruebas (tanda 2). `Vedadas` y `Permitidas` nuevas pasan a la tanda 2; hasta entonces `TestVedadas_Dispositivos` queda en rojo. Las pruebas de la tanda 2 llevan `//go:build tanda2`: hay que sacarla al programarla |
| 2026-12-29 | qa-pruebas | F3 | Pruebas de la tanda 2 escritas (`tanda2`), sin compilar todavía contra código. Rótulos: «Celular vinculado» y «Celular dado de baja». Diagnóstico pasa de 13 a 14 renglones. **Sin prueba:** el corte del WebSocket a los 15 minutos (pedirlo en la tanda 2, con `reloj.Falso`) y el contenido del manifest (tanda 4) |
| 2026-12-29 | Claude Code | F3 | Tanda 1 leída entera por el orquestador, sin objeciones; pruebas finales corriendo. Para la tanda 2: cortar el WebSocket al vencer los 15 minutos, al salir y al cambiar de persona |
| 2026-12-29 | dev-backend, Claude Code | F3 | Tanda 1 cerrada (`03-implementacion.md`). En rojo a propósito: `TestVedadas_Dispositivos` |
| 2026-12-29 | Claude Code | F3 | Lanzados dev-backend (tanda 2) y qa-pruebas (tandas 3 y 4) |
| 2026-12-29 | qa-pruebas, Claude Code | F3 | Pruebas de las tandas 3 y 4 en rojo. Siete diferencias entre láminas y contrato resueltas: tres datos nuevos en la API (en `02-plan.md`) y dos textos de 04c alineados. Al cerrar la tanda 2, repetir `instalacion_test.sh`: `test_volver_atras_y_restaurar_pc_nueva` falló una vez con el backend a medio editar |
| 2026-12-29 | dev-frontend, Claude Code | F3 | Pantalla Dispositivos programada contra el contrato y leída entera. Margen del QR de 2 a 4 cuadros (norma). Falta verla andando: comparar con las láminas y correr `e2e/dispositivos.spec.ts` cuando esté el backend |
| 2026-12-29 | dev-frontend, Claude Code | F3 | App del celular programada; `make test-frontend` en verde según dev-frontend. Capturas miradas en claro y oscuro: fieles a 04c. Corregido: `ws.ts` declaraba `alSaludo` y nunca lo llamaba (con prueba). **Para que apruebe el Dueño:** el aviso «Hay una versión nueva.» con «Actualizar» y el «Probar de nuevo» si no cargan las personas, sin lámina |
| 2026-12-29 | Dueño | F3 | Delegó («Lo que vos recomiendes») el aviso de versión nueva y el «Probar de nuevo» de la lista de personas: se dejan, con su lámina en 04c y en el lienzo |
| 2026-12-29 | dev-backend, Claude Code | F3 | Tanda 2 cerrada; la baja sigue al ADR 0133. `dispositivos.spec.ts` 10/10. Lanzados dev-backend (preparador de Tailscale, runbook y generador) y qa-pruebas (`celular.spec.ts` y capturas reales). Después: ADR 0142 y 0143, reglas y `docs/sistema/` |
| 2026-12-29 | Claude Code | F3→F4 | Código cerrado: e2e de celular y dispositivos 26/26, Vitest de la app 77. En marcha: documentador (ADR, reglas, `docs/sistema/`) y los revisores alcance, seguridad, datos, pruebas, caja y disenador |
| 2026-12-29 | Claude Code | F4 | Ronda 1 completa: datos aprobado, los demás con cambios. Corregido lo de alcance, caja y diseño (30/30 en navegador). En marcha: dev-backend (hallazgos 3 a 8, 22 a 24, 27) y qa-pruebas (25, 26). Los PIN malos de un celular pasan a contarse aparte y no bloquean la caja: cambia el riesgo aceptado en el plan |
| 2026-12-29 | Claude Code | F4 | Retomada en otra sesión. Leído el arreglo del servidor, sin objeciones. Plazo de arranque de las pruebas de `cmd/server`: de 10 s a 2 min (con `-race` y la PC cargada tarda cerca de 50 s). Corregidos los ADR 0052, 0142 y 0143, el plan, `docs/sistema/`, la regla de seguridad y el flujo de Android. Lanzada la ronda 2: seguridad, pruebas, caja y disenador. `specs_afectadas.py` pide la suite de navegador entera |
| 2026-12-29 | Claude Code | F4→F5 | Ronda 2: seguridad, caja y disenador APROBADO; siete menores resueltos (hallazgos 29 a 35). Suites completas corridas (`05-verificacion.md`). Lienzo del celular en la versión `1798576335-20bc`. A revisor-pruebas le denegaron un comando (copias en paralelo y borrado de su copia): sigue de a una mutación en `/var/tmp/mut-tzdp`, que queda para que la borre el Dueño |
| 2026-12-29 | Claude Code | F5→F6 | revisor-pruebas: ningún defecto, 11 roturas sin prueba. Sumadas las pruebas; las 11 se detectan. Repetido lo afectado, en verde |
| 2026-12-29 | Dueño, Claude Code | F7 | Aprobó el commit. Dos commits, sin push. Falta el resultado de `persona.md` para tildarla |

## Para seguir en otra sesión
Esperar el resultado de `persona.md`. Con eso, tildar la tarea en el plan (`/pos:persona T-AND1-01`).

**Del Dueño, no van a ningún commit:** `docs/tareas/SIM-20261228/`, `docs/tareas/SIM-20261229/` y `docs/diseno/desde-cero/propuestas-2026-12-29/`. Sí es de esta tarea `propuestas-2026-12-29-dispositivos/`.
