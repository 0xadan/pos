# Propuesta 0124 — Un cobro que puede ser el pago de un fiado ya facturado queda A revisar

- Estado: aprobada (2026-12-25); aplicada al maestro (v3.28)
- Detectada en: auditoría del 2026-12-25, punto I24 (el Dueño aprobó trabajarlo; falta aprobar este texto)
- Requisitos: RF-81, RN-23, HU-08 y un CP nuevo
- Decisión técnica: ADR a reservar al programarla (completa los ADR 0083 y 0114)

## Motivo
Un cliente se lleva $ 4.000 fiados y pide factura: se vende con `C` y sale la Factura C. Unos días después transfiere los $ 4.000 desde su casa y nadie lo anota en su cuenta. Si esa cuenta de Mercado Pago tiene prendido «Facturarlos solos», el Cierre Z ve una transferencia sin venta y le hace **otra Factura C por la misma mercadería**. Queda facturado $ 8.000 por una venta de $ 4.000, y eso suma de más al tope del Monotributo.

El Cierre Z ya frena un cobro cuando puede ser de un ticket en espera o de un pago anotado a mano, pero no mira los fiados. La auditoría lo probó con ARCA simulada: quedaron dos facturas. El código sigue igual (`dudasDe`, en `backend/internal/pagos/servicio/facturas_cierre.go`).

Es poco frecuente, porque tienen que darse tres cosas juntas: la llave prendida (viene apagada), un fiado facturado con `C` y un pago sin anotar antes del cierre. Pero si nadie anota ese pago después, tampoco avisa nadie. Se arregla con una Nota de Crédito, si alguien se da cuenta.

**Un fiado sin factura no tiene este problema:** la factura del cobro es la única, y si después se anota el pago se une a ese cobro. Por eso la propuesta mira solo los fiados que ya tienen factura.

## Cambio en RN-23, punto 3 (una duda más)
**Texto actual:** «(d) en la misma cuenta hay ventas cobradas a mano por **otro monto** con hasta 10 minutos de diferencia; o (e) Mercado Pago **devolvió** plata de ese cobro o **no lo muestra**.»

**Texto propuesto:** «(d) en la misma cuenta hay ventas cobradas a mano por **otro monto** con hasta 10 minutos de diferencia; (e) Mercado Pago **devolvió** plata de ese cobro o **no lo muestra**; o (f) puede ser el pago de un **fiado ya facturado**: su monto es exactamente lo que falta pagar de un fiado que ya tiene factura, o el saldo completo de un cliente que tiene al menos un fiado facturado sin terminar de pagar. No cuenta un fiado sin factura (la del cobro sería la única) ni uno cuya factura se anuló entera con Nota de Crédito.»

El resto del punto 3 no cambia de texto y pasa a valer también para la duda (f):
- «**Al Cierre Z**, un cobro con cualquiera de esas dudas no se factura solo: queda **A revisar** con su motivo, pasa al día siguiente y nunca se factura solo después.»
- «**«Facturar» a mano** pide el PIN del Dueño; con cualquiera de esas dudas, […] muestra los motivos (y los pagos anotados que pueden ser) y pide una confirmación.»

## Cambio en HU-08
**Texto actual** (último escenario, queda igual): «Escenario: Un cobro con dudas queda A revisar al cierre».

**Agregar a continuación:**
```gherkin
  @PC-3
  Escenario: Un cobro que puede ser un fiado ya facturado queda A revisar
    Dado que una cuenta de Mercado Pago tiene la facturación automática activa
    Y que un cliente debe un fiado de $4.000 que ya se facturó con `C`
    Y que entró una transferencia de $4.000 que nadie anotó en su cuenta
    Cuando confirmo el Cierre Z
    Entonces ese cobro no se factura y queda "A revisar" con el nombre del cliente
    Y si después anoto el pago en la cuenta del cliente no sale otra factura

  @PC-3
  Escenario: Un fiado sin factura no frena el cobro
    Dado que una cuenta de Mercado Pago tiene la facturación automática activa
    Y que un cliente debe un fiado de $4.000 sin factura
    Y que entró una transferencia de $4.000 que nadie anotó en su cuenta
    Cuando confirmo el Cierre Z
    Entonces sale una sola Factura C por $4.000
```

## Prueba nueva en la sección de casos de prueba
**Texto actual:** no hay ningún caso que cruce un cobro recibido con un fiado facturado. El último número usado es CP-79.

**Agregar** con el siguiente número libre al aplicarla (otras propuestas pendientes también suman casos) y sumarlo a la fila OBJ-03 de 8.2:

> | **CP-NN** | Cobro sin anotar y fiado ya facturado | Cuenta con facturación automática activa; fiado de $4.000 facturado con `C` y sin pagar; transferencia de $4.000 sin anotar | El Cierre Z no la factura y queda A revisar. Con el mismo fiado sin `C`, sale una sola factura. Con la `C` anulada entera con Nota de Crédito, también sale. | Borde |

