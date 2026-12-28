# Receta: agregar un atajo de teclado en la caja

Para que una tecla haga algo nuevo en la caja. No sirve para cambiar qué tecla dispara una acción que ya existe: eso
lo hace el Dueño en Configuración. Esta es la única lista de pasos, y alcanza sola para una acción que no abre una
ventana.

## Antes de empezar

- Los tres modos, en [Teclado y lector](../frontend/teclado-y-lector.md): por qué una letra no siempre es un comando.
- La sección 5 de `docs/analisis-funcional.md` es la lista oficial de teclas. Una tecla nueva es un requisito: la
  aprueba el Dueño.
- **La acción tiene que tener un botón.** Ninguna puede quedar solo en el teclado (ADR 0028). El botón va primero.
- **Elegí una tecla libre.** No valen las fijas (números, `Enter`, `Esc`), las que se sacaron de StarPOS, las
  reservadas ni las del navegador: son las listas `fijas`, `eliminadas`, `reservadas` y `bloqueadas` de
  `backend/internal/shared/atajos/catalogo.go`. Las ocupadas se ven en `config/atajos.json`. Se aceptan una letra,
  `F1` a `F11`, `Alt` con letra o número del 1 al 9, `Espacio`, `Supr`, las flechas arriba y abajo, `+` y `-`; si la
  acción vale en Búsqueda o en toda la caja, solo las `F` y las `Alt`. En diciembre de 2026 no las usaba
  nadie `O`, `S`, `T`, `F1` y `F10`.

## Pasos

1. **El catálogo**, en `backend/internal/shared/atajos/catalogo.go`: nombre, modo, texto, etapa, tecla, tema y texto
   corto.
2. **El catálogo para las pruebas**, `testdata/teclado/catalogo.json`: lo mismo, **en la misma posición**. Lo comparan
   Go y la pantalla.
3. **La tecla de fábrica**, en `config/atajos.json`.
4. En `frontend/src/teclado/`:
   - `teclasVerificar.ts`, si esa tecla no la usaba nadie.
   - `acciones.ts`: en `ACCIONES_IMPLEMENTADAS`. Si falta, la ayuda `H` la muestra apagada.
   - `caja.ts`: en el tipo `AccionCaja` y en `accionCaja`, que dice en qué modo vale. Ahí el nombre puede ser otro:
     `retiro` es `abrir_retiro`.
   - `despachoCaja.ts`: en `ACCIONES_DESPACHABLES`.
   - `ayudaColumnas.ts`: en `LUGARES`, su columna y su texto en la ayuda `H`.
5. **Qué hace**, en `frontend/src/views/CajaPC.svelte`: llamar a lo mismo que llama el botón. Si falta, no compila.
6. **El nombre y el orden en Configuración**, en `frontend/src/lib/atajosConfiguracion.ts`. Si falta, va al final con la
   descripción del catálogo.
7. **Las listas de las pruebas**, que están abajo.
8. **La tecla en el botón**: la propiedad `atajo` de `Boton`, con `teclaDe`. Nunca escrita a mano: el Dueño la puede
   cambiar.

