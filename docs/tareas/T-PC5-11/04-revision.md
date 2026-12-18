# Revisión de la pantalla (2026-12-17, carril c2)
Revisores: alcance, caja, pruebas, disenador
Sin BLOQUEANTE ni IMPORTANTE abiertos.
- alcance: sin importantes (el ESTADO desactualizado se corrige en el cierre).
- caja: sin importantes; comentario de `Productos.svelte` corregido (menor 1).
- pruebas: 4 mutaciones, 0 vivas. Menores aceptados: «007» pasa como 7; guardado inválido de Opciones cubierto por la e2e.
- disenador: 7 importantes y menores baratos corregidos (`584fed77`); informe en `04-diseno-comparacion.md`. No se volvió a medir contra los dibujos.
Aceptado: repetir un sinónimo ya cargado muestra «Ese sinónimo ya está cargado.» y se reactiva con «Activar» en su fila (no reactiva solo).
