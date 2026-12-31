# compras_ia: el asistente

El chat donde el Dueño pregunta «¿qué se vendió más esta semana?» o pide «armame una oferta con esto». Leelo si vas a
agregar algo que pueda consultar, un borrador nuevo, o si una pregunta se corta. La clave, las llaves y los cupos están en
[compras_ia](compras_ia.md). Las rutas cortas cuelgan de `backend/internal/`.

## Para qué está

El modelo de IA no ve la base. Solo puede pedir una de **23 funciones** fijas: 19 que leen y 4 que dejan un borrador. El
servidor la ejecuta, le devuelve el resultado y el modelo decide si pide otra o contesta. Quien manda es el servidor, que
corta cuando se llega a un límite.

El Dueño lo usa en la PC y en el celular (T-AND1-03): son las mismas rutas, el mismo cupo y las mismas conversaciones. En el
celular están abiertas solo para el Dueño con su llave; «Armar una oferta con estos» sigue solo en la PC.

## Servicios principales

### Una pregunta, paso a paso

`Consultar` (`compras_ia/servicio/asistente.go`):

1. **Controla sin gastar cupo:** que el Dueño esté verificado, las llaves, la clave, el texto, la foto si hay, que no haya
   otra pregunta en curso y que quede cupo. Un texto con algo que parezca un documento o un teléfono se rechaza.
2. **Guarda la pregunta.** Desde acá cuenta para el cupo, pase lo que pase.
3. **Va y viene con el modelo**, hasta 6 funciones y 90 segundos. Cada función se guarda como un paso antes de mandarle el
   resultado, así siempre se puede ver qué miró para contestar.
4. **Guarda la respuesta con su estado:** contestada, sin conexión, cortada por pasos o por tiempo, cancelada… Si no salió
   bien, el texto es uno fijo del sistema.

Va una pregunta por vez en toda la PC. A la siguiente se le mandan los últimos 6 mensajes de la conversación, solo los
textos; los datos que se consultaron antes no viajan de nuevo.

Mientras contesta, `GET /api/asistente/estado` dice de qué conversación es (`conversacion_id`): quien sale de la pantalla y
vuelve la encuentra abierta. Al leer una conversación guardada, los pasos vienen en la **pregunta**, no en la respuesta.

### Qué puede leer

Las funciones están en `compras_ia/adaptadores/herramientas/`, y la lista cerrada la controla `NuevoCatalogoAsistente`
(`compras_ia/dominio/catalogo_asistente.go`). Cada una arma su respuesta **campo por campo**, a propósito: si mañana
la venta gana un campo nuevo, no se filtra solo.

| Archivo | Funciones que leen |
| :--- | :--- |
| `informes.go` | `ventas_resumen`, `productos_mas_vendidos`, `rentabilidad` |
| `catalogo.go` | `buscar_producto`, `historial_precio_costo`, `etiquetas_pendientes` |
| `compras.go` | `compras_resumen`, `comparar_costos` |
| `ofertas.go`, `pagos.go`, `caja.go` | `ofertas_vigentes`, `cobros_recibidos`, `caja_turno_actual` |
| `borradores.go` | `armar_cartel`, que no guarda nada aunque esté en ese archivo |
| `mercaderia.go` | `que_falta`, `vencimientos`, `mermas` |
| `negocio.go` | `ventas_por_hora_y_dia`, `pagos_pendientes`, `fiado_totales`, `facturado_vs_tope` |

