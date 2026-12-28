# compras_ia: boletas y listas

Cómo se lee la foto de una boleta o la lista de precios de un corredor. Leelo si un renglón se reconoce mal, si aparece
como dudoso, o si hay que tocar qué se guarda de una lectura. La clave, las llaves y los topes están en
[compras_ia](compras_ia.md). El recorrido de una boleta con la pantalla está en
[Compra con boleta](../flujos/compra-con-boleta.md). Las rutas cortas cuelgan de `backend/internal/`.

## Para qué está

Para no tipear. La IA **solo copia lo que ve**: devuelve cada renglón como texto. Convertir los números, buscar el
producto y decidir si algo es dudoso lo hace el servidor, con reglas fijas. Después revisa una persona.

Las dos lecturas funcionan casi igual, pero terminan en cosas muy distintas:

| | Boleta | Lista de un corredor |
| :--- | :--- | :--- |
| Qué se manda | Una foto JPG o PNG | Una foto o un PDF |
| Cuánto se espera | 45 segundos | 120 segundos |
| Al confirmar | Se registra una **compra real**: cambia costos y suma stock a los productos que lo controlan | Se guardan **precios ofrecidos**: no cambia nada de los productos |
| Sirve para | Dejar cargado lo que llegó | Comparar proveedores antes de comprar |
| Código | `compras_ia/servicio/boleta.go` | `compras_ia/servicio/lista.go` |

Las dos aceptan hasta 10 MB y van de a una.

## Servicios principales

### Leer

`LeerBoleta` y `LeerLista` siguen el mismo orden, y el orden importa:

1. Controlan el archivo, el proveedor, la llave y la clave. Hasta acá no se gastó nada.
2. **Guardan el pedido.** Desde acá cuenta para el tope del día, aunque falle.
3. Llaman a la IA, una sola vez.
4. Validan cada renglón (`ValidarLecturaBoleta` y `ValidarLecturaLista`, en `compras_ia/dominio/`): largo de los
   textos, números posibles, cantidad de renglones.
5. Buscan el producto de cada uno en el catálogo. Esa búsqueda es de [catalogo](catalogo-stock-y-compras.md).
6. Marcan los dudosos y guardan el archivo como pendiente, por 24 horas.

Leer no cambia ningún producto. Devuelve un **token**, que une la lectura con lo que se confirme después.

### Cuándo un renglón es dudoso

`ClasificarLinea` (boletas) y `ClasificarLineaLista` (listas) juntan motivos: la IA no estaba segura, falta el costo o la
cantidad, la unidad no coincide, no se encontró el producto o hay varios parecidos, el costo cambió demasiado, o parece el
precio del bulto puesto en la unidad. Con un solo motivo ya es dudoso y no entra solo: hay que mirarlo.

Algunos además no se pueden sumar hasta corregirlos: los que no tienen producto o costo, un producto repetido y un bulto
que no tiene sentido. Una bonificación de la boleta tampoco se suma, porque no es un producto.

### Confirmar

Se guarda **lo que mandó la persona**, no lo que leyó la IA.

- **Boleta:** `ConfirmarBoleta` llama al mismo código que la compra a mano. Guarda la compra y recién después mueve la
  foto de la carpeta de pendientes a la definitiva. Si mover falla, la compra queda igual, se avisa y la mueve la
  primera limpieza después de las 24 horas.
- **Lista:** `ConfirmarLista` guarda los precios en tablas aparte. Comparar proveedores después no usa IA ni internet.

El pedido lleva `clave_solicitud`, un código que nace con la lectura: repetirlo devuelve lo que ya se guardó. El mismo
archivo, leído otra vez, no se puede cargar sin que la persona diga que sí: se reconoce por su huella (SHA-256). Si la
compra anterior de esa boleta está anulada, no pregunta.

### Volver a abrir una boleta

