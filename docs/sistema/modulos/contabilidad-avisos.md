# contabilidad: los avisos de salud

Lo que el sistema le avisa al Dueño en Hoy, en la caja y en el Cierre Z: qué avisos hay, cuándo sale cada uno y cómo
sumar otro. Leelo antes de programar un aviso, porque puede que ya exista. No cubre los mensajes de una acción que
falló ni las alertas de compras. El índice está en [contabilidad](contabilidad.md).

## Para qué está

Juntar en una lista, ordenada con lo grave primero, lo que alguien tiene que resolver. **Una fuente que falla se saltea y
las demás siguen**: nada de esto frena una venta ni un cierre. No se guardan: se calculan cada vez que se piden
(`GET /api/salud/avisos`).

## Los que hay

La mayoría de los textos está en `backend/internal/contabilidad/dominio/salud.go`; los que vienen de otro módulo, en su
función de `backend/cmd/server/`. «Grave» es el nivel que manda el servidor.

| Código | Cuándo sale | Grave |
| :--- | :--- | :--- |
| `BACKUP_NO_CREADO` | La última copia falló, o falta la contraseña de las copias | Sí |
| `BACKUP_NO_SUBIDO` | **La última copia no subió a Drive**: apenas falla un intento, o si hay que volver a autorizar la cuenta. No cuenta días. Si la última se hizo a mano y no se subió, avisa de la anterior que falló, si después no subió ninguna. Sin cuenta de Drive no sale | |
| `RESTAURACION_SIN_PROBAR` | Hace un mes o más que no se prueba recuperar una copia, o nunca se probó, y la última copia salió bien | |
| `DISCO_CASI_LLENO` | Queda menos libre que `disco_libre_min_pb` | |
| `CERTIFICADO_POR_VENCER`, `CERTIFICADO_VENCIDO` | El certificado de ARCA vence en 30 días o menos; ya venció | El segundo |
| `PENDIENTE_CAE` | Hay facturas trabadas | |
| `FACTURA_RECHAZADA` | ARCA rechazó una factura y sigue sin resolver | Sí |
| `TOPE_ANUAL_ALTO` | Un CUIT llegó al 80 % de su tope anual, o lo pasó | Si lo pasó |
| `IMPRESORA_SIN_RESPUESTA` | La PC no puede usar la impresora | Sí |
| `CUENTA_MP_REVISAR` | Mercado Pago no reconoce la clave de una cuenta, o no se la puede descifrar | Sí |
| `COMISION_DISTINTA` | Mercado Pago cobra otra comisión que la cargada, o no hay una cargada. Pide un mínimo de pagos y de diferencia (`comision_aviso_…`, en `config/rentabilidad.json`) | |
| `TOPE_SIN_CARGAR`, `FACTURADO_AFUERA_SIN_CARGAR` | A un CUIT le falta el tope o lo facturado por afuera | |
| `PRIMER_USO_PENDIENTE` | Quedó salteado un paso de la primera vez | |
| `TURNO_SIN_CERRAR` | El turno lleva más de 18 horas abierto | |
| `RELOJ_SIN_CONFIRMAR` | La hora no se confirmó por internet. Grave si además es anterior a lo último anotado | A veces |
| `HORA_POSTERIOR_EN_TURNO` | En el turno hay algo anotado con una hora más de 1 minuto posterior a la de ahora | |
| `PIN_BLOQUEADO` | Se bloqueó un PIN en las últimas 24 horas | |
| `LOTES_SIN_CONTROLAR` | Un lote de tarjeta lleva más de `lotes_dias` sin controlar. Solo con la llave `controlar_lotes`, que viene apagada | |
| `DEUDA_VENCIDA` | Hay clientes con la deuda vencida | |

Los `PAGO_PROVEEDOR…` que aparecen al lado, en Hoy y en la ventana de avisos, no salen de acá: son los pagos anotados en
la agenda de compras.

## Servicios principales

Son tres listas, una adentro de la otra, en `backend/internal/contabilidad/servicio/`:

