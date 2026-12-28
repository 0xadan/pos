# 0140 — Revisión visual completa: una sola forma para cada cosa

- Estado: **aceptada** (2026-12-28, el Dueño eligió los 99 puntos de `docs/auditoria/2026-12-28-visual-completa.md`)
- Tarea: FIX-20261228-visual-completa
- Enmienda: ADR 0087 (palabra para recuperar una copia) y lo que cada punto del informe marca como «Decidido antes» (propuestas 0159, 0160 y 0161)

## Contexto
Las secciones resolvían lo mismo de formas distintas: salir, cargar, avisar un error, apagar un botón, escribir una fecha o un precio por kilo. Además, algunos errores de lectura se veían como «no hay nada».

## Decisión
- Las formas únicas están en `docs/tareas/FIX-20261228-visual-completa/CONVENCIONES.md` y las aplican las piezas de `frontend/src/components/base/` (`LEEME.md`).
- **Un error al leer nunca se muestra como cero ni como lista vacía:** `ErrorCarga`, con «Reintentar».
- **Devolver un pago dentro del cobro pregunta antes**, y «Cancelar el cobro» de una deuda pide un segundo clic. `Esc` en la deuda no cancela la espera (ADR 0102): la caja avisa que la sigue buscando.
- **Cierre Z sin respuesta:** la ventana dice que no se sabe si cerró y, al reintentar, consulta el turno antes de volver a mandarlo.
- **Recuperar una copia** pide escribir `RECUPERAR` en lugar de `VOLVER`, en la pantalla y en la consola: «Volver» es el nombre del botón para salir. La acción de auditoría `VOLVER_ATRAS` no cambia.
- El precio por kilo se escribe «$12.000 el kilo». En fiambrería sigue por 100 g (RF-63): «$1.200 los 100 g».

- El título de una idea de combo, sin IA, es la frase de la oferta y no «A + B → C» (enmienda el ADR 0108).
- **Segunda vuelta con el Dueño (2026-12-28).** El recuadro amarillo del precio no lleva otro borde adentro: al escribir se marca su contorno. Va a todo el ancho, con lo que se gana o el descuento adentro. La tarjeta a mano no pide los últimos 4. El alta por código no avisa que encontró los datos (propuesta 0167). «Buscar fotos» sale del encabezado de Productos y aparece al elegir «Sin foto».

## Consecuencias
- Un servidor nuevo no acepta la palabra vieja; la pantalla y el servidor viajan en el mismo binario.
- El aviso «Abrí la caja con F antes de escanear.» del maestro pasó a «Primero abrí el turno.» (propuesta 0165, v3.43).
