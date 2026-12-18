> Actualización 2026-12-18: el importante de las pestañas de Control (ancho distinto) se corrigió con `iguales` en `PestanasConciliacion`; veredicto final: sin pendientes importantes.

# Comparación con el diseño — T-PC6-06 (pantalla «Auditoría»)

## disenador (trabajo C) — T-PC6-06
Veredicto: CAMBIOS REQUERIDOS (queda 1 IMPORTANTE fuera de `components/auditoria/`; 2 corregidos acá)

11 pares a 1366×768, 2026-12-18. Dibujos: `../pos-rediseno/T-PC6-06/dibujo/<Nombre>.png` (copia de `almacen/render/`). App: `../pos-rediseno/T-PC6-06/app/<Nombre>.png`, con `make test-e2e SPEC="e2e/auditoria-diseno.spec.ts"` (datos del dibujo con `page.route`; `AuditoriaCajero` contra el backend). Lado a lado (dibujo | app): `../pos-rediseno/T-PC6-06/pares/`.
- La letra no cuenta: el dibujo se renderiza con «Adwaita Sans» y la app con Inter (anchos de texto ±1 a 4 px en todas las pantallas; el «✓» de la lista sale más fino).
- Datos del backend e2e (sin insignias en la barra, 6 productos en `AuditoriaCajero`) no cuentan.

## Hallazgos
- [IMPORTANTE] Los 10 estados de Control — Las dos pestañas no miden lo mismo: «Auditoría» 452 px y «Precios desactualizados · 14» 610; en el dibujo son dos mitades de 531 (`grid-template-columns: repeat(2, minmax(0, 1fr))`). Regla: dibujos `Auditoria*`. Propuesta: `PestanasConciliacion` reparte según el texto (`flex-auto`, decisión de Conciliación); darle una opción «partes iguales» y usarla en `PanelControl`. **Sin corregir**: está fuera de `components/auditoria/` (zona de T-PC6-05).
- [IMPORTANTE, corregido] `AuditoriaOtroRango`, `AuditoriaFechaError` — «Desde / Hasta» caían a un segundo renglón (la tabla bajaba 78 px): con Inter las píldoras miden 8 px más y en el dibujo el renglón entra justo. Ahora van en un renglón: campos de 140 (dibujo 142) y sin el margen extra de 8 entre los dos grupos (`FiltrosAuditoria`). La spec lo afirma (`enUnRenglon`).
- [IMPORTANTE, corregido] `AuditoriaFechaError` — Con el mensaje «✕ …» los desplegables «Acción» y «Usuario» bajaban 23 px respecto de los campos; en el dibujo el mensaje va debajo de todo el renglón. Ahora quedan alineados (`FiltrosAuditoria`).
- [MENOR] `AuditoriaError` — El aviso mide 52 px (dibujo 54) y «Reintentar» queda 4 px más a la izquierda. Es `AvisoGestion` (compartido; el mismo hallazgo de T-PC6-05). Sin corregir.
- [MENOR] `AuditoriaOtroRango`, `AuditoriaFechaError` — Los campos de fecha muestran el ícono de calendario del navegador (relleno) y el dibujo uno de trazo; quedan 5 px más a la derecha y 2 px más angostos que el dibujo. Preexistente (`PildorasPeriodo`, igual que Rentabilidad).
- [MENOR] `AuditoriaFiltroAccion`, `AuditoriaFiltroUsuario` — La lista abierta se desplaza (`overflow: auto`); el dibujo la corta. Deliberado: sin desplazar no se llega a las acciones de abajo.
- [MENOR, pruebas] El `data-testid="auditoria-error"` lo usan dos cosas: el aviso rojo de carga y el mensaje de fechas (sale de `PildorasPeriodo id="auditoria"`). No se ven a la vez, pero conviene renombrar el del aviso.

## Diferencias preexistentes (no se corrigen acá)
- `AuditoriaCajero`: la barra coincide (sin «Control», «Ofertas», «Compras» ni «Conciliación»; «Sesión: Ana (Cajero)»). El listado de Productos es el de antes («Más» y «Etiquetas» en vez de «Etiquetas · 3» y «+ Nuevo producto», píldoras «Dados de baja» y «Filtros», rubro en pastilla, nombres en negrita).
- Barra lateral: íconos y letra apenas distintos del dibujo en todas las pantallas.

Verificado sin hallazgos: columnas (112 · 1fr · 130 · 130 · 140 · 118) y filas de 57; cabecera; acción en 600; «—» sin autorizante; «Detalle ⌄/⌃» de 44; fila abierta en `seleccion` y bloque en `suave` con 6 columnas y «Tramos» a lo ancho; rótulos y valores del detalle («Devolución 312», «Venta 845», «Tipo VENTA», «Total No», «Monto $1.200», «Motivo Vencido», «Medio: EFECTIVO · Monto: $1.200 · Sin nota de crédito: Sí»); desplegables de 216 y 150 con etiqueta, foco azul con halo, listas de 280 y 220 con sombra, opciones de 48, elegida en `seleccion` con «✓», «De baja» neutra; orden de las 21 acciones y de los usuarios; «Otro rango» azul al abrir, borde rojo de 2 en los campos; «Ver más» de 48 centrado; vacío con cabecera, ícono y «No hay acciones en ese período.»; «No se pudo cargar la auditoría.» con «Reintentar».

## Rótulos dudosos (para el Dueño)
Los 21 aprobados salen como en el dibujo. Los que completó la tanda 1 con el catálogo real **no están aprobados**; los más dudosos:
- `COBRO_NO_ES_VENTA` «Cobro que no es una venta» · `VINCULO_COBRO_FALLIDO` «Vínculo de cobro fallido» · `COBRO_FACTURADO_MANUAL` «Cobro facturado a mano» · `COBRO_QR_SIN_CONFIRMAR` «Cobro QR sin confirmar» · `PAGO_QR_NO_COINCIDE` «Pago QR que no coincide».
- `SERIE_DESTRABADA` «Serie destrabada» · `RUBRO_CONFIRMADO` «Rubro confirmado» · `OFERTA_BAJO_PISO` «Oferta bajo el piso» (jerga interna).
- `PIN_DUENO_CONFIGURADO` «PIN del Dueño creado» · `VOLVER_ATRAS` «Vuelta a la versión anterior» · `RESTAURAR_BACKUP` / `BACKUP_CREADO` «Copia de seguridad…» (el resto de la app dice «backup»: revisar).
- `USUARIO_DESACTIVADO` «Usuario dado de baja» y `USUARIO_CREADO` «Usuario nuevo» no siguen la misma forma.
- En el detalle, «Total: No» (devolución parcial) y los valores crudos «VENTA», «EFECTIVO» se leen raro, pero están en el dibujo y aprobados (decisión 4).

## Para el Dueño
- Pestañas de Control de ancho distinto (falta repartirlas en mitades).
- Campos de fecha 2 px más angostos que el dibujo para que entren en un renglón con Inter.
- Rótulos de las ~25 acciones fuera de los 21 aprobados: a confirmar.
