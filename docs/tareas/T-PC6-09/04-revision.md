# Revisión — T-PC6-09 Asistente IA: borradores

Revisores: alcance, datos, seguridad, dinero, pruebas, caja, disenador

Ronda 1 (2026-12-16), sobre `git diff 56f8e61..c62c5fd`. Sin BLOQUEANTES. Dos IMPORTANTES, corregidos en la ronda 1 de correcciones.

## revisor-alcance
- IMPORTANTE: `traducirOferta` dejaba pasar al modelo el mensaje de `CodigoDatosInvalidos` (puede llevar nombres). → **Corregido**: mensaje fijo «Los datos de la oferta no son válidos.»; prueba `TestProponerOferta_ErroresAlModelo`; ADR 0073 punto 14.
- MENOR: `CrearPedidoAsistente` armaba ítems antes de buscar el BORRADOR previo. → **Corregido** (busca primero).
- MENOR: recorte silencioso a `MaxItemsPedido`. → **Corregido**: `omitidos` en el resultado.
- MENOR: tope de etiquetas cuenta productos pedidos, no encoladas. → **Aceptado**, más estricto; anotado en ADR 0073 punto 15.
- MENOR: multipart con `proveedor_id` sin foto = pedido sin adjunto. → **Sin cambio**, coherente con el contrato; anotado en FRONTEND-PENDIENTE.
- Trazabilidad: RF-83, RN-24, CP-54, HU-23 4/4. Desvíos declarados (proveedor_id, etiqueta_id) aceptados.

## revisor-datos
- IMPORTANTE: `registrado` del gancho `Registrar` quedaba en true aunque la tx del otro módulo hiciera rollback después. → **Corregido**: tras OK se verifica con `PasoExiste`; si no está, paso ERROR. Pruebas con servicio real (trigger que hace fallar `FijarPasoAsistente`: sin oferta ni paso OK) y con borrador que deshace sin error.
- IMPORTANTE (diseño): `pedido_proveedor` sin columna de origen. → **Sin cambio**: decisión del plan aprobado (vínculo solo en el paso), propuesta 0048 punto 5.
- MENOR: `sin_reemplazo` de `asistente_adjunto` no miraba `mensaje_id`. → **Corregido** con prueba.
- MENOR: índice único sobre una base con pasos previos. → **Corregido**: `TestMigracion0052_SobreBaseConPasos`.
- MENOR: `FijarPasoAsistente` y `MarcarEtiquetaAsistente` sin `RowsAffected`. → **Corregido**.
- MENOR: `ContarBorradoresDia` fuera de la tx. → **Comentado** (un pedido a la vez).
- MENOR: lectura de boleta huérfana si el proceso muere entre txs. → **Aceptado** (ADR 0057).

## revisor-seguridad
- Sin BLOQUEANTES ni IMPORTANTES. Rutas en `Vedadas`; foto validada por tamaño y bytes mágicos antes de registrar; al modelo solo la marca de adjunto y cantidades; errores por lista cerrada; logs sin texto leído.
- MENOR: log de revisión de boleta con `err`. → **Corregido** (solo `lectura_id`).
- MENORES aceptados: lectura de hasta 11 MiB antes del 403 de Dueño sin verificar (ya pasó `Vedadas`, no filtra nada); `proveedor_id` no numérico = «Elegí el proveedor».

## revisor-dinero
- Sin BLOQUEANTES ni IMPORTANTES. Precio entero con tope, `ForzarBajoPiso=false`, sin margen del modelo, `dinero.CostoEstimado`, cantidades del backend, sin costos al modelo.
- MENOR: el error de bajo piso muestra el precio mínimo seguro. → **Aceptado** (RN-24 no veda costos ni márgenes); ADR 0073 punto 14.
- MENOR: cantidad redondeada podía pasar `MaxCantidadPedido`. → **Corregido** (se acota).
- MENOR: precio de oferta mayor al normal. → **Sin cambio** (queda BORRADOR, ya se podía a mano).

