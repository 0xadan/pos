# Cierre — T-NUE-161 Sorteo con cupones

## Resumen
- Ofertas tiene la pestaña «Sorteos»: un sorteo con nombre, premio, fechas, un número cada cierto monto, tope por compra,
  plazo para retirar y enlace de WhatsApp opcional (RF-100, RN-32). Uno solo activo por vez.
- Cada venta confirmada que llega al monto saca un cupón aparte del ticket, con todos sus números. Nada del sorteo frena el
  cobro (CP-138, CP-148). Una venta sin sistema no da números (RF-95).
- Devoluciones: los números que sobran se anulan en la misma transacción de la devolución, sin savepoint (CP-139, decisión 80).
- Cupón impreso por el outbox: idempotente, sin vencimiento, reintenta con la impresora apagada y queda «Sin imprimir» hasta
  que sale (CP-140). Reimprimir un cupón ya impreso pide PIN (decisión 81).
- Ganador con `crypto/rand`, PIN siempre, una sola vez; «Elegir otro» si vence el plazo o el número queda anulado (CP-141,
  CP-142). Retiro con confirmación y consumo interno «Premio de sorteo» (RF-51).
- Cupón gratis con tope diario de 10 y PIN pasado el tope (CP-149). El Cajero imprime cupones gratis desde Ofertas · Sorteos,
  sin costos (decisión 46).
- Documentado en esta entrega: CHANGELOG, `docs/sistema/` (módulo nuevo `modulos/ofertas-sorteos.md`, flujo nuevo
  `flujos/sorteo.md`; enlaces en ofertas, flujo de ofertas, hardware, devolución, cobro, segundo plano, permisos y datos de
  ofertas; fila en la puerta de entrada `README.md`), ADR 0157, propuesta 0197, `docs/ideas.md` (tres pendientes).
- Teclas: sin teclas nuevas (hueco 22 del análisis: Enter, Esc y Tab, como en las demás listas). `config/atajos.json` y la ayuda `H` no cambian.
- Sin push.

## Estado de la documentación
- **No corrió.** `python3 -B scripts/documentacion/generar.py` falla antes de escribir nada, por el código de
  `backend/internal/hardware/hardware.go` (ver «Pedidos al orquestador»). Por eso `docs/sistema/generado/` (rutas, tablas,
  columnas, eventos, configuración) **no está regenerado** y `--check` sale con 1. Los demás documentos están revisados a
  mano: tamaños (todos dentro del tope), enlaces y nombres en backticks (los símbolos existen en el código).
- Los pasos de `make lint` y la regeneración quedan para cuando el generador corra.

## Archivos (solo documentación)
- `CHANGELOG.md`: entrada «Sorteos con cupones» arriba de «Ofertas por monto», en «Sin publicar».
- `docs/sistema/modulos/ofertas-sorteos.md` (nuevo, 191 líneas) y `docs/sistema/flujos/sorteo.md` (nuevo, 101 líneas).
- `docs/sistema/README.md` (una fila en «Si querés cambiar X»), `modulos/ofertas.md` (una fila; queda en 200 líneas, el tope),
  `modulos/hardware.md` («El cupón del sorteo»), `modulos/pos-cobro.md` («Sorteo en la confirmación»),
  `flujos/devolucion.md` («Con sorteo»), `flujos/ofertas.md` («Sorteo con cupones»), `flujos/permisos-y-pin.md` (PIN del
  sorteo), `arquitectura/segundo-plano.md` (cupón sin vencimiento), `datos/ofertas-carteles-etiquetas.md` («Sorteos»,
  las ocho tablas).
- `docs/decisiones/0157-sorteo-con-cupones-numeros-en-la-venta-y-cupon-por-outbox.md` (nuevo) y su fila en
  `docs/decisiones/README.md`.
- `docs/propuestas/0197-sorteo-con-cupones-estado-tablas-auditoria-y-topes.md` (nuevo) y su fila en
  `docs/propuestas/README.md`. No se tocó `docs/analisis-funcional.md`.
- `docs/ideas.md`: «Pendientes de T-NUE-161, sorteo con cupones».
- `docs/tareas/T-NUE-161/06-cierre.md` y `ESTADO.md`.
- No se tocó: `CLAUDE.md`, `.claude/`, `docs/analisis-funcional.md`, `docs/PLAN_IMPLEMENTACION.md`, código ni pruebas.

## Arreglos de la revisión, documentados como hechos (el orquestador confirma)
- Reimpresión de un cupón ya impreso con PIN y auditoría `SORTEO_CUPON_REIMPRESO` (decisión 81).
- El PIN errado muestra `intentos_restantes` («Te quedan 3 intentos.»).
- Base de la compra y lo devuelto con el mismo reparto de centavos: una devolución total deja cero números.
- Trigger de un retiro por sorteo (migración `0151`, solo agregado). Confirmar el texto del trigger contra el código.
- Arreglos menores de pantalla (textos de error y vista del cupón). Sin detalle propio en la documentación.

