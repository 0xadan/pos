# Recetas: el paso a paso de cada cambio común

Qué receta sirve para cada cambio, y lo que se hace siempre, sea cual sea. Leelo cuando ya sabés qué querés cambiar y
querés no olvidarte de nada. No explica cómo funciona cada parte: para eso están los módulos y los flujos del
[README](README.md), y cada receta dice cuáles leer.

## Cuál uso

| Quiero | Receta |
| :--- | :--- |
| Sumar un dato a la ficha de un producto | [Campo de producto](recetas/campo-de-producto.md) |
| Sumar un dato a la ficha de un cliente | [Dato del cliente](recetas/dato-del-cliente.md) |
| Que la pantalla le pida algo nuevo al servidor | [Ruta de la API](recetas/ruta.md) |
| Una tabla o una columna nueva | [Migración](recetas/migracion.md) |
| Una pantalla nueva de Gestión | [Pantalla](recetas/pantalla.md) |
| Que el Dueño pueda prender, apagar o elegir algo | [Opción de configuración](recetas/opcion-de-configuracion.md) |
| Una tecla nueva en la caja | [Atajo](recetas/atajo.md) |
| Un renglón más en el ticket, la factura o el cierre impreso | [Dato en un impreso](recetas/dato-en-un-impreso.md) |
| Que un cajero pueda hacer algo sin el PIN del Dueño | [Permiso por cajero](recetas/permiso-por-cajero.md) |
| Que algo pase después de guardar, sin frenar la venta | [Evento del outbox](recetas/evento-del-outbox.md) |
| Una forma nueva de cobrar | [Medio de cobro](recetas/medio-de-cobro.md) |
| Conectarse a un servicio de afuera o a un aparato | [Sistema externo](recetas/sistema-externo.md) |
| Cambiar cómo se calcula o redondea un precio | [Cálculo de un precio](recetas/calculo-de-precio.md) |
| Sacar algo | [Eliminar](recetas/eliminar.md) |

Un cambio real suele juntar varias; el orden que menos rehace es base, reglas, servicio, ruta, pantalla. **Con el
[README](README.md), esta página y una receta tiene que alcanzar** para un cambio común. Los demás documentos se abren en
la sección que la receta nombra, no enteros.

## Antes de tocar

1. **¿Está pedido?** Si el requisito no está en `docs/analisis-funcional.md`, se le pregunta al Dueño. Ese documento no
   se edita por cuenta propia.
2. **¿Ya existe?** Buscá con grep el texto que vería la persona, en `frontend/src/` y en `testdata/escpos/`, y el tema en
   `CHANGELOG.md`. En la prueba de estas recetas, cuatro de diez pedidos ya estaban hechos, del todo o en parte.
3. **Las skills de la fila que se toca**, según «Skills por área» de `CLAUDE.md`.
4. **Si se ve en la pantalla**, primero tiene que haber una lámina aprobada.

## Mientras se programa

- **Primero la prueba que falla**, citando el requisito (`// RF-63`).
- **Varias pruebas son listas escritas a mano**: tablas, columnas, rutas, teclas, pantallas, llaves. Fallan a
  propósito cuando aparece algo nuevo. Se suma el renglón después de pensar qué pregunta hace la lista; no se afloja
  la prueba.
- **Lo que ninguna prueba nota** está en cada receta, en «Qué se olvida siempre».
- **Correr solo lo que toca.** Los paquetes más lentos de Go son `backend/internal/pos/servicio`,
  `backend/internal/catalogo/servicio`, `backend/cmd/server` y `backend/migrations`: ahí, con `-run`.

## Para cerrar

1. `make test` y `make lint` en verde y, si toca la caja, `make test-e2e` (`.claude/rules/pruebas.md`).
2. Las listas generadas y `docs/sistema/`, como dice [Cómo se mantiene](README.md#cómo-se-mantiene).
3. **`CHANGELOG.md`**, si el Dueño lo nota: qué puede hacer ahora y con qué tecla, sin nombres de funciones.
4. **Una decisión nueva** (dependencia, salida a internet, forma de guardar plata) va en `docs/decisiones/`; la regla
   que cambie, en `.claude/rules/`, y en `CLAUDE.md` si la nombra.

## Cómo se probaron estas recetas

En tres (campo de producto, ruta y atajo) se hizo el cambio de verdad en una copia del repositorio, y en migración,
llave, evento, pantalla y redondeo, solo el primer paso, para ver qué pruebas fallaban. Lo que esas pruebas pidieron
está en cada receta. De medio de cobro se probó solo rehacer la tabla `pago`. Las demás salen de leer el código y los
commits que se citan. No se corrieron las pruebas de Playwright.

Los commits de ejemplo muestran qué archivos se tocaron ese día. El código siguió cambiando: para copiar, abrí el
archivo de hoy.