`ventas_por_hora_y_dia` da cantidades e importes por hora y por día de la semana, en el período (hasta 92 días); lo que se
ve en el informe de ventas está en [pos-devoluciones-e-informes](pos-devoluciones-e-informes.md#informes).

Dos reglas de las funciones nuevas (T-NUE-156, RN-24):

- **Números largos tapados.** Un nombre de proveedor o de cuenta de cobro que tenga 7 dígitos o más, juntos o con espacios,
  puntos, guiones o barras, sale con esos dígitos reemplazados por «…» (`compras_ia/adaptadores/herramientas/numeros.go`, `sinNumerosLargos`). Pasa
  por ahí todo nombre de proveedor o de cuenta antes de ir al modelo.
- **`fiado_totales` con pocos clientes.** Con menos de 3 deudores no da ningún importe, ni el total, y avisa que son muy
  pocos. Con 3 o más, la cantidad de clientes sale siempre; el vencido se omite si lo componen 1 o 2 clientes (o si el
  sin vencer los compone 1 o 2), y los tramos de antigüedad se omiten si alguno cae en 1 o 2 clientes. Cuando falta algún
  importe, el resultado lo dice (`Algunos importes no se informan…`).

**La descripción y los argumentos van con la función**, en `nueva(…)`, y eso es lo que recibe el modelo. Un argumento es
un entero o una lista de enteros (con mínimo y máximo; en la lista, de cantidad), un texto de hasta 100 letras o una
fecha. Cada uno dice si es obligatorio. Para un período se usan los que ya hay (`pDesde`, `pHasta` y `rango`, en
`herramientas.go`), que no dejan pasar de 92 días. Un resultado de más de 16 KiB se corta por el final y lo avisa: lo
importante va primero.

Algunos recortes que parecen olvidos y no lo son:

- De la caja dice si hay turno y desde cuándo, nunca cuánto efectivo debería haber. Quien cuenta la caja no tiene que
  saberlo antes.
- De los cobros recibidos no dice quién pagó.
- Lo que un cajero escribió a mano en un ticket se junta como «Sin producto / varios».

### Los borradores

Son lo único que el asistente escribe. Ninguno tiene efecto hasta que alguien va a la pantalla que
corresponde y lo confirma ahí, con los controles de siempre.

| Función | Qué deja | Quién lo vuelve real |
| :--- | :--- | :--- |
| `encolar_etiquetas` | Etiquetas pendientes, sin imprimir | El Dueño o un Cajero, con «Imprimir» en Etiquetas |
| `proponer_oferta` | Una oferta en borrador, nunca por debajo del margen mínimo | El Dueño, con «Guardar y activar» en su ficha |
| `cargar_boleta` | La lectura de la foto adjunta, abierta 24 horas | El Dueño, al guardar la compra |
| `armar_reposicion` | Un pedido a un proveedor, sin enviar | El Dueño, en Compras. Si ya había un borrador del proveedor, devuelve ese |

En el chat, cada borrador es una tarjeta con un botón que **solo abre la pantalla**
(`frontend/src/components/asistente/TarjetasBorrador.svelte`). No hay ningún «confirmar» en la conversación.

El borrador y el paso que lo creó se guardan **en la misma transacción**, menos la boleta: la lectura se guarda por su
lado, atada a la pregunta por su foto. En los otros tres no puede quedar un borrador que nadie sepa de
dónde salió, ni un paso que diga que hizo algo que no está. Cada tipo tiene además un tope por pregunta y, salvo las
boletas, que usan su propio tope diario, otro por día.

### La foto adjunta

La foto **nunca va al modelo que conversa**. Ese recibe solo una marca de que hay un adjunto. Si pide `cargar_boleta`, la
foto va al lector de boletas, que solo sabe devolver renglones. Es para que lo escrito en una boleta no pueda darle
órdenes al asistente. Hacen falta al menos 60 segundos del plazo para empezar a leerla.

«Armar una oferta con estos» también deja un borrador, pero no usa la IA ni gasta cupo: es una ruta de
[ofertas](ofertas.md).

## Puertos y adaptadores

`Conversador` habla con el modelo (`compras_ia/adaptadores/gemini/`) y `RepoAsistente` guarda
(`compras_ia/adaptadores/sqlite/`). Las funciones usan interfaces chicas de los otros módulos
(`compras_ia/adaptadores/herramientas/servicios.go`).

## Tablas propias

`asistente_conversacion`, `asistente_mensaje`, `asistente_paso`, `asistente_adjunto` y `asistente_texto_pedido`
([Datos](../datos/ia.md)).

## Rutas

`grep '/api/asistente' docs/sistema/generado/rutas.md`. Solo del Dueño y con su PIN ya puesto: si no, contesta que falta
verificarlo.

## Eventos

Ninguno.

## Quién depende de él

La pantalla `frontend/src/views/Asistente.svelte`. Además, dos cosas de [ofertas](ofertas.md) usan el mismo servicio y
el mismo cupo, sin conversación: el título de un combo y «Proponer el texto con IA».

## Reglas que no se rompen

`.claude/rules/consultas-externas.md`. Una función nueva no cobra, no factura, no imprime, no cambia precios ni toca la
configuración.

## Trampas

- **Una función nueva que devuelva una estructura entera filtra datos.** Hay que armar la respuesta con los campos
  elegidos.
- **Un error de adentro no llega al modelo.** En una consulta, si algo falla, siempre va un mensaje genérico. En un
  borrador pasan los `ErrorAlModelo`, que están escritos para que el modelo los lea. Un argumento inválido o una función
  que no existe sí se le explican.
- **Si se corta la luz a mitad de una pregunta**, queda sin respuesta, gastó cupo, y un borrador ya creado sigue ahí.
- El PIN del Dueño puede dejar de estar puesto en el medio, si pasa a operar un Cajero: se controla en cada vuelta.

## Pruebas que lo cuidan

`compras_ia/servicio/asistente_test.go`, `asistente_borradores_test.go` y `asistente_paso_test.go`;
`compras_ia/dominio/catalogo_asistente_test.go`, `catalogo_borrador_test.go` y `argumentos_test.go`;
`compras_ia/adaptadores/herramientas/herramientas_test.go` y `compras_ia/adaptadores/gemini/conversador_test.go`. En
`backend/cmd/server/`: `asistente_test.go`, `asistente_oferta_test.go` y `celulares_asistente_test.go`. En `frontend/e2e/`: `asistente.spec.ts`,
`asistente-borradores.spec.ts` y `celular-asistente.spec.ts`.

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| Una consulta nueva | Su nombre en `compras_ia/dominio/asistente.go`, la función en `compras_ia/adaptadores/herramientas/` y su lugar en `Todas`; el texto de `buscandoEn` (`compras_ia/servicio/asistente.go`) y su nombre visible en `frontend/src/lib/asistente.ts`; y la regla de `consultas-externas.md`. El total de 16 está escrito en `herramientas_test.go`, `backend/cmd/server/asistente_test.go`, la regla y este documento. Si usa un servicio nuevo, también `Dependencias` (`herramientas.go`) y `servicios.go` |
| Un borrador nuevo | Lo anterior, más `NombresBorrador`, sus topes en `config/ia.json` **y** en `compras_ia/servicio/config.go` (un campo desconocido no deja arrancar) y en `topes`, `borradoresDe` y `borradoresOut`, el `borradoresDe` de la pantalla (`frontend/src/lib/asistenteApi.ts`), que descarta sin avisar un tipo que no conoce, el registro en la misma transacción y una tarjeta en `frontend/src/components/asistente/` |
| Pasos o tiempo máximos | Las constantes de `compras_ia/dominio/asistente.go`; los textos de corte dicen los números |
| Cómo se le habla al modelo | La instrucción fija (`instruccion`), en `compras_ia/servicio/asistente.go` |
| Por qué se decidió así | `docs/decisiones/0058-asistente-ia-consultas.md`, `0059-gemini-function-calling.md` y `0073-asistente-borradores.md` |
