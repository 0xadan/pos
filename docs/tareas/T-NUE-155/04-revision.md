# Revisión — T-NUE-155 (ronda 1)

Revisores: pagos, fiscal (con seguridad RN-21), caja, pruebas (con alcance y 27 mutaciones)

| # | Gravedad | Hallazgo | Estado |
| :-- | :-- | :-- | :-- |
| 1 | IMPORTANTE (caja) | Esc mientras viaja «Confirmar esta transferencia» cierra el cobro y la pregunta queda huérfana | corregido |
| 2 | BLOQUEANTE (pruebas) | G1: nada prueba que las 12 h se midan contra la hora de la transferencia y no contra ahora | corregido |
| 3 | IMPORTANTE (pruebas) | T1: cableado de `TicketMax` en main.go | corregido |
| 4 | IMPORTANTE (pruebas) | A1: el adaptador puede ignorar `sinUnir` | corregido |
| 5 | IMPORTANTE (pruebas) | C1–C3: `clientesApi` puede no mandar el PIN o las vistas | corregido |
| 6 | IMPORTANTE (pruebas) | F2, F3, F4: clave tras un corte, `await` con PIN y `enviandoRed` del reenvío en `flujoCobroCC` | corregido |
| 7 | IMPORTANTE (pruebas) | F7: la hoja del PIN del celular puede quedar abierta | corregido |
| 8 | MENOR (caja) | En la ficha, Enter de una ráfaga con un botón enfocado lo aprieta | corregido |
| 9 | MENOR (caja, pagos) | Celular: `salir()` no contesta la pregunta; tras `reiniciar` sigue la continuación | corregido |
| 10 | MENOR (fiscal) | Deuda a mano con `pagos` real que no le saca el cobro al pago que espera | corregido |
| 11 | MENOR | `esperaba_elegir` queda en true si el Dueño eligió justo antes; mismo criterio que las ventas, sin efecto en plata | no se corrige |

**Cómo se comprobó:** 13 mutaciones en una copia temporal (11 que habían sobrevivido y 2 sobre las correcciones del celular): todas hacen
fallar una prueba. Los hallazgos 1 y 8 están en la e2e de la ficha. No hubo segunda ronda con los revisores: las correcciones de código
son cortas y cada una tiene su prueba.

**No se corrigen (MENOR):** la carrera de un primer envío que sigue encolado en el servidor cuando el reintento ya preguntó (pagos la dio
por ínfima); volver a preguntar tras un PIN malo en el celular; pedir un PIN de más por una transferencia ya usada (G3, G4), y la lista
de parecidas vacía (F12).