| Función | Suma | Quién la usa |
| :--- | :--- | :--- |
| `avisosDeSalud` (`salud.go`) | Copias, disco, ARCA, tope e impresora | La respuesta de la vista previa, que suma `HORA_POSTERIOR_EN_TURNO`, y la del Cierre Z |
| `Avisos` (`salud.go`) | Lo que se conecta con `ConAvisosExtra`: Mercado Pago, comisiones, tope sin cargar y primer uso | `AvisosPantalla` |
| `AvisosPantalla` (`salud_deuda.go`) | Lo del momento: turno, reloj, PIN, lotes y deuda | La ruta |

**El papel del Cierre Z no lleva avisos**, y su pantalla no usa los de esa respuesta: los pide a la ruta y los filtra con
`avisosParaCierre`.

Las fuentes de otros módulos se conectan en `backend/cmd/server/`: `salud.go`, `avisos_mp.go`, `avisos_tope.go`,
`avisos_comision.go` y `primeruso.go`.

### Los umbrales

Están en `config/salud.json` y se leen al arrancar (`ParsearConfigSalud`). `lotes_dias` puede faltar y vale 3.
**Cualquier otro error descarta el archivo entero**: si falta `disco_libre_min_pb`, si hay un nombre desconocido o un valor
fuera de rango, rigen los dos de fábrica y queda anotado en el registro del servidor. Un valor nuevo tiene que poder
faltar, como `lotes_dias`: las PC instaladas no lo traen.

## Sumar un aviso

1. **Que no esté en la tabla.** Si se parece a uno, decidí con el Dueño si lo cambia, lo reemplaza o conviven.
2. **El código y el texto**, en `backend/internal/contabilidad/dominio/salud.go`, con su prueba.
3. **La fuente.** Un dato de otro módulo se le pide a ese módulo y se conecta en `backend/cmd/server/` con
   `ConAvisosExtra`. Si depende del momento, en `AvisosPantalla`.
4. **Quién lo ve**, en `frontend/src/lib/salud.ts`. **Uno nuevo sale también en la caja y en el Cierre Z**, salvo que
   esté en `SOLO_EN_HOY`, `FUERA_DE_CAJA` o `FUERA_DEL_CIERRE`. En la caja lo ve solo el Dueño y con el ticket vacío,
   salvo el de la impresora (`avisosDelSistema`, `lib/avisosCaja.ts`), y se pide al abrir el turno o al cargar la
   pantalla. Todo esto solo lo esconde: si el Cajero no tiene que recibirlo, se saca en `avisosSalud`
   (`backend/internal/contabilidad/adaptadores/http/salud.go`).
5. **Cómo se ve.** Son dos lugares, y cada uno tiene su botón y su frase:
   - **Hoy**, en `frontend/src/lib/hoyVista.ts`: `PARA_TENER_EN_CUENTA` lo pasa de «Hay que resolver» al grupo tranquilo,
     `DETALLE_HOY` es la frase de abajo, `EN_AMBAR`, el color y `accionDeAviso`, el botón.
   - **La ventana de avisos** (`frontend/src/components/salud/ModalAvisos.svelte`), que se abre desde la caja, Hoy y el
     Cierre Z: solo lo grave va en «Hay que resolver». El botón está en `accion`, y desde el Cierre Z no hay. La frase
     sale de `DETALLE_POR_CODIGO` (`lib/saludVista.ts`), que también usa Hoy si no tiene la suya, o de `renglon`.
   - Todo `BACKUP_…` ya lleva «Ir a Copias» en los dos. En la ventana, `BACKUP_NO_SUBIDO` ya dice hace cuántos días no se
     sube una copia, si son 2 o más.

## Pruebas que lo cuidan

En `backend/`: `salud_test.go` de `internal/contabilidad/dominio/`, `servicio/` y `adaptadores/http/`, y
`cmd/server/salud_test.go`. En `frontend/`: `src/lib/salud.test.ts` (qué se ve en la caja y en el cierre),
`saludVista.test.ts`, `src/views/Hoy.test.ts` y `e2e/salud.spec.ts`.
