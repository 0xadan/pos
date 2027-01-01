# pagos: cuentas y comisiones

Las cuentas donde entra la plata, cómo se conectan con Mercado Pago y qué comisión cobra cada una. Leelo si vas a
tocar Configuración › Cuentas de cobro o el cálculo de comisiones. Los pedidos de cobro están en
[Intentos y Mercado Pago](pagos-mercadopago.md). El índice está en [pagos](pagos.md).

## Para qué está

Una **cuenta de cobro** es un lugar donde entra plata digital: una cuenta de Mercado Pago, una cuenta bancaria o
una terminal de tarjeta. Cada una pertenece a un CUIT, y **ese CUIT es el que factura lo que entra ahí**. Elegir la
cuenta al cobrar es elegir quién factura.

Hay dos tipos, y el tipo no se elige: cambia solo al conectar o quitar Mercado Pago.

| Tipo | Qué puede hacer |
| :--- | :--- |
| `MANUAL` | El cajero mira el pago por su cuenta y lo anota |
| `MP` | Tiene un token: el sistema puede crear órdenes y buscar pagos |

Cada cuenta dice además qué medios admite (transferencia, QR, tarjeta). La tarjeta se puede limitar a «solo a
mano» o «solo Point».

## Cuándo una cuenta cobra sola

Conectar una cuenta **no alcanza**. Tienen que estar las dos cosas:

1. **La llave general**, en `config/features.json`: `mp_integracion_enabled`. Para el Point, además, `mp_point` en
   la lista `terminales`. Las dos vienen apagadas.
2. **Los datos de la cuenta**: para QR, una caja de Mercado Pago elegida; para Point, una terminal; para
   transferencia, nada más que el token.

Si falta algo, el mismo medio se ofrece a mano. La pantalla hace la misma cuenta en `usaQRIntegrado`,
`usaPointIntegrado` y `usaTransferenciaIntegrada` (`frontend/src/lib/cobroQR.ts`), y `llavesPorPrender` arma el
aviso de qué falta prender. El servidor vuelve a controlar al abrir el cobro (`CajaQR`, `CuentaPoint` y
`CuentaTransferencia`, en `backend/internal/pagos/servicio/`).

## Conectar Mercado Pago

Lo hace `ConectarMP` (`backend/internal/pagos/servicio/mercadopago.go`):

1. Le pregunta a Mercado Pago de quién es el token. Sin respuesta, no se guarda nada.
2. Rechaza el token de otro CUIT: la factura saldría a nombre de otra persona. Si Mercado Pago no informa el CUIT, no
   hay con qué comparar y lo acepta.
3. Rechaza un usuario de Mercado Pago que ya está en otra cuenta activa, y cambiar el usuario de una cuenta que ya
   tiene pagos.
4. Pide el PIN del Dueño, repite los controles adentro de la transacción, guarda y audita.
5. Avisa a `pos` y a `contabilidad` para que vuelvan a consultar esa cuenta, si la habían frenado.

**El token se guarda cifrado** (`backend/internal/pagos/adaptadores/sqlite/token.go`). El cifrado incluye el número
de la cuenta, así que copiar el valor a otra fila no sirve. Ninguna respuesta de la API lo devuelve: la pantalla
solo sabe si hay uno. Para reemplazarlo se conecta de nuevo.

`QuitarMP` borra el token y vuelve la cuenta a `MANUAL`. Recuerda el usuario de Mercado Pago, y apaga «Ver los
cobros» y la factura automática.

### Cuándo no se puede cambiar

| Cambio | Se frena si | Por qué |
| :--- | :--- | :--- |
| Elegir otra caja o terminal | Hay un cobro abierto en la cuenta | La orden está en la caja o terminal vieja |
| Quitar Mercado Pago, dar de baja, conectar otro usuario | Hay un cobro abierto, o un pago de una deuda que llegó tarde y nadie resolvió | Sin el token viejo no se puede averiguar qué pasó con esa plata |
| Cambiar el CUIT | La cuenta ya tiene cobros | Lo cobrado se factura con el CUIT de la cuenta |

### La salud de la conexión

