# Revisión — T-PC6-09 Asistente IA: borradores

Revisores: alcance, datos, seguridad, dinero, pruebas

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
