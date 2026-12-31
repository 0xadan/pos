# T-NUE-156 — Elegir el modelo de la IA y que el asistente vea más datos

| Campo | Valor |
| :--- | :--- |
| Fase actual | HECHA |
| Próximo paso | Ninguno. Propuestas aplicadas (maestro v3.64); el Dueño prueba con la clave real de Gemini |
| Commit base | 4595402e |

Pedido del Dueño (2026-12-31): «la parte de ia que pueda elegir el modelo tambien por si se cambio etc, tambien que se pueda mejor que vea mas cosas».

## Alcance
1. **Modelo:** en Configuración, junto a la clave, elegir el modelo de texto y el de imágenes. La lista sale de Gemini con la clave cargada; también se puede escribir. Se prueba antes de guardar, pide PIN, queda en la auditoría y vale sin reiniciar.
2. **Más datos, solo lectura:** qué falta reponer, qué vence, ventas por hora y por día de la semana, mermas, pagos pendientes a proveedores, fiado en totales y facturado contra el tope.

## Lo que sigue sin ver
Nombres de clientes o de quien pagó, documentos, teléfonos y cuánto efectivo debería haber en la caja.
