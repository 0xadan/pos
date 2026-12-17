# Estado — T-PC5-09 IA de boletas y alerta de costo

| Campo | Valor |
| :--- | :--- |
| Fase actual | F7 — cerrada |
| Próximo paso | (ninguno: pantalla cerrada, tildada e integrada) |
| Plan aprobado | sí (Dueño delegado, Parada 1); plan de pantalla v3 aprobado (Dueño delegado, 2 vueltas; abogado del diablo: 10 cambios aplicados) |
| Commit base | 47b3de8a63a0cd64c68682d9670c3278d23ef295 |
| Etapa | PC-5 |
| Marcas | ninguna |
| Modo | frontend (nivel 4) |
| Riesgo | alto (costos y precios sugeridos, datos hostiles del LLM, clave de IA, archivos, migración) |
| Diseño | aprobado (Dueño, 2026-12-16) — 22 artboards, ../pos-rediseno/bocetos/T-PC5-09/ |
| Revisores | backend: alcance, dinero, datos, seguridad, pruebas; pantalla: alcance, dinero, seguridad, pruebas (12 mutaciones), caja, disenador |
| Reservas | ADR 0057, migración 0044, propuesta 0038; zona pantalla-compras (2026-12-17) |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
1. Alerta RF-72 si la suba es estrictamente mayor al umbral, en enteros; umbral ≤ 0 = sin alertas (Dueño delegado).
2. Base = costo vigente antes de aplicar; anterior 0 = sin alerta; costo nuevo 0 se omite de `alertas_costo` (Dueño delegado).
3. Alerta derivada sin tabla: revisión de boleta, vista previa y respuesta de alta de compra (Dueño delegado).
4. Precio sugerido = `PrecioDesdeCosto` con el margen objetivo de la categoría; desborde = `null` (Dueño delegado).
5. Margen bajo = recargo sobre costo menor al margen objetivo; solo informa (Dueño delegado).
6. Solo JPEG/PNG ≤ 10 MiB, una imagen; PDF fuera (Dueño delegado).
7. Cruce por código exige nombre concordante (si no, `codigo_sin_nombre`, nunca exacto); luego nombre normalizado; ambiguo nunca se elige solo; producto repetido = 2ª línea dudosa y no tildable (Dueño delegado).
8. Pack: unitario por `NormalizarLinea`; pesable con pack ≥ 2 = `pack_invalido`, no tildable (Dueño delegado).
9. Dudosa por confianza < 80, sin cruce, ambiguo, sin costo/cantidad, pack inválido, repetido, variación > umbral en cualquier sentido o factor ≥ 10 (Dueño delegado).
10. Foto pendiente → `boletas/<token>`; orden compra → mover (idempotente); purga 24 h solo de pendientes no confirmados; tardía = 410 (Dueño delegado).
11. La lectura no va a LOG_AUDITORIA (cero filas); el cambio de costo de `BOLETA_IA` sí (`COSTO_CAMBIADO`, RN-21). Lecturas registradas en tablas propias con tope diario `boleta_lecturas_por_dia` (RN-24), migración 0044 (Dueño delegado).
12. Ofertas bajo piso por `GET /api/ofertas/alertas` existente (Dueño delegado).
13. `cantidad` en el JSON del LLM como texto literal (parseo a centavos/milésimas en Go, `shared/dinero`); en ADR 0057 y propuesta 0038, sin tocar el maestro. Token de un solo uso (índice único en `compra.archivo_path`) + hash de imagen. ADR 0057 y la línea «Red» de CLAUDE.md en el mismo commit que el código (`store:false`, una por vez, sin reintento, `x-goog-api-key`, `boletas/` fuera del backup); la boleta solo cambia costos y no encola etiquetas (Dueño delegado).

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-15 | Claude Code (carril c2) | F0 | Inicio; rama tarea/T-PC5-09 |
| 2026-12-15 | arquitecto | F2 | Plan ajustado por la Parada 1 (Dueño delegado + abogado del diablo a–i); aprobado (Dueño delegado) |
| 2026-12-15 | Claude Code (carril c2) | F5-F7 | make test y lint en verde; cerrada salvo [Frontend] |
| 2026-12-15 | Claude Code (carril c2) | F7 | integrar dio código 5: hueco de migraciones 0042/0043 (otras tareas); bloqueada hasta que lleguen |
| 2026-12-17 | Claude Code (carril c2, motor claude) | F2 | Retomada en modo frontend; CI de main en verde; zona pantalla-compras tomada; rama tarea/T-PC5-09 nueva desde main |
| 2026-12-17 | Claude Code (carril c2) | F2 | Plan de pantalla v3 aprobado (Dueño delegado: v1 APROBADO con precisiones, v2 CAMBIOS 3 puntos chicos, v3 aplicada); abogado del diablo 10 puntos aplicados |
| 2026-12-17 | Claude Code (carril c2) | F3 | Tanda 0 (variacion_pb) verde y commit 39050920; tanda 1 verde (Vitest 4142, e2e 20/20) commit ba259535; comparación de la tanda 1 lanzada |

