# 0141 — Lo que ve el Cajero, el vuelto en el visor y los datos del asistente

- Estado: **aceptada** (2026-12-28, el Dueño: «hacé lo que vos recomiendes»)
- Tarea: FIX-20261228-visual-completa, segunda parte: las siete dudas de `docs/auditoria/2026-12-28-visual-completa.md`
- Documento maestro: propuesta 0168 (v3.46)

## Decisión
1. **Cierres anteriores:** el Cajero ve y reimprime solo los cierres que abrió o cerró él. Lo filtra el servidor (`ListarCierres`, `ReimprimirCierre`); el de otro responde «Ese cierre no existe.». El Dueño ve todos.
2. **Al abrir el turno** se sigue viendo el último cierre, sea de quien sea, porque hay que saber cuánto quedó en el cajón. Sale de `GET /api/caja/ultimo-cierre`; la diferencia no se le manda al Cajero si el cierre es de otro.
3. **Fiado:** «El fiado se factura al pagarlo con QR, tarjeta o transferencia. En efectivo, solo si lo piden.» Es la regla que ya había (RN-04); cambia el texto.
4. **Asistente:** los datos que usó van siempre a la vista, sin plegable. Una tabla larga se recorre adentro.
5. **Visor del cliente:** una venta con algo de efectivo muestra 5 segundos «¡Gracias!», lo que pagó y su vuelto (aviso `venta_visor`). Lo que quedó fiado no se cuenta como pagado.
6. **Configuración es solo del Dueño:** si el Cajero escribe la dirección, vuelve a la caja. Los avisos que lo mandaban ahí le dicen «Avisale al Dueño.».

Se dejan como están: dos ofertas iguales a la vez (el sistema avisa y aplica la mejor para el cliente) y el conteo de efectivo que se conserva al cerrar la ventana con `Esc`.

## Consecuencias
- Las rutas de configuración del servidor no cambian: siguen pidiendo el PIN del Dueño, y la caja lee `GET /api/configuracion` también con un Cajero.
- Con tarjeta o transferencia cargadas a mano, sin nada de efectivo, el visor sigue volviendo a «¡Bienvenido!» sin «¡Gracias!».