## revisor-pruebas (riesgo alto)
- 6 mutaciones, 0 sobrevivientes: tope por pedido, error genérico con texto hostil, solape sin BORRADOR, `ForzarBajoPiso=true`, etiqueta sin marca de asistente, oferta sin `asistente_paso_id`.
- MENOR: atomicidad probada con un borrador falso. → **Corregido**: prueba de rollback con servicio real (ver datos).


## Pantalla (modo frontend, 2026-12-18)
### revisor-alcance
- Sin BLOQUEANTES. Tandas 1 a 5 y la spec según `02b-plan-pantalla.md`; sin teclas nuevas; maestro sin tocar.
- IMPORTANTE: `CajaPC.svelte` trae `onIr` (`irDesdeAsistente`) y un `volver()` del modal en lugar de «1 prop». → **Anotado** en `ESTADO.md`: lo pide el modal sobre modal (Esc cierra primero «Ver imagen» o «Cartel»).
- IMPORTANTE: `ESTADO.md` desactualizado. → **Corregido**.
- MENOR: la marca de la ficha de oferta sin `.first()`. → la spec pasa (la lista ya no está montada).
### revisor-caja
- Sin BLOQUEANTES.
- IMPORTANTE: tarjeta «A revisar» muerta si la consulta de la lectura falla por red o 5xx. → **Corregido**: sin respuesta el botón queda activo (la revisión maneja 404, 410 y 409) y prueba de componente.
- MENOR: al cerrar «Ver imagen» o «Cartel» el foco quedaba en el body y Enter enviaba la pregunta. → **Corregido** (`volverAlDialogo`).
- MENOR: `abrirLectura` tira lo editado de otra lectura y vuelve en silencio con `leyendo` activo; una consulta por tarjeta al abrir el historial; altura del pie al aparecer la tira. → **Aceptados** (borde, un pedido a la vez, cosmético).
- MENOR: el aviso «Cargada» va en rojo con la insignia verde. → **Deliberado**: el dibujo `AsistenteBorradorCompraYaCargada` lo muestra así (aviso de que no se vuelve a cargar).
- Bug propio hallado por la e2e: al guardar, el store se vaciaba y el `$effect` de la subruta reabría la lectura (409). → **Corregido** con `untrack`; lo cubre HU-23.

### disenador: comparación con el lienzo (trabajo C)
14 capturas de la app real contra los renders de `../pos-rediseno/almacen/render/` (estado vigente), a 1366×768. OK: `BoletaRevisionAsistente`, los errores de adjunto (aviso, texto y borde rojo), las insignias y la marca de la ficha de oferta.
- **Corregido:** letra de la segunda línea de las tarjetas (15 px) y de sus botones (14 px) en las cuatro tarjetas; botones de aviso «Leer boleta» y «Ver compra» a 14/700 con borde `currentColor`; la marca «La armó el asistente» pasa al segundo renglón de la lista de ofertas («… · La armó el asistente»).
- **Deliberados (el Dueño los ve):** ícono en vez de miniatura y desplegable de 56 px en la tira; «Enviar» de 75 px (ya en T-PC5-10); miniatura de la oferta con la pieza real, no el cartel blanco del dibujo.
- **Pendientes menores, no bloquean** (listados acá; el Dueño los pasa a `docs/ideas.md` si los quiere): «Cambiar foto» de 170 px contra 190; pie 22 px más alto con la tira; burbuja de la pregunta 640 px contra 672 (la de «Etiquetas y pedido» se parte en dos renglones); cabecera de «Datos usados» corrida unos px en el paso con error por tope; el modal de etiquetas conserva la línea «Productos con precio nuevo…» (la decisión 5 del Dueño la saca solo del dibujo `EtiquetasAsistente`, donde el marco es otro: la app tiene «Etiquetas y carteles» con pestañas); panel de la ficha de oferta con pestañas «Simulador / Resultado».
