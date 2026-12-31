# Propuesta 0190 — El asistente ve más datos de solo lectura y el Dueño elige el modelo de IA

- Estado: propuesta. Pendiente de aprobación del Dueño; el código del backend ya está (T-NUE-156), la pantalla de Configuración no.
- Detectada en: T-NUE-156 (pedido del Dueño del 2026-12-31: «que se pueda elegir el modelo… que vea más cosas»)
- Sección del documento maestro: RF-82 (línea 292) y RN-24 (línea 467)

## Motivo
El asistente, que solo leía 12 funciones, sumó 7 de lectura: qué falta y qué vence, ventas por hora y por día de la semana, mermas, pagos pendientes a proveedores, fiado en totales y lo facturado contra el tope. El Dueño también pidió poder cambiar el modelo de Gemini (texto e imágenes) sin reinstalar. El maestro dice «funciones del catálogo» sin listarlas, pero RN-24 no dice nada de que el fiado salga solo en totales, ni de la elección del modelo.

Regla explícita de la propuesta: **el fiado sale solo en totales** (cuánto se debe, cuántos clientes, vencido y por antigüedad). Nunca nombres de quien debe, ni documentos, ni teléfonos, ni efectivo esperado en caja.

Punto para confirmar: `pagos_pendientes` manda el **nombre del proveedor**, a quien el local le debe (no quien debe). RN-24 y `CLAUDE.md` dicen que no va a la IA «el nombre de quien pagó o debe». Se propone dejarlo así, con esta lectura, y que el Dueño lo confirme; si no, hay que sacar el nombre (el monto y el vencimiento se quedan).

## Texto actual
RF-82 (línea 292), el texto que sigue a la descripción:
> El asistente responde usando solo funciones de lectura de un catálogo cerrado y muestra los datos que usó.

RN-24 (línea 467), la lista:
> - Usa únicamente las funciones del catálogo vigente, sin SQL libre ni acceso a archivos o a la red.
> - Nunca cambia dinero, precios, stock, cobros, cajón, impresión, ARCA ni configuración.

## Texto propuesto
RF-82, agregar al final:
> Las funciones de lectura cubren también qué falta reponer y qué vence, ventas por hora y por día de la semana, mermas, pagos pendientes a proveedores, fiado en totales y lo facturado contra el tope de monotributo. El fiado sale **solo en totales** (cuánto se debe, cuántos clientes, vencido y por antigüedad), nunca con nombres de quien debe. Nunca salen nombres de clientes ni de quien pagó, documentos, teléfonos ni el efectivo que debería haber en la caja.

RN-24, agregar a la lista:
> - El modelo de IA (texto e imágenes) lo elige solo el Dueño, con su PIN, y queda en la auditoría. Antes de guardarlo se prueba que sirva para lo que se usa; el de fábrica viene en la configuración del sistema.
> - El fiado que se muestra al asistente es solo el total, sin nombres de deudores. Con menos de 3 deudores no da importes, y omite los que compongan 1 o 2 clientes.
> - Los nombres de proveedor o de cuenta con 7 dígitos o más salen con esos dígitos tapados.

## Impacto
- Requisitos / CP: RF-82 y RN-24. Los CP del asistente (CP de consultas y de borradores) se revisan para las 7 funciones nuevas.
- Tareas del plan: T-NUE-156 (la pantalla y las flechas que falten quedan fuera de esta propuesta).
- Código ya hecho: `compras_ia/dominio/modelos.go`, `servicio/modelos.go`, `adaptadores/gemini/modelos.go`, `adaptadores/http/modelos.go`; funciones en `adaptadores/herramientas/mercaderia.go` y `negocio.go`; ADR 0058 enmendado.
- Documentación: `.claude/rules/consultas-externas.md` y `docs/sistema/modulos/compras_ia*.md`, ya actualizados.

## Alternativas
- Sacar el nombre del proveedor de `pagos_pendientes` (mostrar solo monto, vencimiento y cantidad). Si el Dueño lo decide, es un cambio chico de código.
- No incluir el modelo elegible en el maestro, y dejarlo solo en el ADR. Se pierde la trazabilidad de la IA frente a RN-24.
