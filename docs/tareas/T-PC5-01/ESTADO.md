# Estado — T-PC5-01 Ofertas en caja

| Campo | Valor |
| :--- | :--- |
| Fase actual | F7 — cerrada |
| Próximo paso | Ninguno: pantalla cerrada e integrada. Pendientes para el Dueño en «Para el Dueño (pantalla)» |
| Plan aprobado | sí (Dueño delegado, vuelta 2, 2026-12-15); pantalla: sí (Dueño delegado, 2026-12-17, con O1–O5; abogado del diablo AD-1…AD-12 aplicados) |
| Commit base | 7924eadaa4e2bfceac8fb6d39bca8a4002e78836 (backend); pantalla: 6eedd0a15f4d181767bfc2bf2781993fc1b991e3 |
| Etapa | PC-5 |
| Marcas | ninguna |
| Modo | frontend (nivel 4, carril c3); backend cerrado en modo backend (carril c2) |
| Riesgo | alto (dinero en la línea de venta + migración) |
| Diseño | aprobado (Dueño, 2026-12-15) — 23 artboards en ../pos-rediseno/bocetos/T-PC5-01/; referencia para programar y comparar: ../pos-rediseno/almacen/project/ (estilo Almacén, mismo nombre) |
| Revisores (reales) | backend: alcance, datos, dinero, pruebas, seguridad (1 ronda); pantalla: alcance, caja, dinero, pruebas, disenador (1 ronda) |
| Revisores previstos | revisor-alcance, verificador, revisor-dinero, revisor-datos, revisor-pruebas, revisor-seguridad |

## Diferencias con el lienzo
- H1: la línea de una oferta de precio no dice «Precio de oferta» (el ítem del ticket no trae el tipo de oferta); corrección sugerida: `oferta_tipo` en el ítem. Decisión 9 pendiente.
- Sin «Publicar» (T-PC5-02) ni «Cartel» (T-PC5-03).
- Textos sin dibujo: «N ofertas quedaron bajo el margen mínimo.» y «Ninguna oferta en este filtro.» (aprobados por el delegado; el Dueño puede reabrirlos).

