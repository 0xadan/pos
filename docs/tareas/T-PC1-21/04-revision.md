# Revisión — T-PC1-21 (ronda 1)
## datos — código sin hallazgos
- IMPORTANTE: faltan ADR 0022 y propuesta 0013 → F6.
- MENOR: clave repetida devuelve la compra sin comparar contenido.
## dinero — APROBADO
- MENOR: cantidad sin tope propio en `NormalizarLinea` (con costo 0 puede pasar 2^53).
- MENOR: pesable de 2 kg se muestra "2" sin "kg"/"por kg" en detalle y borrador.
- MENOR: `FormCompra.guardar` compara solo el total ante clave repetida.
## alcance
- IMPORTANTE: CP-32 sin prueba completa → corregido; ronda 2 APROBADO.
- MENOR (avisar al Dueño): aviso "ya estaba guardada con otros datos"; filtros en la lista.
## caja
- IMPORTANTE ×3: borrador se perdía al volver a la caja; aviso de clave repetida borraba líneas; alta con código fallido permitía duplicar → corregidos; ronda 2 APROBADO.
- Corregidos además: tope de cantidad, kg en el borrador, foco, `inert` en modales.
## Menores que quedan (→ ADR 0022 / cierre)
- Lectura ignorada solo suena; una lectura descarta la línea a medio cargar; la búsqueda no resuelve por PLU (RN-20).
- Respuesta de un guardado en vuelo puede borrar una línea agregada mientras tanto (muy improbable).
- Detalle guardado: pesable de peso entero sin "kg".