## Evidencia de F5 pendiente
- En F3 (`03-implementacion.md`): `sorteo_outbox` 9/9, `sorteo_test` 13/13, `sorteo_ganador` 5/5, `sorteo_venta` 7/10 (las
  tres rojas son datos de las pruebas, no del código). Las 96 de la pantalla en verde.
- Falta correr `make test`, `make test-frontend`, `make lint` y las e2e de `scripts/agentes/specs_afectadas.py`. No se corrió nada
  en esta entrega.
- `TestCategoria_TicketEnormeEsRapido` dio 101 ms contra 100 ms bajo carga (ya anotada en `docs/ideas.md`).
- Sin cubrir por pruebas (`03-implementacion.md`): QR integrado, Point, venta sin sistema y dos ventas a la vez, con su
  medición de 10.000 números pendiente.

## Pedidos al orquestador (antes del commit)
> Hechos el 2027-01-01: `hardware.go` registra el manejador llamando directo a `m.man.CuponSorteo()` (se conserva el `if` porque
> puede ser nulo sin sorteos), `generar.py` corrió y `--check` da «Documentación al día».

1. **El generador no corre con `hardware.go` como está.** `backend/internal/hardware/hardware.go` registra el cupón con
   `if cupon := m.man.CuponSorteo(); cupon != nil { o.Registrar(..., cupon, ...) }`. El generador toma `cupon` como el
   propio receptor y falla con «no pude ubicar el manejador Modulo (0 candidatos)». Sugerencia: registrar directo
   `o.Registrar(servicio.EventoCuponSorteoImpresionPedida, m.man.CuponSorteo(), outbox.Politica{MaxIntentos: outbox.SinTope})`,
   sin variable ni `if`, con `CuponSorteo()` que devuelva siempre el manejador. Quien lo cambie es el que corre `generar.py`.
   No lo toqué: es código.
2. Después de ese cambio: `python3 -B scripts/documentacion/generar.py` y luego `--check` (ver que `generado/` quede al día).
3. Después, `python3 scripts/agentes/generar.py` solo si cambió `.agents/` o `CLAUDE.md` (no cambió en esta tarea).

## Entrada de CHANGELOG
```markdown
- **Sorteos con cupones.** En Ofertas, pestaña «Sorteos», armás un sorteo con nombre, premio (productos de tu catálogo con su cantidad), fechas de compras y del sorteo, un número cada cierto monto (por ejemplo, uno cada $10.000) y un tope por compra. Cada venta confirmada que llega al monto saca un cupón aparte del ticket, con todos sus números; el cupón sale después del ticket y no frena el cobro. Si la impresora está apagada, el cupón queda «Sin imprimir» en Sorteos y sale solo cuando la prendés (en hasta 10 minutos). Los cupones gratis dan un número sin compra, hasta 10 por día; el 11 te pide el PIN del Dueño. Elegir el ganador es solo tuyo, con tu PIN, al azar y una sola vez: si venció el plazo para retirar o el número quedó anulado por una devolución, podés elegir otro. «Marcar el premio como retirado» saca los productos del stock como consumo interno, con confirmación. Si devuelven algo, los números que corresponden a lo devuelto se anulan solos; si devuelven después de sortear, el ganador queda anulado y podés elegir otro. Reimprimir un cupón que ya salió pide tu PIN y queda registrado. Un sorteo activo no se cambia si ya hay números entregados, salvo el nombre y el enlace del grupo de WhatsApp. En la caja, el Cajero imprime cupones gratis y ve el sorteo en marcha, sin costos ni tu margen. Ves cuánto cuesta el premio y cuánto tenés que vender de más para cubrirlo. Las ventas anteriores no cambian. Antes de anunciar un sorteo, consultá la parte legal (T-NUE-161, ADR 0157; la propuesta 0197 espera tu aprobación).
```

## Mensaje de commit propuesto
```text
T-NUE-161: sorteo con cupones
```

## Pedidos al Dueño
1. **Láminas.** `docs/tareas/T-NUE-161/laminas.md`: las 21 nuevas no están aprobadas (ofertas las aprueba solo él). Las
   preguntas son las de «Para que mire el Dueño» de ese archivo. Las diez aprobadas no se tocaron.
2. **Propuesta 0197.** Nueve preguntas al final del archivo: estado del sorteo y sus transiciones, tablas fuera de la 7.2 y
   columnas que no coinciden, auditoría (incluido el fallo del sorteo en una venta), suspensión hasta tener ganador, edición
   con números entregados, confirmación al retirar, reimpresión con PIN, topes (100 números, 365 días) y textos nuevos.
