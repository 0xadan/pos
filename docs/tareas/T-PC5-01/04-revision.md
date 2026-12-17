# Revisión — T-PC5-01 Ofertas en caja

## Backend (modo backend, carril c2, 2026-12-15)
Ronda 1 con alcance, datos, dinero, pruebas y seguridad; 0 bloqueantes; hallazgos corregidos (detalle en `ESTADO.md` → «Hallazgos F4 (ronda 1)» y `05-verificacion.md`).

## Pantalla (modo frontend, carril c3, 2026-12-17) — ronda 1
Diff `6eedd0a1..HEAD` (solo `frontend/` y docs). Sin bloqueantes.

### revisor-alcance
- IMPORTANTE: O1/O2/O4 sin anotar (FRONTEND-PENDIENTE, «Para el Dueño»). → corregido.
- IMPORTANTE: AD-10, «Precio mínimo seguro» restado en el frontend (`ofertasVista.ts:271`). → ver corrección.
- MENOR: ráfaga en la lista suena error; AD-6 probado solo en precio y modal; O3 sin evidencia en 05; CHANGELOG (F6).

### revisor-caja
- IMPORTANTE: `ordenarTicket` descarta cualquier ítem con cantidad 0, no solo AJUSTE (AD-8).
- MENOR: búsqueda de H3 sin el nombre del complemento; ✕ de la tarjeta 48 px (caja pide 56); `bg-white` sin token; aviso pedido en cada cambio de ítems; foco tras «Agregar» pesable.

### revisor-dinero
- IMPORTANTE: `cuerpoOferta` omite en silencio un porcentaje/importe/cantidad inválido (el backend usaría el margen por defecto). Validar antes de guardar y de simular.
- MENOR: `textoMargenPb` trunca a un decimal; guard `seguro > precioNormal`; signo del AJUSTE en `CajaTicket`.

### disenador (trabajo C, 23 pares en ../pos-rediseno/T-PC5-01/)
- IMPORTANTE, marco compartido (fuera de esta tarea, a «Diferencias con el lienzo»): menú lateral verde `marca` con íconos; botón primario `marca` en vez de `tinta` (`app.css:380`). Cambia todas las pantallas de gestión: va con el pase de estilo Almacén del marco.
- IMPORTANTE, de esta tarea: aviso ámbar con el filtro «bajo el piso» puesto; porcentaje del margen abajo en el simulador; precio de la ficha sin miles y chico; rótulo de la última fila sin evaluación según tipo; simulador conserva valores con un 409 solapada; ajuste pegado a su producto (sin borde entre los dos); rechazo neto ≤ 0 con el bloque de `CajaAvisos`; error de devolución con oferta debajo de la lista con borde e ícono.
- MENOR: alto de filas, `border-current` en «Guardar igual · PIN», botones 52 px en productos, ✕ del aviso de solapada, tarjeta de cruzada no crece a 1920, captura de `OfertaTerminada` (combo) y del chip.
- Deliberadas nuevas: «Cancelar» en «¿Terminar la oferta?» (AD-6); chips «Motivo» de la devolución (otra tarea); fechas con selector nativo.

### revisor-pruebas (8 mutaciones Vitest, 2 sobrevivieron)
- IMPORTANTE: AD-7 sin prueba del store (`ticket.svelte.test.ts`): sobrevivieron M2 (`seleccionPorDefecto` sin excluir AJUSTE) y M6 (`suprimirSeleccionado` vuelve a la fila 0).
- IMPORTANTE: AD-1/AD-5 solo en e2e; AD-5 tiene que contar 1 PUT y 2 `/activar`.
- MENOR: AD-3 con `producto_id` distinto sin prueba; `parsearPb` con más de 5 dígitos y «00,5».

### Corrección de la ronda 1 (pantalla)
- Dinero: `camposInvalidos` frena guardar y simular con un campo escrito que el backend no entendería (se marca el campo); `textoMargenPb` con hasta 2 decimales; «Precio mínimo seguro» con guarda `piso ≥ 0` (misma cuenta que el 409, AD-10); signo del AJUSTE según el importe.
- Caja: AD-8 solo descarta el AJUSTE anulado; H3 abre la búsqueda con el nombre del complemento; ✕ de la tarjeta 56 px y `bg-superficie`; ajuste pegado a su producto (sin borde); errores del ticket (incluido neto ≤ 0) con el bloque `AvisoGestion` sin botón de cierre (no roba el foco al lector).
- Diseño: precio con miles y grande; porcentaje del margen junto al importe; rótulo de la última fila según tipo sin evaluación; aviso ámbar oculto con el filtro «Bajo el piso» (como `OfertasBajoPiso`); error de devolución debajo de la lista con borde e ícono; «Guardar igual · PIN» con `border-current`; productos de la ficha a 56 px. Lector en la lista: se ignora sin sonido.
- Pruebas: AD-7 en el store (mata M2 y M6, verificado a mano); AD-3 con `producto_id` distinto (e2e); `parsearPb` con más de 5 dígitos y «00,5»; AD-6 con el foco en el título. AD-1 y AD-5 siguen en e2e (1 POST; 1 PUT + 2 `/activar`): `FichaOferta` no se monta en Vitest.
- No hechos (menores, anotados): 409 solapada conserva el simulador (así lo dibuja `OfertaSolapada`); alto de filas de la lista; aviso de cruzada pedido en cada cambio de ítems (no era simple ni seguro). Marco compartido (menú verde, botón primario `marca`) fuera de alcance: va con el pase Almacén del marco.

Revisores: alcance, caja, dinero, pruebas, disenador
