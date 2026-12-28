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
| Que algo pase después de guardar, sin frenar la venta | [Evento del outbox](recetas/evento-del-outbox.md) |
| Una forma nueva de cobrar | [Medio de cobro](recetas/medio-de-cobro.md) |
| Conectarse a un servicio de afuera o a un aparato | [Sistema externo](recetas/sistema-externo.md) |
| Cambiar cómo se calcula o redondea un precio | [Cálculo de un precio](recetas/calculo-de-precio.md) |
| Sacar algo | [Eliminar](recetas/eliminar.md) |

Un cambio real suele juntar varias. Un dato nuevo de la ficha con su propio botón de guardar, por ejemplo, lleva
«Campo de producto», «Migración» y «Ruta de la API». El orden que menos rehace es: base, reglas, servicio, ruta,
pantalla.

## Antes de tocar

1. **¿Está pedido?** El requisito (`RF-XX` o `RN-XX`) se busca con grep en `docs/analisis-funcional.md`. Si no está,
   se le pregunta al Dueño. Ese documento no se edita por cuenta propia.
2. **El tema en `docs/sistema/`**: el módulo, y el flujo si el cambio toca algo que atraviesa varios. Desde el
   [README](README.md), «Si querés cambiar X, leé Y».
3. **La regla del tema**, en `.claude/rules/`. En Claude Code se carga sola al abrir un archivo del tema; con otra
   herramienta hay que leerla.
4. **Las skills de la fila que se toca**, según la tabla «Skills por área» de `CLAUDE.md`.
5. **Si se ve en la pantalla**, primero tiene que haber una lámina aprobada en `docs/diseno/desde-cero/`.

## Mientras se programa

- **Primero la prueba que falla**, citando el requisito (`// RF-63`).
- **Varias pruebas son listas escritas a mano**: tablas, columnas, rutas, teclas, pantallas, llaves. Fallan a
  propósito cuando aparece algo nuevo. Se suma el renglón después de pensar qué pregunta hace la lista; no se afloja
  la prueba.
- **Lo que ninguna prueba nota** está en cada receta, en «Qué se olvida siempre». Es lo que más conviene leer.
- **Correr solo lo que toca.** La suite entera de Go tarda varios minutos; los paquetes más lentos son
  `backend/internal/pos/servicio`, `backend/internal/catalogo/servicio`, `backend/cmd/server` y `backend/migrations`.
  Desde `backend/`, por ejemplo: `go test ./cmd/server -run 'TestPermisos|TestContrato'`.

## Para cerrar

1. `make test` y `make lint` en verde. Si el cambio toca la caja, también `make test-e2e`. Qué se corre en cada caso
   está en `.claude/rules/pruebas.md`.
2. **Regenerar las listas** con `python3 scripts/documentacion/generar.py`, si cambió una ruta, una tabla, una
   columna, un evento o la configuración. Con `--check` avisa si quedó algo viejo. No está en `make lint`: hay que
   acordarse.
3. **Corregir `docs/sistema/`** en el mismo commit, también al sacar algo. Cada dato vive en un solo lugar.
4. **`CHANGELOG.md`**, si el Dueño lo nota: qué puede hacer ahora y con qué tecla, sin nombres de funciones.
5. **Una decisión nueva** (dependencia, salida a internet, forma de guardar plata) va en `docs/decisiones/`, y la
   regla que cambie, en `.claude/rules/`. Las versiones de las librerías están en `.claude/rules/dependencias.md`.
6. **Si cambió algo que `CLAUDE.md` dice**, se actualiza.

## Cómo se probaron estas recetas

En tres (campo de producto, ruta y atajo) se hizo el cambio de verdad en una copia del repositorio, y en migración,
llave, evento, pantalla y redondeo, solo el primer paso, para ver qué pruebas fallaban. Lo que esas pruebas pidieron
está en cada receta. Las demás salen de leer el código y los commits que se citan. No se corrieron las pruebas de
Playwright.

Los commits de ejemplo muestran qué archivos se tocaron ese día. El código siguió cambiando: para copiar, abrí el
archivo de hoy.