`LecturaPendiente` abre una lectura hasta 24 horas después, sin pagar otra. La usan «Abrir esa lectura» y los borradores
del [asistente](compras_ia-asistente.md). Pasado ese plazo, si no tiene compra, la foto se borra: en el arranque o en la
lectura siguiente.

## Puertos y adaptadores

`LLM` para leer; `CatalogoBoleta` y `CatalogoLista` para cruzar y guardar (`compras_ia/adaptadores/catalogo/`);
`ArchivoBoletas` y `ArchivoListas` para el disco (`compras_ia/adaptadores/boletas/`), que son la misma pieza con otra
carpeta.

## Tablas propias

`lectura_boleta`, `lectura_boleta_resultado`, `lectura_boleta_revision`, `lectura_lista` y `lectura_lista_resultado`
([Datos](../datos/ia.md)). La compra y los precios ofrecidos son de `catalogo`.

## Rutas

`grep '/api/compras/\(boleta\|listas\)' docs/sistema/generado/rutas.md`. Leer y confirmar son de este módulo; comparar
listas es de `catalogo`. Solo del Dueño, sin PIN.

## Eventos

Ninguno.

## Quién depende de él

La pantalla Compras y el asistente. La compra guardada no sabe nada de la lectura: solo recuerda dónde está la foto.

## Reglas que no se rompen

`.claude/rules/consultas-externas.md` y `.claude/rules/dinero.md` (el costo nunca se redondea al múltiplo). Una lista
ofrecida nunca toca un costo.

## Trampas

- **Con la IA apagada, una boleta ya leída se puede confirmar; una lista no.** `ConfirmarLista` controla la llave y
  `ConfirmarBoleta` no.
- **El proveedor de una boleta se puede cambiar al confirmar; el de una lista no.** La lista se compara por proveedor.
- **Las fotos y los PDF no entran en la copia de seguridad.** Después de restaurar en otra PC, una compra puede no
  tener su foto.
- **Las 24 horas las controla el servidor al confirmar una lista, y no al confirmar una boleta.** Una revisión que quedó
  abierta se puede guardar más tarde, mientras la foto no se haya borrado.
- **La `clave_solicitud` es una por lectura, no por intento.** Si la pantalla la cambiara al reintentar, la segunda vez
  diría que la boleta ya se cargó.
- **«1.250 kg» es ambiguo** y queda como dudoso: puede ser uno y pico o mil doscientos cincuenta.

## Pruebas que lo cuidan

`compras_ia/servicio/boleta_test.go` y `lista_test.go`; `compras_ia/dominio/boleta_test.go` y `lista_test.go`;
`compras_ia/adaptadores/boletas/disco_test.go`; `compras_ia/adaptadores/gemini/boleta_hostil_test.go` y
`lista_hostil_test.go`, con respuestas malintencionadas. En `backend/cmd/server/`: `boletas_test.go` y
`listas_proveedores_test.go`. En `frontend/e2e/`: `compras-boleta.spec.ts` y `compras-listas.spec.ts`.

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| Un dato más de la boleta | El pedido y el esquema en `compras_ia/adaptadores/gemini/boleta.go`, `compras_ia/dominio/boleta.go`, el falso, `compras_ia/adaptadores/http/boleta.go` y `frontend/src/lib/boletaApi.ts` |
| Qué hace dudoso a un renglón | `ClasificarLinea` (`compras_ia/dominio/boleta.go`) y `ClasificarLineaLista` (`compras_ia/dominio/lista.go`); los textos, en `frontend/src/lib/boletaVista.ts` y `listaVista.ts` |
| Qué tan segura tiene que estar la IA | `boleta_confianza_minima` y `lista_confianza_minima` en `config/ia.json` |
| Cómo se busca el producto | `CruzarBoleta` (`backend/internal/catalogo/servicio/cruce_boleta.go`) |
| Por qué se decidió así | `docs/decisiones/0057-boletas-ia.md` y `0067-listas-corredores-ia.md` |