Si abre una ventana, sigue [Sumar una ventana a la caja](../frontend/teclado-y-lector.md#sumar-una-ventana-a-la-caja).

### Si abre o cierra algo que ya existe

Casi todo lo de la caja se abre y se cierra con una función de `frontend/src/stores/modalesCaja.svelte.ts`: buscá ahí
la que usa el botón. Por ejemplo, la columna de Cobros recibidos:

- **Se abre** con `modales.abrirCobrosRecibidos`, que no hace nada si ya hay una ventana abierta. **Se cierra** con
  `modales.cerrarCobrosRecibidos`. El estado es `modales.cobrosRecibidosAbierto`. Una tecla que la abra y la cierre mira
  ese estado.
- Hoy la cierran su botón «Productos» y `Esc`, que primero atiende lo que esté encima. **Al cerrarse, da por vistos
  todos los cobros que mostraba.**
- **El botón** (`BotonCobrosRecibidos.svelte`, al pie de la columna de productos) aparece solo si alguna cuenta tiene
  «ver cobros» (`tieneCobrosMonitoreados`): la tecla tiene que respetar lo mismo.
- No es una ventana: la bandera `cobrosRecibidos` de `BANDERAS_MODAL` es la pregunta «¿Facturar?», que va encima.

## Ejemplo para imitar

`sumar_uno` y `restar_uno` («+» y «-»). Buscá `sumar_uno` en `backend/internal/shared/atajos/`, `config/`, `testdata/`
y `frontend/src/`: aparece en casi todos los lugares de esta lista. No tiene nombre propio en
`atajosConfiguracion.ts`: para eso mirá `abrir_cajon`. Entraron en un commit muy grande (`2df9d70e`), así que conviene
mirar los archivos y no el commit.

## Lo que piden las pruebas

Se agregó una acción de prueba, `repetir_item` con la tecla `O`, de a un paso. Cada uno hizo fallar algo distinto:

| Con esto hecho | Falla | Se arregla en |
| :--- | :--- | :--- |
| Solo el catálogo de Go | `TestPorDefecto_Catalogo`, `TestCargar_AccionNueva_M179`, `TestCatalogo_Seccion5` y `TestRutaTeclado_Forma` | `testdata/teclado/catalogo.json` |
| Los dos catálogos | Nada en Go: al leer `config/atajos.json` completa por su cuenta lo que falta. **Solo la pantalla exige que esté** | `config/atajos.json` |
| Más la tecla de fábrica | `teclasVerificar.test.ts` | `teclasVerificar.ts` y la lista `SECCION5` de esa prueba |
| Más `ACCIONES_IMPLEMENTADAS` | `caja.test.ts` | Su lista de acciones «de esta versión» |
| | `despachoCaja.cobertura.test.ts` | Una entrada en `frontend/src/lib/testdata/despachoCaja.json` |
| | `despachoCaja.test.ts` | El mapa `ACCION_POR_ATAJO` de esa prueba |
| Más el tipo y el despacho | `svelte-check` | El manejador en `CajaPC.svelte` |

Las pruebas están en `frontend/src/teclado/`. Con todo hecho pasaron las 7.356 de Vitest y `svelte-check`.

## Qué se olvida siempre

- **`despachoCaja.json` se usa también en Playwright.** `frontend/e2e/caracterizacion-atajos.spec.ts` recorre esa
  tabla en una caja de verdad: `preparacion` dice qué hay que armar antes y `observable`, qué se tiene que ver. Si
  están mal, Vitest pasa y Playwright falla.
- **El lugar en la ayuda `H`.** Sin fila en `LUGARES`, la acción aparece al final de «Ir a», o de «Al cobrar» si es
  del cobro. Ninguna prueba avisa que quedó en el lugar equivocado.
- **Que la ayuda siga entrando sin deslizar.** `frontend/e2e/modales-diseno-d.spec.ts` cuenta las filas de las teclas
  fijas y mira que entre en 1366×768. Antes, `ayudaColumnas.test.ts` falla si una columna pasa de 13 filas.
- **En Búsqueda y en una ventana, las letras se escriben.** Una letra sola vale como comando en modo Escaneo y, en el
  cobro, solo las que `accionCaja` acepta a propósito (`J` y `P`; `W` y `C` cuando corresponden).
- **El lector escribe rápido y termina en `Enter`.** No uses `Enter` ni un número para una acción nueva.
- **El identificador no se cambia nunca más.** Queda guardado en el `atajos.json` de cada PC, y uno desconocido no
  deja arrancar el programa. Por eso `justo` se sigue llamando así aunque hoy diga «Agregar pago». Para cambiar el
  texto, se cambia solo el texto. Para sacarla, ver [Eliminar](eliminar.md).
- **Una PC ya instalada recibe la acción sola**, con la tecla de fábrica o con otra si estaba ocupada. No des por
  hecho en un texto que la tecla es la de fábrica.

## Cómo comprobarlo

Desde `backend/`, `go test ./internal/shared/atajos ./internal/shared/configuracion`. Para la pantalla,
`make test-frontend`. Como toca la caja, también Playwright, al menos:

```bash
make test-e2e SPEC="e2e/caracterizacion-atajos.spec.ts"
make test-e2e SPEC="e2e/teclas.spec.ts"
make test-e2e SPEC="e2e/modales-diseno-d.spec.ts"
```

Y a mano: la tecla en los tres modos, con el cobro abierto y con una ventana encima.