## Desvíos del plan
- `components/gestion/Buscador.svelte` (compartido) sumó la prop opcional `grande` (por defecto `false`) para el buscador de 64 px de `BoletaElegirProducto` (revisor-alcance: aceptado y anotado).

## Diferencias con el lienzo (fuera de esta tarea, marco de gestión global)
- «Cambiar precio» (`.boton-fila`, compartido) 136 px contra 133 del dibujo (padding 16 contra 14).
- (menores, se dejan) CompraNuevaAlertas: «$8.400/kg» en la columna de costo del pesable y columnas de `CompraNueva` (120/150/150/44) que no coinciden con `CompraNuevaAlertas` (1fr 100 140 120 44): los dos dibujos difieren; detalle con «288 (packs de 12)».
- «9600» sin separador de miles en el campo de costo del pack (como el resto de los campos de dinero de la app).
- Título de `CabeceraGestion` 26 px/−0,01em contra 28 px/−0,02em del dibujo (todo arranca 4 px más arriba).
- «+ Cargar compra» (`.boton-gestion-primario`) en `tinta`; el dibujo lo pide en `marca`.
- La lista de Compras tiene «Otro rango» y «Compras del mes», que el dibujo no tiene.
- La ✕ de `AvisoGestion` queda 4 px a la izquierda (padding del dibujo `4px 4px 4px 12px`); componente compartido.

## Comparación de la tanda 1 (aplicada en las tandas 3–4)
1. Rehacer capturas con animaciones apagadas; si el botón deshabilitado sigue mezclando `marca` y `superficie-2`, corregir `disabled:` en `LeerBoleta.svelte`.
2. `BoletaLeyendo`: círculo «…» de 64×64 (hoy 112), letra 28/900.
3. «Leer boleta manda la foto a Google.» en 14 px `tinta-2` (hoy 15 px `.nota-gestion`).
4. `BoletaErrorFoto`: conservar el proveedor elegido queda como diferencia deliberada (el dibujo muestra «Elegí uno»).
| 2026-12-17 | Claude Code (carril c2) | F3 | Tandas 2, 3 y 4 verdes (Vitest 4234; e2e compras-boleta 26, compras-alertas 3, compras 9); comparaciones t1–t4 con correcciones aplicadas; main mergeado (T-PC5-01 ya está) → tanda 5 (CP-60) y 2 e2e rojas al correr juntas en curso |
| 2026-12-17 | Claude Code (carril c2) | F3 | Tanda 5 (CP-60) y 6 (webcam, T-PC5-04 ya en main) verdes: Vitest 4547, e2e 3 specs 42/42; 2 e2e rojas eran ids fijos del fixture chocando con productos de otras specs (corregido en la spec); comparación t5 con 2 arreglos de FormCompra aplicados |
| 2026-12-17 | Claude Code (carril c2) | F4 | Revisión de pantalla, 1 ronda: 3 importantes corregidos (2 pruebas, desvío Buscador anotado); Vitest 4552 |
| 2026-12-17 | Claude Code (carril c2, motor claude) | F5–F6 | make lint verde; make test verde (Go, Vitest 4552, kit 77) con 1 intermitente ajena en la 2.ª corrida; e2e entera 623/623 (708 s); guardarraíles 0; documentación hecha |
| 2026-12-17 | Claude Code (carril c2, motor claude) | F7 | Cierre APROBADO (Dueño delegado; comprobó Vitest 84/84 y el filtro de pedidoConfirmarBoleta); integrando |