3. **`.claude/rules/impresion.md`** (no editada). Dos cambios:
   - Cupón del sorteo: no vence ni se descarta a los 120 s; reintenta hasta que sale. Texto propuesto: «El cupón de un sorteo
     (`CuponSorteoImpresionPedida`) sale después del ticket y no vence: reintenta hasta imprimirse, con espera de hasta 10
     minutos. Una venta del celular también lo imprime solo; el ticket sigue sin salir solo desde el celular (ADR 0144).»
4. **`.claude/rules/seguridad.md`** (no editada). Texto propuesto: «Sorteos (T-NUE-161, ADR 0157): elegir el ganador y
   reimprimir un cupón ya impreso piden el PIN del Dueño aunque esté verificado, y ese PIN vale solo para esa acción. El
   Cajero ve el sorteo en marcha sin costos ni margen, y el cupón gratis pide PIN solo pasado el tope diario. Marcar el
   premio como retirado no pide PIN, pero pide confirmación y audita `SORTEO_PREMIO_RETIRADO`.»
5. **`.claude/rules/cobros.md`** (no editada). Texto propuesto, en «Devolución»: «En una devolución, los números de sorteo
   que corresponden a lo devuelto se anulan en la misma transacción, sin savepoint: si no se anulan, la devolución no queda
   hecha.» Y en la venta: «Los números de sorteo se asignan en la transacción de la venta, dentro de un savepoint: si fallan,
   la venta se cobra igual, sin números.»
6. **`.claude/rules/dinero.md`** (no editada). Texto propuesto: «Las ventas de más de un sorteo se redondean hacia arriba al
   peso (`shared/dinero`, `VentasDeMas`). Con margen de 0 o menos, o sin ventas, no se calcula.»
7. **Consulta legal.** Antes de anunciar un sorteo, la parte legal (propuesta 0192). Esto no bloquea la implementación.

## Pasos [Persona]
Con la TM-T20 real y un sorteo de prueba (no un sorteo que se anuncie). Antes, cargar el premio y el enlace de prueba.

1. **Cupón con compra.** Vender con un monto que llegue a dos o tres números. Mirar:
   - el cupón sale después del ticket y el ticket no espera al cupón;
   - el corte del cupón queda aparte del ticket y no se abre el cajón por el cupón;
   - los números se leen a distancia, tres por renglón, en triple tamaño;
   - el nombre del sorteo en doble alto y ancho, partido en dos renglones si es largo; acentos bien.
   Anotar: si algo se corta, se mancha o queda fuera del papel.
2. **Cupón gratis.** Imprimir un cupón gratis desde Ofertas · Sorteos como Cajero. Mirar: un solo número; el contador «Hoy
   n de 10»; que el 11 pide PIN. Anotar: si el PIN se pide como dice la pantalla.
3. **Reimpresión.** Reimprimir un cupón que ya salió. Mirar: banda negra «REIMPRESIÓN» arriba, con letra blanca; los mismos
   números; que pida PIN. Anotar: si la banda se lee bien o si hace falta negrita.
4. **QR.** Cargar el enlace real del grupo. Con un celular, escanear el QR del cupón. Tiene que abrir el grupo (o el canal).
   Anotar: si abre, si el QR se lee a la primera y el tamaño del papel.
5. **Nombre largo.** Un sorteo con un nombre de más de 21 letras. Mirar: parte en dos renglones y no se corta una palabra.
6. **Cinco cifras.** Los números de cinco cifras recién aparecen con más de 9999 números en el sorteo, así que este paso
   puede no hacerse en la prueba. Si se hace: dos por renglón, centrados y sin cortarse. Si no se llegó, anotarlo como no probado.
7. **Sin enlace.** Un sorteo sin enlace. Mirar: no sale el QR ni las dos frases del grupo; el papel termina prolijo.
8. **Impresora apagada y prendida.** Apagar la impresora. Vender. Mirar: la venta se cobra igual, Sorteos dice «Sin imprimir»,
   la caja no avisa. Prender la impresora. Mirar: el cupón sale solo, una vez, en hasta 10 minutos. Anotar: cuánto tardó; si
   salió repetido (una escritura cortada puede repetir papel con los mismos números, no da ventaja a nadie).
9. **El cupón antes que el ticket.** Si el ticket espera el CAE (factura), el cupón puede salir antes. Mirar si se entiende
   el orden. Anotar: si el cliente se confunde.
10. **Consulta legal.** Antes de anunciar el sorteo, confirmar con la parte legal (propuesta 0192). No anunciar sin eso.

Para cada paso, anotar en `docs/tareas/T-NUE-161/ESTADO.md`: fecha, qué pasó, foto o descripción del papel. Si algo no
coincide con lo de arriba, no seguir con el sorteo real: avisar al orquestador.