## Para el Dueño (pantalla)
- H1/O1: la línea de una oferta de precio no dice «Precio de oferta»: el ítem del ticket no trae el tipo de oferta. Corrección de backend sugerida: `oferta_tipo` en el ítem (anotado en FRONTEND-PENDIENTE).
- H4/O4: activar un borrador forzado bajo el piso manda el mismo PIN en el `PUT` y en `/activar`: quedan dos `OFERTA_BAJO_PISO` en la auditoría.
- AD-11: textos sin dibujo aprobados por el delegado: «N ofertas quedaron bajo el margen mínimo.» y «Ninguna oferta en este filtro.» (podés reabrirlos).
- AD-10: «Precio mínimo seguro» = precio normal − descuento máximo seguro, la misma cuenta que usa el backend en el mensaje del 409 (`ofertas/servicio/ofertas.go:203`).

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- Reservas: migración 0039, ADR 0054. Zonas calientes: ninguna.
- AD-1..AD-5 (abogado del diablo) y obs. 1–3 del delegado, en 02-plan.md (Dueño delegado).
- AD-2 devolución de la oferta completa y AD-4 sin solapes: restricciones conservadoras (motivo A, Dueño delegado) → nota «Para el Dueño».

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-15 | Claude Code (carril c2, autónomo) | F0 | Inicio; tag backend-pc-4 todavía no puesto, la cola adelanta la etapa (adelanta_etapa). |
| 2026-12-15 | analista-requisitos | F1 | 01-analisis.md: 15 huecos, ninguno bloquea; opciones conservadoras recomendadas |
| 2026-12-15 | arquitecto | F2 | 02-plan.md: 20 pruebas en 2 tandas, ADR y migración a reservar, sin zonas calientes |
| 2026-12-15 | Dueño delegado (fable) | F2 | Parada 1: APROBADO. Observaciones: ADR explícito sobre pesables solo en CRUZADA (+ idea en docs/ideas.md «tomate a $X/kg»); restricciones conservadoras listadas como decisiones en el ADR; agregar flag oferta_margen_minimo_pb; sumar prueba PUT de ACTIVA bajo piso → 409 sin PIN |
| 2026-12-15 | abogado del diablo (fable) | F2 | CAMBIOS: AD-1 no cobrar de más si el precio normal baja; AD-2 devolución parcial deja juego incompleto con descuento; AD-3 todo el descuento en la línea ancla; AD-4 dos ofertas combinadas bajo el piso sin PIN. Aplicados en 02-plan.md (vuelta 1) |
| 2026-12-15 | abogado del diablo (fable) | F2 | Vuelta 2: AD-1/3/4 resueltos; CAMBIOS AD-5 (oferta con ventas no se reconfigura: solo título y acortar vigencia). Aplicado; con eso APROBADO según el propio abogado |
| 2026-12-15 | Dueño delegado (fable) | F2 | Vuelta 2: APROBADO con obs.: una oferta por línea (gana la puesta), mensaje oferta_incompleta con la salida, AD-2/AD-4 visibles (ADR, CHANGELOG, AUTONOMO, FRONTEND-PENDIENTE, ideas). Aplicadas |
| 2026-12-15 | qa-pruebas + dev-backend | F3 tanda 1 | Dominio en verde (dinero, ofertas/dominio, pos/dominio; go vet limpio). Decisiones del dev: ConOferta no asigna oferta a packs; AplicarOfertas usa el precio real de la línea (el menor si hay varios); cruzada con varios complementos: descuento por juego solo al primero (revisar en F4); AplicarOfertas devuelve ErrTransicionInvalida si la venta no está EnCurso. Falta correr go test ./internal/pos/... completo (excede 5 min en este equipo: correr con timeout 600000) |
| 2026-12-15 | qa+dev-backend | F3 tandas 2a y 2b | Módulo ofertas (0039, servicio, HTTP, permisos, flag), pos (ConOfertas, aviso, devolución AD-2). make test: verde salvo 3 preexistentes ajenas (TestRunCreaYMigraLaBase y TestRunApagadoOrdenado por pos.db-wal pendiente punto 6; TestCien_CortesOutboxCeroDuplicados 31 s vs 20 s bajo carga). make lint verde. Desvíos en 03-implementacion.md |

