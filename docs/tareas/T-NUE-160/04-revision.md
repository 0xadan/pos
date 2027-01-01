# Revisión — T-NUE-160

Revisores: alcance, dinero, datos, pagos y fiscal, seguridad, pruebas, caja. Ronda 1.

| # | Revisor | Severidad | Hallazgo | Estado |
|---|---|---|---|---|
| 1 | pagos | BLOQUEANTE | La previa de devolución fallaba (`400 elegir_comprobante`) en una venta con dos pagos facturados; la pantalla no dejaba devolver. | Corregido: la previa responde con `nota_credito: true` y acepta `tramos`. `TestMonto_PreviaConDosFacturasNoPideElegir_CP136`. |
| 2 | pagos | MENOR | La pantalla tapaba el mensaje del servidor con «No se pudo calcular…». | Corregido: se muestra el mensaje del servidor (`montoRev.test.ts`). |
| 3 | datos | IMPORTANTE | Recuperar un ticket daba 500 si la oferta cambió de tipo. | Corregido: la marca se copia solo si la oferta sigue siendo `MONTO`. `TestMonto_RecuperarConLaOfertaDeOtroTipo_RN31`. |
| 4 | datos | IMPORTANTE | «Cómo le fue» contaba de menos con más de 200 tickets por día; una lectura por ticket (4,2 s con 50.000 ventas). | Corregido: consulta agregada sin tope (`pos/{servicio,adaptadores/sqlite}/monto_ventas.go`); 0,6 s. `…ComoLeFueSinTope`, `…ComoLeFueCon50000Ventas`. |
| 5 | datos | MENOR | `total >= monto/2` descartaba tickets con más de 50 % de descuento. | Corregido. `…EjemploConTicketMuyDescontado`. |
| 6 | dinero | MENOR | El ejemplo y «Cómo le fue» sumaban el recargo a mano a la base. | Corregido. `…ElRecargoNoSumaEnElEjemploNiEnComoLeFue`. |
| 7 | seguridad | MENOR | El tope de PIN de la devolución medía la plata que sale, menor que lo pagado cuando se pierde el descuento. | Corregido (decisión 76): mide el mayor de los dos. `TestMonto_PermisoDeDevolverMideLoPagado_RN21`. |
| 8 | caja | MENOR | `renglonMonto` y `usaPreviaDevolucion` contaban ajustes por monto anulados. | Corregido: se ignoran los de cantidad 0 (`montoRev.test.ts`). |
| 9 | pruebas | BLOQUEANTE/IMPORTANTE | 27 de 53 mutaciones sobrevivieron (unas 11 equivalentes): truncado del pesable, categoría excluida, recargo en la base, pausa en el % siguiente, recuperar y deshacer con pausa, $0 al despausar, reparto exacto de la devolución, previa, auditoría, aviso cruzada contra monto, `ya_mostrado`. | 16 pruebas nuevas `*MontoRev*` en `pos/dominio`, `ofertas/dominio` y `cmd/server`, todas en verde, sin defectos nuevos. «Efectivo primero» no se puede distinguir (coincide con el orden alfabético): mutante equivalente. La mutación no se volvió a correr. |
| 10 | alcance | MENOR | Falta CHANGELOG, `docs/sistema/`, ADR 0156 y propuesta 0196 (con el renglón de la caja y el ahorro neto del aviso). | F6. |

Sin hallazgos: dinero aprobó (106.553 ventas y 481.836 devoluciones al azar: nunca más de lo pagado, la total cierra exacta; 20.000 tickets sin monto idénticos a `c123461e`); alcance (maestro, `CLAUDE.md`, `.claude/`, atajos y dependencias sin cambios; nada del sorteo adelantado); seguridad (sin costos ni márgenes para el Cajero, la caja ni el celular); caja (sin teclas nuevas, el aviso no roba foco).

Conocido, fuera de la tarea: `/resultado` tarda unos 5 s con 50.000 ventas con descuento por `RentabilidadOferta`, común a todos los tipos y anterior a esta tarea (va a `docs/ideas.md`).
