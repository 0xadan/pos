# Estado — T-DIS-19 Menos texto y limpieza de Gestión

| Campo | Valor |
| :--- | :--- |
| Fase actual | F3 hecha, falta verificación final |
| Próximo paso | Correr `make test`, `make lint` y las e2e afectadas (specs editadas, ver abajo) |
| Plan aprobado | sí (decisión del Dueño: «veo que tengo mucho texto de explicaciones») |
| Etapa | DIS |
| Modo | frontend |
| Motor | claude |

## Hecho
- `components/gestion/BotonAyuda.svelte`: «?» de 44 px, `aria-expanded`/`aria-controls`, globo debajo de la fila del título; se cierra con otro toque o Esc (captura, no llega a la pantalla). Integrado en `CabeceraGestion` (prop nueva `ayuda`; `subtitulo` queda para datos como «N productos») y en `SeccionConfig`/`SeccionConfiguracion` (`descripcion` ahora sale detrás del «?»).
- «Control» salió de la barra de Gestión. `#/control[/x]` redirige a `#/informes/control[/x]` (`hashControlRedirigido`). `views/PanelControl.svelte` pasó a ser el cuerpo de Informes › Control con tres subpestañas por ruta: Eventos (el informe que ya estaba, por defecto), Auditoría y Precios desactualizados (`#/informes/control/auditoria|precios`). No se perdió ninguna función.
- «Facturación pendiente» → «Facturas pendientes» (barra y título; la ruta y el enlace «Facturación pendiente» de `Alt+T` no cambian).
- «Caja y teclas»: un solo «Guardar · PIN» arriba (en Atajos) que guarda atajos y llaves con un solo PIN, en orden; si falla una no se manda la siguiente; lo ya guardado no se repite si se vuelve a pedir el PIN (`guardarVarias` en `Configuracion.svelte`).
- Menú lateral de Configuración: sin separación entre ítems (44 px), rótulos más apretados.

## Textos
Movidos al «?» (en el título): las 14 `descripcion=` de Configuración (Comercio, Balanza, Caja y teclas, PIN del Dueño, Genéricos, Facturación, Asistente e IA, Cobros recibidos, Impresora, Diagnóstico, Precios y stock, Cuentas de cobro, Impresión, Fiado); Conciliación; Facturas pendientes («Si está vacía, está todo bien» incluida); Cobros recibidos («Plata que entró…»); Aumento masivo («Se aplica a los productos que cumplen todos los filtros»).
Dejados: «N productos» (dato); «Antes de cambiar el punto de venta…» (advertencia); «Puede tardar unos segundos» (estado); avisos de reinicio; «El asistente necesita también la … prendida» (aviso condicional); `aclaracion` del Tope anual (dato del backend); detalle del Diagnóstico (resultado); vacíos y errores («Sin rubros.», «Sin códigos.»…); instrucciones dentro de modales y diálogos (devolución, declaración de billetes, receptor del reenvío, conflicto ARCA, subir lista/boleta, certificados): son del paso que se está haciendo, no de la pantalla.
No tocados por el encargo: caja, cobro, `FormProducto`, `components/costo/`, etiquetas y carteles, Ofertas, Productos/ListaProductos.

## Diferencias deliberadas
- El menú lateral de Configuración **no entra entero** a 1366×768: son 17 secciones de 44 px (748 px) más 4 rótulos; ni con 44 px exactos y sin separación alcanza. Se deja la columna con su propio desplazamiento (ya lo tenía) y el pliegue sigue.
- En «Cuentas de cobro» queda el «Guardar · PIN» de la tarjeta de llaves como único botón de guardar (las cuentas se editan en su modal). En «Asistente e IA» queda además el «Guardar · PIN» de la clave de la IA, que es otro trámite (secreto con su propio formulario).
- `pantallaPermitida('control', 'CAJERO')` sigue en falso (lista de vedadas) aunque ya no es pantalla; el Cajero que entra a `#/control` llega a Informes › Ventas.
- Al entrar a `#/control`, antes abría «Auditoría»; ahora abre «Eventos» (se llega a Auditoría por `#/informes/control/auditoria`).

## Specs editadas sin correr
`e2e/ayudas.ts`, `gestion-marco`, `informes-gestion`, `facturacion-pendiente`, `gestion-diseno-d`, `panel-control`, `panel-control-diseno`, `auditoria`, `auditoria-diseno`, `sinonimos` (el «Guardar» de las llaves de «Caja y teclas»).

## Bitácora
| Fecha | Herramienta | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-18 | Claude Code | F3 | `make test-frontend` verde; e2e sin correr |