`anotarMP` (`backend/internal/pagos/servicio/conexion_mp.go`) anota si el token anda con las consultas que ya se
hacen: no agrega ninguna. Un corte de internet no cambia nada; un rechazo del token, sí. Con el token rechazado, o
guardado de forma que no se puede descifrar, aparece un aviso grave en Hoy (`backend/cmd/server/avisos_mp.go`).

## Comisiones

Son dos números distintos, en dos tablas, y no se mezclan:

- **La cargada** (`comision_cobro`): la que escribió el Dueño, por medio, cuotas y fecha desde la que vale. Se
  usa para calcular la ganancia cuando no se conoce la real. Cambiarla agrega una fila.
- **La informada** (`comision_informada`): la que Mercado Pago dice que cobró en cada pago. Se anota cada vez que
  una búsqueda trae el pago. No hay consultas aparte.

`TarifaVigente` (`backend/internal/pagos/dominio/comision.go`) busca la cargada para un día. Si no hay una para
esas cuotas, en tarjeta usa la de un pago.

`CompararComisiones` (`comision_informada.go`, al lado) mira los pagos recientes. Si la cobrada se aparta de la
cargada, o no hay ninguna cargada, avisa en Hoy. Cuántos días, cuántos pagos y cuánta diferencia hacen falta está en
`config/rentabilidad.json`. **Nada se corrige solo**: «Usar desde hoy» carga una comisión nueva, con PIN.

**La comisión más alta** (`ComisionMasAlta`, `pagos/dominio/comision_alta.go`) es la mayor tarifa vigente de transferencia,
QR y tarjeta en un pago, entre las cuentas activas; sin ninguna, 0. La usa el piso de las [ofertas por categoría](ofertas-categoria.md#quién-participa).
Cuando cambia (una tarifa nueva, una que empieza a regir, o la baja o reactivación de una cuenta), `pagos` avisa a `ofertas`
por el puerto `AlCambiarComisiones` (`pagos/adaptadores/ofertas/adaptador.go`), dentro de la misma transacción.

## Trampas

- **Guardar sin cambios no pide PIN** ni deja auditoría: el servicio compara antes.
- **`admite_tarjeta_manual` y `admite_point` vacíos no son «no»**: valen lo mismo que `admite_tarjeta`.
- **Las terminales a mano van una por cuenta.** Los lotes se distinguen por cuenta y número: dos terminales en la
  misma cuenta mezclarían sus lotes.
- **Un token rechazado frena la cuenta, no el sistema.** `pos` deja de consultarla hasta que se reconecta o se
  toca «Verificar». Ese freno está en memoria: después de reiniciar se prueba otra vez.
- **`ModificarCuenta` no puede volver una cuenta de tipo `MP`.** El único camino es `ConectarMP`.

## Pruebas que lo cuidan

En `backend/internal/`:

- `pagos/servicio/mercadopago_test.go`: conectar, quitar, elegir caja.
- `pagos/servicio/tarjeta_separada_test.go`: solo a mano o solo Point.
- `pagos/servicio/token_ilegible_test.go` y `conexion_mp_test.go`: el token que dejó de andar.
- `pagos/servicio/comisiones_test.go` y `pagos/dominio/comision_informada_test.go`.
- `pagos/adaptadores/sqlite/token_test.go`: que el token no quede a la vista.

En la pantalla, `frontend/src/lib/configuracionQR.test.ts`.

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| Qué se exige en una cuenta | `ValidarCuentaCobro` (`backend/internal/pagos/dominio/entidades.go`) |
| Cuándo se ofrece un medio integrado | `frontend/src/lib/cobroQR.ts` **y** el control del servidor |
| Qué frena un cambio de conexión | `sinCobroAbierto` y `sinPlataPendiente` (`backend/internal/pagos/servicio/intentos.go`) |
| Cuándo avisa por una comisión distinta | `config/rentabilidad.json`; la cuenta, en `CompararComisiones` |
| Por qué se decidió así | `docs/decisiones/0029-cuentas-cobro-mercado-pago.md`, `0127-comision-informada.md` y `0130-control-lotes-tarjeta.md` |

## Copia para el celular (T-AND2-01, ADR 0148)

`GET /api/celular/copia/cuentas` da las cuentas activas con nombre, rubro y medios, sin claves ni alias. Dueño y Cajero.
