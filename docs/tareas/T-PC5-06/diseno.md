# Diseño — T-PC5-06 Rentabilidad, mapa de productos y comisiones

Bocetos en `../pos-rediseno/bocetos/T-PC5-06/project/<Nombre>.dc.html`; PNG en `../pos-rediseno/bocetos/T-PC5-06/render/<Nombre>.png` (1366×768). Generador: `gen/gen.py`. Render: `make lienzo FRONTEND=/home/arod/Projects/pos/frontend LIENZO=../pos-rediseno/bocetos/T-PC5-06 PANTALLAS="…"`. **Aprobado por el Dueño el 2026-12-16** con los ajustes de abajo.

| Artboard | Estado | Base | Guía |
| :--- | :--- | :--- | :--- |
| `Rentabilidad` | «Este mes», por producto, con «Otras comisiones» | `Informe` + `Control` (marco 960×680, segmentado, píldoras, tarjetas, tabla) | 2.3, 3.2, 3.4 |
| `RentabilidadRubro` | El mismo mes, por rubro | ídem | 3.4 |
| `RentabilidadAvisos` | Dos avisos de cuentas sin comisión | ídem + aviso ámbar de `Main` | 3.9 |
| `RentabilidadVacia` | «Hoy» sin ventas | `ControlVacio` | 3.10 |
| `RentabilidadFecha` | «Otro rango» con error 400 | `PildorasPeriodo` de la app + `UsuariosAltaError` | 3.5 |
| `RentabilidadError` | No cargó | `ControlError` | 3.10 |
| `MapaProductos`, `MapaProductosARevisar`, `MapaProductosGrupoVacio` | 30 días: Estrella elegido, A revisar elegido, grupo sin productos | ídem + tarjeta elegida (`seleccion`) | 3.2, 3.4, 3.10 |
| `CuentasCobroComisiones` | Configuración › Cuentas de cobro con el botón «Comisiones» | `Configuracion` (tarjetas) sobre el marco de `BackupConectada` (menú vigente) | 2.1, 3.3 |
| `Comisiones`, `ComisionesHistorial`, `ComisionesVacia`, `ComisionesTarjeta` | Modal de una cuenta: vigentes, historial, sin comisiones, tarjeta en cuotas | `Control` (tabla) + tarjeta `bg-suave` de §9 + chips | 2.3, 3.2, 3.5, §9 |
| `ComisionesError`, `ComisionesErrorFecha` | Error 400 en la comisión y en la fecha | `UsuariosAltaError` | 3.5 |
| `ComisionesPin` | PIN al guardar | `OfertaPin` (solo cambia la línea) | 3.7 |

## Decisiones
1. **Un solo modal «Rentabilidad»** (960×680, sin pie: no hay imprimir ni CSV) con segmentado «Por producto | Por rubro | Mapa de productos». Se abre desde «Caja y cierres», junto a los informes (menú no dibujado; sin tecla).
2. **Primero la neta:** cuatro tarjetas, «Ganancia neta» a la izquierda, después Vendido, Ganancia y Comisiones. Costo no se muestra (Vendido − Ganancia).
3. **Marca real/estimada:** «≈» delante del importe estimado y una sola leyenda «≈ Estimada» a la derecha de las píldoras; lo real va sin marca; `comision_tipo: ninguna` = «—». La neta no lleva marca (no tiene tipo). Lectores de pantalla: `aria-label="estimada"`.
4. **Comisiones aparte:** franja fija al pie de la tabla, «Otras comisiones», solo con las partes que no son cero; si las tres son cero, no aparece.
5. **Avisos:** una sola caja ámbar sobre la tabla, un renglón por aviso con el texto de `avisos[].mensaje`, y un botón «Cargar comisiones» que lleva a Configuración › Cuentas de cobro. Igual en el mapa (no dibujado).
6. **Período:** las píldoras que ya existen más «Este mes» («Hoy · Ayer · Esta semana · Este mes · Otro rango»). Error 400: bajo los campos, tarjetas con «—» y tabla en blanco.
7. **Mapa:** píldoras «30 días | 60 días»; los cuatro grupos son tarjetas que se tocan (nombre, cantidad y dos frases: qué es y qué hacer) y abajo la tabla del grupo elegido (Producto, Tickets, Vendido, Neta, Margen). Orden de RF-22; entra con «Estrella». Sin ventas: Tickets 0 y Margen «—». «≈» en la neta solo si la ganancia es estimada. `SIN_CLASIFICAR` no se muestra; `capital_parado` tampoco.
8. **Comisiones:** botón chico «Comisiones» en cada cuenta, entre «Probar» y «Editar». Modal 960×660 «Comisiones · <cuenta>»: a la izquierda «Vigentes | Historial»; a la derecha «Nueva comisión» (Medio en chips, Cuotas solo con Tarjeta, Comisión en %, Rige desde vacío = «Hoy») y pie «Guardar comisión · PIN».
9. **La comisión se carga en %** (0,99) y la pantalla la pasa a puntos básicos. Tarjeta sin cuotas se lee «Tarjeta · 1 pago».
10. Historial sin usuario (el contrato da `usuario_id`, no el nombre). `cuenta_inactiva`, 404 y errores de PIN: mismo renglón rojo bajo el formulario y artboards `PinDueno*` (no dibujados). Carga fallida del modal: panel de `ControlError`.
11. Cambios respecto del artboard `Configuracion`: sin descripción bajo el `h2` (decisión del 15/12) y la cuenta de ejemplo se llama «Almacén MP». Combinaciones nuevas: tarjeta de resumen que se toca; franja al pie de tabla; «≈».

## Decisiones del Dueño (2026-12-16) — aprobado con ajustes, ya aplicados
1. «≈» alcanza como marca de «estimada». 2. Frases de los grupos del mapa aprobadas. 3. Mapa como pestaña de Rentabilidad. 4. Sin «El resto» en el mapa. 5. «Ganancia neta» como viene del contrato (no descuenta «Otras comisiones»).
6. «Guardar comisión · PIN» apagado mientras la comisión está vacía.
7. Píldora «Este mes» y Rentabilidad abre con ella. **Toca el componente compartido** `PildorasPeriodo` (`PERIODOS_RAPIDOS`, `rangoDe` y `periodoElegido` en `lib/periodo.ts`): la suma aparece también en Informe de ventas, Ventas y Control; si no se quiere ahí, hace falta una opción del componente.
8. Error de comisión: «La comisión va de 0 % a 100 %.» (cambia el texto del backend; hoy el contrato dice otra cosa).
