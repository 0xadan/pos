# Implementación — T-AND3-03

- **Backend:** `GET /api/celular/tablero`, solo lectura y sin migración. `GET /api/informes/rentabilidad` se abrió al Dueño en el celular, y `revisar=por_vencer` al Cajero, sin costos.
- **Celular:** `InicioDueno.svelte`, `ElDia.svelte`, `PorVencer.svelte`, el store `tablero.svelte.ts` y `alVolver.ts`.
- **Pruebas primero:** la de `por_vencer` falló con 403 antes del cambio. La del servicio se escribió antes del código, pero no se corrió en rojo; después, dos cambios a propósito en la consulta (contar cobros de deuda, sacar el tope de fecha) la hicieron fallar.
- **Encontrado por la e2e:** el tablero se borraba al entrar, porque se olvidaba después de la primera carga. Ahora se olvida al salir.
- **Arreglo fuera de la tarea:** `aPng` (`frontend/src/lib/publicar/lienzo.ts`). La e2e entera falló dos veces en `celular-publicar.spec.ts`: `canvas.toBlob` no contestaba en 5 s. Ahora, a los 1,5 s, la imagen se saca en el momento. Prueba en rojo primero (`lienzo.test.ts`). La demora no se pudo reproducir a pedido, ni con la CPU frenada ni con parte del reparto; que venga de los ratos libres del navegador es una deducción de la traza.
- Sin librerías nuevas y sin cambios al documento maestro.
