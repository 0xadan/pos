# Receta: agregar una opción de configuración

Para que el Dueño pueda prender, apagar o elegir algo desde Configuración. No sirve para lo que depende de cómo está
instalada la PC (carpetas, impresora, modo de ARCA): eso es una variable `POS_*` y va en
[Sistema externo](sistema-externo.md) o en [shared: lo base](../modulos/shared-base.md#dónde-tocar).

## Antes de empezar

- [shared: lo base](../modulos/shared-base.md), sobre todo sus trampas, y
  [Gestión: configuración](../frontend/gestion-configuracion.md).
- `.claude/rules/instalacion.md`, que dice qué regla gobierna cada llave.
- **Elegí dónde vive:**

| Dónde | Cuándo |
| :--- | :--- |
| Una **llave** de `config/features.json` | Prender o apagar una función, o un valor suelto. Es lo habitual, y lo que cuenta esta receta |
| Otro archivo de `config/`, como `salud.json` | Un grupo de valores de un solo tema. Uno nuevo editable lleva su `Seccion` en `backend/cmd/server/configuracion.go` |
| Una columna de la base | Depende de una cuenta, un cliente o un cajero |

- **Elegí el valor de fábrica.** Es el que van a tener las PC ya instaladas al actualizar, sin que nadie lo elija. Lo
  prudente es que nada cambie hasta que el Dueño lo toque. En esas PC rige el que pone `Decodificar`, no el de
  `config/features.json`: los dos tienen que coincidir.

## Pasos

1. **`config/features.json`**: la llave con su valor de fábrica.
2. **`backend/internal/shared/flags/flags.go`**: el campo en `Features` y la constante con su nombre. **Marcarla como
   opcional** en `exigirCampos`. Si el valor de fábrica no es cero, vacío o falso, ponerlo en `Decodificar`. Si tiene
   límites, controlarlos ahí; un tope que vale solo al guardar va en `validarFlags`
   (`backend/internal/shared/configuracion/secciones.go`).
3. **`backend/internal/shared/flags/catalogo.go`**: el renglón, con su etapa, si se edita y cuándo rige.
4. **Conectarla**, en `run` (`backend/cmd/server/main.go`). El servicio recibe una función, no el valor:
   `func() bool { return vigentes.Actual().X }`. Con `features.X` queda fija hasta reiniciar.
5. **Usarla en el servidor.** Lo que protege plata o datos se decide ahí, aunque la pantalla ya lo esconda.
6. **Si la caja la necesita**, en `featuresSalida` (`backend/internal/shared/flags/http.go`) y en
   `frontend/src/lib/clientesApi.ts`. La lee también `cobroQR.ts`, en la misma carpeta.
7. **La pantalla**, en `frontend/src/components/configuracion/`: el control, con su nombre, en el panel que corresponda,
   que la manda con `guardar('flags', …)`. La lista `NOMBRES` de `flagsComun.ts` no la usa nadie. Un panel nuevo se monta en
   `frontend/src/views/Configuracion.svelte`.
8. **La regla**, en el archivo de su tema de `.claude/rules/`, y cuál la gobierna, en `instalacion.md`, y los pasos de
   [cierre](../recetas.md#para-cerrar).

## Ejemplo para imitar

`controlar_lotes` («Controlar lotes de tarjeta»), commit `e2e971b5`. Buscá `ControlarLotes` y `controlar_lotes` en el
código de hoy: están los ocho pasos, con su panel propio (`ControlarLotes.svelte`), y `ConControlarLotes` en dos
servicios. Para una que solo ve el Dueño, mirá `efectivo_aviso_retiro_centavos`, commit `a3f3f077`.

## Lo que piden las pruebas

Se agregó una llave de prueba solo en `Features` y en `config/features.json`:

- **Sin marcarla opcional, fallaron más de diez pruebas** de `backend/internal/shared/flags/` con «falta el campo…».
  Es el mismo error que tendría una PC ya instalada: su archivo no la trae y **el programa no arranca**.
- `TestCatalogo_RNF10` (`edicion_test.go`) pide el renglón del catálogo y, si se edita, sumarla a su mapa `editables`.
- `TestFeatures_StructCoincideCon105` y `TestFeaturesRepo` (`flags_test.go`) comparan contra una copia del bloque 10.5
  del documento maestro (`features105`) y contra `esperado105`. Hay que sumarla a los dos. El documento maestro lo
  cambia el Dueño: proponéselo.

Si además va en `/api/caja/features`, hay pruebas que comparan la respuesta entera: `configuracion_test.go`,
`clientes_test.go` y `cobro_test.go`, en `backend/cmd/server/`, y `frontend/src/lib/clientesApi.test.ts`. No se probó
en la copia: salen de buscar `controlar_lotes`.

## Qué se olvida siempre

- **El Cajero recibe todas las llaves** por `GET /api/configuracion`, aunque la pantalla no se las muestre. Si la tuya
  la ve solo el Dueño, va en `reservadas` (`backend/internal/shared/configuracion/secciones.go`), y `validarFlags`
  tiene que conservar lo guardado cuando no viene.
- **Que sea opcional.** Los dos lugares: `exigirCampos` la deja faltar y `Decodificar` le da valor. Probá con un
  `features.json` viejo, sin la llave.
- **Actualizar no copia `config/`.** El archivo nuevo del repo no llega a una PC instalada. La copia que vale es la de
  `/var/lib/pos/config/`, y lo mismo pasa con la de desarrollo.
- **Un nombre publicado no se cambia ni se saca así nomás.** Una llave desconocida tampoco deja arrancar. Ver
  [Eliminar](eliminar.md).
- **Un servicio con la función sin conectar** tiene que tener un valor razonable. `controlaLotes` considera prendido
  lo que no se conectó, para que una prueba vieja no pierda el control.
- **Playwright arranca con otros valores.** `frontend/e2e/servidor.sh` cambia algunas llaves antes de levantar. Si tu
  función viene apagada, prendela ahí o desde la spec, como hace `tarjeta-sin-lotes.spec.ts`.
- **Las pantallas que ya la leyeron.** Se enteran por `avisos.configuracion`
  ([sumar una llave](../frontend/gestion-configuracion.md#sumar-una-llave)).
- **Cambiarla en el medio.** ¿Qué pasa con un ticket en espera, o un cobro abierto, si se apaga ahora?

## Cómo comprobarlo

Desde `backend/`:

```bash
go test ./internal/shared/flags ./internal/shared/configuracion
go test ./cmd/server -run 'Configuracion|Arranque'
```

`TestArranque_SinDependenciasSinConectar` avisa si te olvidaste de conectarla en pos, pagos, contabilidad o fiscal. No
mira los otros servicios, ni si la conectaste con `features.X`. Escribí una prueba en `backend/cmd/server/` que la
prenda por la API y mire que cambie lo que tiene que cambiar, sin reiniciar; el modelo es `tarjeta_sin_lotes_test.go`.
Después, `make test-frontend`.