## Hallazgos F4 (ronda 1) pendientes de corregir
- Seguridad/alcance (sin bloqueantes): IMPORTANTE faltan ADR 0054 y CHANGELOG (son F6). MENOR: sacar `id` duplicado de `marcarAviso` (dejar `aviso_id` y ajustar `idDe` en cmd/server/ofertas_test.go); prueba de «PIN ausente del log»; no commitear 0038_temporal.sql.
- Datos (sin bloqueantes): IMPORTANTE `Modificar` (ofertas/servicio/ofertas.go ~312-353) chequea `TieneVentas` fuera de la transacción de escritura → repetirlo dentro, antes de `Actualizar`, con `oferta_con_ventas` y su prueba. MENOR: `CambiarEstado`/`ActualizarTituloYHasta` sin `AND estado = ?` ni RowsAffected; `oferta_item` sin triggers (decidir y anotar en ADR); piso evaluado antes de la transacción (anotar).
- Dinero y pruebas: informes todavía no recibidos al cerrar esta sesión; si no llegan, relanzar `revisor-dinero` y `revisor-pruebas`.
- Pruebas (5 mutaciones, 2 sobrevivieron): IMPORTANTE agregar prueba de borde «precio de oferta == precio normal del conjunto» para CANTIDAD/COMBO (pos/dominio/ofertas.go ~244, `deseadoCantidadCombo`, `<=`) y para PRECIO (~123, `convieneUnidad`, `<`): no se aplica ni genera AJUSTE de $0. MENOR: CP-60 sin prueba HTTP/cmd/server; no se mutaron autorizarPiso, auditarPiso ni la rama Cruzada del descuento máximo seguro.
- Dinero (sin bloqueantes): IMPORTANTE una CRUZADA vencida/finalizada puede volver a dar descuento (pos/dominio/ofertas.go:379-397, deseadoCruzada 296-373; pos/servicio/ofertas.go:44-52 `ofertasDelTicket` cuenta ítems con OfertaID aun con cantidad 0): si `!o.Vigente`, AplicarOfertas solo conserva ajustes existentes (no crea ni agranda) y «presente» = cantidad > 0; agregar prueba (quitar y re-escanear disparador con la cruzada ya vencida). MENOR: `CantidadMinima*1000` sin tope (desborde int64; validar tope en Validar); ventas_extra negativo si M0 ≤ 0 (→ NoAlcanza); simulador de CRUZADA con varios complementos descuenta sobre la suma pero caja solo al primero (conservador; anotar en ADR); AD-2 en CRUZADA exige devolver todas las líneas de los productos aunque alguna no sea de la oferta (más estricto, seguro; anotar en ADR); neto ≤ 0 bloquea el escaneo siguiente (AD-3): confirmar mensaje claro (FRONTEND-PENDIENTE).
- Informes de los 4 revisores recibidos: lista completa de F4 ronda 1 = este bloque. Siguiente: ronda de corrección (dev-backend + qa), luego F5.
| 2026-12-17 | Claude Code (carril c3, motor claude) | F2 | Retomada en modo frontend; rama tarea/T-PC5-01 desde main 6eedd0a1; zonas pantalla-ofertas y caja tomadas; arquitecto escribe el plan de pantalla |
| 2026-12-17 | arquitecto + Dueño delegado + abogado del diablo (fable) | F2 | Plan de pantalla (3 tandas). Delegado APROBADO con O1–O5; abogado CAMBIOS AD-1…AD-12, aplicados en 02-plan.md «Cambios de la Parada 1» |
| 2026-12-17 | Claude Code (carril c3, motor claude) | F3 tandas 1 y 2 | Retomada tras corte: código de lista y ficha sin commitear; make test-frontend verde (156 archivos, 4137 pruebas); e2e ofertas + gestion-marco 21/21 tras corregir la spec (emparejar antes de crear datos; tono de error = 2 osciladores) |
| 2026-12-17 | qa-pruebas + dev-frontend | F3 tanda 3 | Caja con ofertas y venta cruzada (c28753e4 pruebas, 3a05cea2 código): make test-frontend 157 archivos / 4169 pruebas verde; e2e caja-ofertas 7, caja-ticket 4, caja-pesables 7, caja-diseno-ticket-almacen 5, ajustes-devoluciones 7 = 30/30 |
| 2026-12-17 | Claude Code (carril c3, motor claude) | F4 pantalla | Retomada: lanzados revisor-alcance, revisor-caja, revisor-dinero, revisor-pruebas y disenador (trabajo C) sobre 6eedd0a1..HEAD |
| 2026-12-17 | Claude Code (carril c3, motor claude) | F4 pantalla | Retomada tras corte: correcciones sin commitear (camposInvalidos, textoMargenPb a 2 decimales, AD-8 solo AJUSTE, H3 con nombre, ✕ 56 px, lector en lista sin sonido) → test-frontend 157/4174 verde, commit deb4ff76; lanzados dev-frontend y qa-pruebas para el resto |
| 2026-12-17 | dev-frontend + qa-pruebas | F4 pantalla | Corrección ronda 1: 7 de 8 IMPORTANTES de diseño (el 409 solapada conserva el simulador como el dibujo), AD-7 en el store (M2 y M6 muertas), AD-3 e2e, parsearPb; commit c9da3d9f |
| 2026-12-17 | Claude Code (carril c3, motor claude) | F5 | make test verde (Go 105, Vitest 4177, kit 71), make lint verde; e2e entera 558/560 → ✕ del aviso de devolución corregido (37cddee7) → 566/566 |
| 2026-12-17 | Dueño delegado (fable) | F7 | Cierre de la pantalla: APROBADO. Menor 1 («Guardar igual · PIN» sin validar campos) corregido; ofertas.spec 15/15, test-frontend 4177 |
