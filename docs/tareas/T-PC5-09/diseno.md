# Diseño — T-PC5-09 Leer boleta y alertas de costo

Bocetos en `../pos-rediseno/bocetos/T-PC5-09/project/<Nombre>.dc.html`; PNG en `../pos-rediseno/bocetos/T-PC5-09/render/<Nombre>.png` (1366×768). Generador: `gen/gen.py`. Render: `make lienzo FRONTEND=/home/arod/Projects/pos/frontend LIENZO=../pos-rediseno/bocetos/T-PC5-09 PANTALLAS="…"`. **Aprobado por el Dueño el 2026-12-16** con los ajustes de abajo, ya aplicados.

| Artboard | Estado |
| :--- | :--- |
| `ComprasLeerBoleta` | Entrada: secundario «Leer boleta» en la cabecera de Compras |
| `BoletaSubir` · `BoletaLista` | Proveedor + foto: vacía · lista para leer |
| `BoletaLeyendo` | Espera (45 s) |
| `BoletaErrorFoto` · `BoletaErrorTope` · `BoletaErrorIADesactivada` · `BoletaErrorSinClave` · `BoletaErrorSinConexion` | Errores al leer (aviso de una línea) |
| `BoletaRevision` · `BoletaDescartadas` | Revisión: 2 buenas, 3 dudosas, 2 bloqueadas · con renglones sin leer |
| `BoletaElegirProducto` · `BoletaEditarLinea` | Modales: candidato · cantidad, costo y pack |
| `BoletaYaCargada` · `BoletaRepetida` | Relectura de la misma foto: aviso · confirmación al guardar |
| `BoletaVencida` · `BoletaErrorYaCargada` | 410 y 409 al guardar |
| `BoletaGuardada` · `BoletaGuardadaAvisoFoto` · `BoletaGuardadaSinAlertas` | Compra guardada: alertas + oferta bajo piso · `aviso_foto` · sin alertas |
| `CompraNuevaAlertas` · `CompraGuardadaAlertas` | Compra a mano: vista previa · guardada |

Base: `Compras` y `CompraNueva` (lienzo), `CompraDetalle` y `CompraNumeroRepetido` (T-DIS-06), `ProductoFoto*` (T-PC5-04: botones de foto, línea de Google, espera), `OfertaGuardada` (aviso con botón), `OfertaPrecioAlerta` (producto con «Cambiar», segmentado), `Cliente` (buscador + lista). Guía: 2.1, 2.3, 3.1, 3.2, 3.3, 3.4, 3.5, 3.8, 3.9, 3.10, §7 «Desplegable» y «Subpágina».

## Decisiones
1. Subpágina «Compras › Leer boleta»; se entra por un secundario de la cabecera de Compras. La webcam usa el modal `ProductoFotoWebcam` de T-PC5-04 (no se redibujó).
2. Revisión = la tabla de `CompraNueva` con casilla, «Leído» (descripción y código), «Producto» (el del catálogo), y el texto leído entre «» debajo de cada número convertido. Dudosas: fila `aviso-fondo`, sin tildar, motivo con «!». Bloqueadas: además casilla punteada gris. Solo se desplaza la tabla.
3. Editar va en un modal por línea con los campos de la compra a mano («Por unidad | Por pack»); «Elegir producto» abre candidatos + buscador (sin cruce o para cambiar).
4. Motivos (los escribí yo; el contrato da solo códigos): «No se leyó el costo.», «No se leyó la cantidad.», «Hay varios parecidos.», «No está en el catálogo.», «El código no coincide con el nombre.», «Lectura dudosa.», «Un pesable no va por pack.», «Ya está en otra línea.»; variación: chip «Subió 15%» / «Bajó 22%» + «Antes $1.000»; factor: «Revisá si es por pack.».
5. «Quedan 27 lecturas hoy.» va al pie de la revisión: el contrato lo informa recién al leer.
6. Al guardar se va al detalle de la compra con «Compra guardada.», el aviso de ofertas y «Alertas de costo» (tarjeta por producto con «Cambiar precio» → ficha del producto). Lo mismo para la compra a mano.
7. El aviso de ofertas dice «está» y no «quedó»: `GET /api/ofertas/alertas` trae todas las que están bajo el piso.
8. En la revisión no hay precio sugerido ni «Cambiar precio»: el costo todavía no se aplicó. Sí en la compra a mano (vista previa) y al guardar.
9. Errores al leer: aviso de una línea sobre la misma pantalla, con «Cargar a mano»; tope, IA desactivada y sin clave en ámbar con «Leer boleta» deshabilitado.
10. Combinaciones nuevas: insignia blanca con borde `aviso-borde` sobre fila ámbar; casilla bloqueada punteada; foto de ejemplo como papel neutro.

## Decisiones del Dueño (2026-12-16)
1. «Subió 15%» como el maestro, sin espacio.
2. Motivos (decisión 4) y «2 renglones no se pudieron leer.» aprobados.
3. Sin clave de IA: solo «Cargar a mano».
4. «Elegir producto» suma «+ Nuevo producto» (abre `CompraNuevoProducto`).
5. `BoletaRepetida` no muestra la compra anterior.
6. Sin tecla de acceso.
7. «Bajó X%» lo calcula el backend (corrección pendiente: variación con signo).
8. `CompraNuevaAlertas`: el pie dice «Al guardar se actualiza el costo de los productos.», sin casilla.
