# 0083 — Sin facturas duplicadas: cobro de deuda, restauración y arranque

- Estado: aceptada (2026-12-22; el Dueño delegó las decisiones de la auditoría)
- Origen: `docs/auditorias/2026-12-22-backend.md`
- Requisitos: RN-04, RN-23.3, RN-01, RF-89, RF-74, RN-19; completa los ADR 0035, 0039, 0040 (punto 10) y 0047

## 1. Cobro de deuda por transferencia y cobros recibidos
- El `PAGO` manual por transferencia de `Alt+W` es candidato a vincularse con un cobro recibido, igual que el de una venta (ADR 0035: cuenta, monto exacto, ventana de RN-03, par único).
- El vínculo se busca en la transacción del cobro y **antes** de publicar `CobroCCFacturacionPedida`. Si falla, se deshace solo el vínculo (savepoint) y queda `VINCULO_COBRO_FALLIDO`: la deuda ya se cobró.
- `planCC` no factura un pago cuyo cobro recibido ya tiene comprobante, en cualquier estado (como `planVenta`).
- Si ese ingreso se facturó entero y solo una parte de la deuda era facturable, **la factura queda como está** y la conciliación avisa con `monto_distinto`. No sale ninguna Nota de Crédito sola; con una NC hecha por el Dueño el aviso desaparece.
- La conciliación cuenta la factura del cobro vinculado como la del pago.

**Límite conocido:** la ventana es la de RN-03, y en `Alt+W` se mide desde el registro del cobro (3 minutos antes, 5 después). Una transferencia hecha mucho antes no se vincula y puede salir con dos facturas. Cambiarlo toca RN-03: necesita una propuesta. Hasta entonces, no activar la facturación automática en una cuenta que también cobra deudas.

## 2. Después de restaurar, nada se factura solo
La base restaurada no conoce lo facturado después del backup. `pos-server restaurar-backup` (con o sin `--volver-atras`), sobre la base ya descifrada y **antes de instalarla** (si falla a mitad de camino, no queda en su lugar una base que factura):
- **Pausa la facturación automática** de todas las cuentas que la tenían activa, conserva su rubro y audita cada una con `FACTURACION_COBROS_CAMBIADA` (`motivo: restauracion`). Reanudar es a mano, con PIN, y vale desde ese momento (RN-23.2).
- **Detiene los comprobantes `PendienteCAE` sin número**: el próximo intento de su `ComprobanteEmisionPedida` pasa a `9999-12-31`. Se sueltan de a uno con «Destrabar» en Facturas pendientes (PIN y auditoría `SERIE_DESTRABADA`), después de mirar en ARCA. «Reintentar ahora» las rechaza: no pide PIN y acá se decide si se emite, no cuándo. Sin estados ni columnas nuevas.
- Un comprobante **con número guardado no se detiene**: la emisión consulta `FECompConsultar` antes de reenviar (ADR 0039).
- En Facturas pendientes, una detenida tiene motivo `DETENIDA` (derivado de `proximo_intento`, sin estado nuevo), con alerta y con la acción «Destrabar».
- El comando dice qué quedó en pausa y cómo seguir.

La vuelta atrás automática de una actualización fallida (`actualizar-guardia`, `REVERTIR`) no pausa nada: restaura el backup hecho un momento antes, y con el punto 3 una versión que no levanta no llega a emitir.

**Límites conocidos:** una detenida que ya estaba en ARCA queda a la vista como pendiente, porque un `PendienteCAE` sin número no se puede descartar; no se vuelve a emitir. Un evento de facturación todavía sin comprobante en el backup (falta el punto de venta, o el backup cayó en ese segundo) no se detiene. Un cobro con QR o terminal que en el backup estaba abierto se vuelve a consultar en Mercado Pago y, si se pagó, se confirma y se factura: el comando avisa, no lo frena (es plata cobrada). `volver-atras.sh` corre el binario de la versión anterior: si es previa a este ADR, no pausa nada.

## 3. Orden del arranque
`run` toma el puerto **antes** de abrir la base, arma todo lo que puede fallar y recién entonces recupera el outbox y arranca los workers, pollers y subidas. Un segundo `pos-server` termina sin tocar el trabajo del primero, como suponía el ADR 0039 (punto 2). Hasta `Serve`, los pedidos esperan en la cola del sistema operativo.

## 4. Restaurar sin perder lo que había
- La base, la configuración y los secretos anteriores se guardan como `.rollback` hasta que la base restaurada abrió, migró y quedó auditada. Si algo falla antes, vuelven a su lugar (también en `REVERTIR`). Un corte de luz en ese rato los deja en `.rollback`; repetir el comando no los borra: los guarda como `.anterior-<fecha>` y lo dice.
- **Base actual dañada** (`SQLITE_CORRUPT`, `SQLITE_NOTADB` o 0 bytes; no permisos ni versión): no hay PIN que verificar ni pérdidas que contar. Se avisa, se pide escribir `VOLVER` y la frase del backup, y la base rota queda aparte como `pos.db.danada-<fecha>`. La restauración se audita sin `autorizado_por` y con `base_danada: true`. Quien puede correr el comando ya puede leer esos archivos: no se afloja ningún control real.
- Un error al copiar (disco lleno) corta la instalación en vez de darla por buena, y cada archivo se sincroniza.
- Los temporales con la base sin cifrar se borran si el backup falla y, al arrancar, los que llevan más de una hora (con otra pasada a las dos horas).

## 5. Cobros recibidos: leer todo lo que falta
Complementa el ADR 0033.
- Se lee **desde la última consulta** (con 5 minutos de solape) y como máximo 30 días hacia atrás; las 24 h quedan para la primera vez. Antes, con la PC apagada más de un día, esos cobros no aparecían nunca.
- Se lee por tramos de un día, del más viejo al más nuevo, y `ultima_consulta_en` avanza solo hasta donde se guardó. Un corte o un 429 sigue desde ahí en la vuelta siguiente. El candado de la cuenta se suelta entre tramos: la caja no espera.
- Si un tramo tiene más de 150 pagos (`FiltroPagos.Completa` → `ErrMPLecturaCortada`), se parte a la mitad hasta que entra. La búsqueda de la caja (ADR 0032) no cambia.
- Lo que se factura solo no cambia: rige `facturar_desde`, el plazo de 5 días y el tope (RN-23).

## Enmienda del 2026-12-29: un corte al recuperar por terminal se arregla repitiendo
Origen: FIX-20261229-simulacion-3, G2 (T-PC6-15). Cambia el primer renglón del punto 4: repetir el comando ya no guarda los `.rollback` como `.anterior-<fecha>`.

- `restaurar-backup` deja la marca «aplicando» antes de mover nada, igual que la pantalla. Prender la caja o repetir el comando repone lo anterior y recién entonces pide el PIN y la contraseña. Antes, según dónde se cortara, la base de la copia quedaba puesta: no se podía entrar con el PIN de siempre, o se podía repetir sin PIN.
- `REVERTIR` (`actualizar-guardia`) sigue sin marca: con marca, un corte al final repondría la base nueva con el programa viejo.
- Sin marca y con una base ya puesta, lo que se saca al reponer se guarda como `.anterior-<fecha>`: no se puede saber cuál es la buena.
