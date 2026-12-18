# Estado — T-PC5-07 Mermas y consumo interno

| Campo | Valor |
| :--- | :--- |
| Fase actual | F7 — cerrada |
| Próximo paso | ninguno |
| Commit base | 79da1fffdd64bb65ff66bc7d89aacb2ead08ceea |
| Plan aprobado | backend: sí (carril). Pantalla: sí (Dueño delegado, 2026-12-17, APROBADO con Tanda 1b) |
| Etapa | PC-5 |
| Modo | frontend (nivel 4, carril c2; backend antes: nivel 4) |
| Riesgo | normal (tabla nueva de solo agregado, costos en centavos; sin cobros ni fiscal) |
| Diseño | aprobado (Dueño, 2026-12-16) — 11 artboards, ../pos-rediseno/bocetos/T-PC5-07/; referencia para programar y comparar: ../pos-rediseno/almacen/project/ (estilo Almacén, mismo nombre) |
| Revisores | alcance, datos, caja, pruebas, disenador |

## Decisiones tomadas (Dueño delegado)
- Solo Dueño (rutas vedadas al Cajero, muestran costos); sin PIN (no está en RN-21); sin turno obligatorio; no descuenta stock (RN-05).
- Migración 0043 reservada. Para probar en local se usaron archivos 0040–0042 vacíos, ya borrados.

## Diferencias con el lienzo (provisorias)
- Testid del campo de «Otro»: `baja-motivo-texto` (el plan decía `baja-motivo-otro`, que choca con la píldora).
- Barra de costo por fila en pasos de 5 % (`lib/barras.ts`, sin `style=`).
- Estados de período no dibujados: «Completá las dos fechas.» / «Revisá las fechas.» (como CuerpoControl), sin pedir al backend.

## API de los modales (para la Tanda 3)
- `components/mermas/ModalMermas.svelte`: props `onCerrar`, `onDarDeBaja`, `destacadoId?: number|null`, `onHecha?`, `cliente?`; exporta `confirmar()`. Con `destacadoId` no nulo recarga, destaca la fila y muestra «✓ Baja registrada» 3 s; después llama a `onHecha` para que la caja suelte el valor.
- `components/mermas/ModalMermaBaja.svelte`: props `onVolver`, `onHecha(baja: BajaMerma)`, `cliente?`, `busqueda?`; exporta `confirmar()`, `volver()`, `elegirPorCodigo(codigo): Promise<boolean>` (si da `false`, la caja suena el error; el aviso rojo ya queda arriba).

## Diferencias con el lienzo (F4, `comparacion.md`)
- Corregidas: teclado numérico estirado a todo el alto, botón apagado plano, alto de fila 61 px, barra de costo `cobrar`, error del motivo en `error`, captura `MermaBajaErrorMotivo` con «Otro» vacío (como el dibujo).
- Quedan (menores, para el Dueño): campo de cantidad 4 px más alto que el dibujo; ícono ⌫ relleno (el dibujo lo trae en contorno); halo del campo «Otro» y el espaciado entre letras de los encabezados; el listado se ve atenuado detrás del formulario.

## Revisión F4 (ronda 1)
- Alcance: sin bloqueantes; faltaba e2e de pesable con etiqueta (agregado) y la línea «Programada» (agregada).
- Caja: carrera entre dos lecturas seguidas en `elegirPorCodigo` (corregida con contador de lectura). Sombra suelta `rgba` en el desplegable: igual a otros dos componentes, se deja.
- Pruebas: sobrevivió `pesable ||` de `textoCantidad` (agregados 2000 y 1000 gramos); e2e de pesable con etiqueta agregado.
- Datos: sin hallazgos.

## Notas del Dueño delegado (plan de pantalla)
- Confirmado: la búsqueda del consultor ya excluye los dados de baja (`activoVendible` en catalogo/adaptadores/sqlite/busqueda.go); el 409 queda de respaldo.
- Prueba de 1b también con etiqueta por peso si `balanza_ean` la admite.
- Gramos precargados editables (e2e 2).

## Bitácora
| Fecha | Agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-15 | Claude Code (c2) | F0–F7 | Dominio, SQLite, servicio, HTTP, 3 pruebas HTTP; contabilidad y permisos verdes |
| 2026-12-17 | Claude Code (carril c2, motor claude) | F2 | Retomada en modo frontend; CI de main verde; zona pantalla-mermas tomada; caja la tiene T-PC5-01 (tanda 3 espera) |
| 2026-12-17 | Claude Code (carril c2, motor claude) | F2 | Plan de pantalla (arquitecto) APROBADO por el Dueño delegado, incluida la Tanda 1b (gramos de la etiqueta en el consultor) |
| 2026-12-17 | Claude Code (carril c2, motor claude) | F3 | Tandas 1 y 1b (Go: TestMermas_Pesable, TestGetConsultor_GramosEtiqueta, verdes) y 2 (Vitest 4154/4154, 74 nuevas; eslint y svelte-check limpios) |
| 2026-12-17 | Claude Code (carril c2, motor claude) | F3 | Commit 8e9196ae. Zona caja tomada por T-PC5-01: esperar-zona |
| 2026-12-17 | Claude Code (carril c2, motor claude) | F3–F7 | Zona caja tomada, merge de main (conflicto en PildorasPeriodo/periodo.test resuelto con los dos lados), tanda 3 (cableado + e2e), revisión F4, correcciones, cierre |