## Qué se ve en la pantalla
No hay pantallas nuevas. El dibujo se hace después de la aprobación.
- **Antes del Cierre Z**, el cobro pasa de «se facturan» a «A revisar», con el motivo «Puede ser el pago de un fiado ya facturado de Marta G.». Si coincide más de un cliente: «de 2 clientes».
- **En Cobros recibidos**, el mismo motivo en el renglón. Si es ese fiado, se anota el pago en la cuenta del cliente (`Alt+W`), como hoy.
- **Al tocar «Facturar»**, un aviso más en la ventana que ya existe: «Marta G. debe $ 4.000 de un fiado que ya tiene factura.» y «Si es ese pago, anotalo en su cuenta: facturando acá queda con dos facturas.» Se puede volver o «Facturar igual», con PIN.
- **En la ficha de la cuenta de cobro**, debajo de «Facturarlos solos», una línea fija: «Si un cliente te paga un fiado ya facturado, anotalo en su cuenta antes del cierre.» Sigue haciendo falta por los pagos en partes (ver Riesgos).

El nombre es el del cliente que tiene la deuda, no el de quien transfirió. No va a los registros, a los avisos por WebSocket ni a la IA.

## Impacto
- **Requisitos:** RN-23 punto 3, HU-08 y un CP nuevo. RF-20 y RF-81 no cambian de texto: ya remiten a las dudas de RN-23. Sin estados nuevos (7.4) y sin cambios en el modelo de datos (7.2).
- **Tareas del plan:** una tarea nueva, de esfuerzo medio, con revisión fiscal y de datos.
- **Backend:** una consulta de solo lectura de los fiados facturados que coinciden con un monto (`pagos/adaptadores/sqlite`) y un motivo nuevo, `fiado_facturado`, en `dudasDe`. Con ese único cambio quedan cubiertos el cierre, su vista previa, el control del worker antes de emitir y «Facturar» a mano. La lista de Cobros recibidos (`completarMotivos`) y el contrato de la API (`motivo_a_revisar`, `motivos[]`) suman el motivo y los datos del fiado.
- **Lo que falta pagar** es el monto del cargo menos lo ya imputado; el saldo es la suma de los movimientos del cliente. Un cargo cuenta como facturado con la marca que ya existe (`movimiento_cc.facturado`), y la vista `venta_refacturable` dice si su `C` se anuló. Esa marca no vuelve atrás: si se aprueba la propuesta 0122, no alcanza sola para una compra cuyo cobro se anuló, y se usa el mismo cálculo que define la 0122.
- **Migraciones:** ninguna obligatoria. `cobro_retencion.motivo` acepta cualquier texto. Al programarla se mide la consulta; si hiciera falta, un índice.
- **Frontend:** `cobrosFacturacion.ts`, `cobrosRecibidosVista.ts`, `FacturarCobro.svelte` y `CuentaFicha.svelte`.
- **Documentos:** ADR nuevo, CHANGELOG y la misma advertencia en `docs/runbooks/produccion-arca.md`, que hoy no la tiene.
- **Pruebas:** monto igual al fiado facturado; igual a lo que falta tras un pago parcial; igual al saldo de un cliente con fiados con y sin factura; fiado sin factura; fiado ya pagado; `C` anulada entera; dos clientes que coinciden; fiado facturado entre el cierre y la emisión; «Facturar» con y sin confirmar; y anotar el pago después sin que salga otra factura. Todas con adaptadores falsos.

## Riesgos
- **Frenar un cobro que no era.** Si por casualidad entra una transferencia por el mismo monto, queda A revisar y hay que tocar «Facturar» con el PIN. Exigir el monto exacto y un fiado ya facturado lo hace raro.
- **Que quede olvidado sin facturar.** Un cobro A revisar no se factura solo nunca más. Cuenta en «A revisar», como los demás.
- **Lo que sigue sin detectarse:** un pago en partes ($ 2.000 de un fiado de $ 4.000), uno redondeado ($ 4.100 por $ 4.050) o uno que junta algunos fiados pero no todo el saldo. Para esos casos queda la línea fija en la ficha de la cuenta.
- **Lo ya facturado dos veces no se corrige solo:** se arregla con una Nota de Crédito.

## Alternativas
- **Frenar por cualquier deuda del mismo monto, con o sin factura.** Descartada: un fiado sin factura no se duplica, y se retendrían cobros sin motivo.
- **Aceptar también montos parecidos**, como con los pagos anotados el mismo día. Ataja los redondeos, pero con muchos clientes con deuda frenaría cobros ajenos. Se puede sumar después si pasa en la práctica.
- **Frenar todos los cobros mientras exista algún fiado facturado sin pagar.** Cubre los pagos en partes, pero un solo deudor dejaría sin efecto la facturación automática.
- **Reconocer al cliente por el nombre de quien pagó.** Descartada: se guarda solo un nombre corto y muchas veces paga un familiar.
- **Solo advertir, sin cambiar el sistema.** Es lo que recomendaba el ADR 0083 (no prender la factura automática en una cuenta que también cobra deudas). Depende de la memoria y no sirve si todo entra por la misma cuenta.

## Recomendación
Aprobarla como está: monto exacto y solo fiados ya facturados. Hasta que se programe, conviene anotar los pagos de fiados facturados antes del cierre, o dejar apagado «Facturarlos solos» en la cuenta donde también se cobran deudas.

## Preguntas para el Dueño
1. ¿Alcanza con el monto exacto o querés que también frene montos parecidos? Recomendado: exacto.
2. ¿Está bien que el motivo muestre el nombre del cliente que debe, también al Cajero? Recomendado: sí, porque el Cajero anota los pagos y ya ve ese nombre en Cuentas.

## Respuesta del Dueño (2026-12-25)

Se aprobó la opción recomendada: monto exacto y fiados ya facturados; el motivo muestra el nombre del cliente que debe (2026-12-25).
