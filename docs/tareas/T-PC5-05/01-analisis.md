# Análisis — T-PC5-05 Visor cliente (pantalla, modo frontend)

## En alcance
- **RF-52** (Could, PC-5): segunda pantalla `/visor-cliente` con ítems, total y el aviso «Escaneá el QR de la caja» al cobrar con QR, por WebSocket, solo lectura.
- **HU-13 @PC-5** «QR en segunda pantalla» y **CP-16** (visor abierto → ítems en vivo, total y «Escaneá el QR de la caja» al cobrar con QR).
- **RNF-10**: con `visor_cliente_enabled` apagado (por defecto) el backend no publica y `GET /api/visor/ticket` da 404 `visor_apagado`.
- Diseño aprobado por el Dueño (2026-12-16): 10 artboards (`docs/tareas/T-PC5-05/diseno.md`); referencia para programar y comparar: `../pos-rediseno/almacen/project/Visor*.dc.html` (estilo Almacén, ADR 0076).
- Respuestas del Dueño (FRONTEND-PENDIENTE): sin nombre del comercio; «¡Gracias!» 5 s; «Sin conexión» recién a los 5 s sin WebSocket; pesable deducido por la fracción; **corrección de backend antes de programar**: `ticket_visor` suma los ajustes del ticket (descuento o recargo) para mostrar «Descuento −$500» arriba del total.

## Hallazgo del código (motivo de la corrección)
`VistaVisor` copia **todas** las líneas de la venta: también las de tipo `AJUSTE` (descuentos, recargos y ofertas, con importe negativo o positivo y su descripción interna, p. ej. «Oferta: …» o el texto que escribió el cajero) y las suprimidas (`cantidad_milesimas` = 0). Con eso el cliente vería líneas internas y líneas en cero.

## Fuera de alcance
- Dispositivo `VISOR` con token propio (RNF-04): sigue pendiente (decisión conservadora de la tarea de backend); el visor usa la sesión de «Caja PC» del mismo navegador.
- Abrir la ventana en el segundo monitor (Tauri multiventana o un navegador aparte): no lo pide RF-52; se documenta la URL.
- Entrega digital del comprobante por QR en el visor (RF-55): no está en esta tarea.
- Teclas: ninguna (sin cambios en `config/atajos.json` ni en la ayuda `H`).

## Reglas de CLAUDE.md que aplican
Dinero en centavos `int64` (el frontend solo formatea, nunca calcula importes con `float`); offline (el visor no consulta nada externo); mensajes en rioplatense; ADR 0028 (pantalla sin controles: solo lectura, no aplica operar con mouse); separación capa visual/lógica.

## Decisiones conservadoras (Dueño delegado, a confirmar en la Parada 1)
1. **Ajustes sin descripción interna:** el contrato suma `descuento_centavos` (≤ 0, suma de las líneas `AJUSTE` negativas) y `recargo_centavos` (≥ 0, suma de las positivas). El visor muestra «Descuento −$500» y/o «Recargo $300» arriba del total, solo si no son cero. No se mandan las descripciones de los ajustes (pueden traer texto del cajero). `items` deja afuera las líneas `AJUSTE` y las de cantidad 0. Invariante: Σ `items.importe` + descuento + recargo = `total_centavos`.
2. **Flag apagado** (`404 visor_apagado`): pantalla centrada con el mensaje del backend «El visor del cliente está apagado.», con el mismo molde de «Sin conexión» sin «Reconectando…». Al llegar `configuracion_cambiada` se vuelve a pedir el estado. Sin artboard: diferencia listada para el Dueño.
3. **Último ítem destacado:** la última fila de `items` (el contrato no trae el id del último ítem).
