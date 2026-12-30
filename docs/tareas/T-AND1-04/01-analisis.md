# Análisis — T-AND1-04 Encargado y vista simple

## Tarea (del plan)
> RF-26, RF-99 y RN-30 (propuesta 0172): rol que usa solo el celular, vista simple por persona, ofertas y pedidos en borrador, comparar costos. Láminas primero. Depende de T-AND1-01 y 02. *Acepta:* CP-124 a CP-128.

Marcas: ninguna.

## En alcance
| ID | Qué pide | Parte |
| :--- | :--- | :--- |
| RF-26 | Rol Encargado, solo celular; alta y baja en la PC con PIN; bloqueo como cajero; no opera la caja | solo "AND-1" |
| RF-99 | Vista simple por persona (prendida en encargado); botones grandes Ver un precio, Producto nuevo, Etiquetas, Ofertas, Pedidos; letra grande; una cosa por pantalla; Volver e Inicio fijos; confirmar antes de guardar o imprimir; no cambia permisos | total |
| RN-30 | Lista de lo que puede y no puede; el servidor lo rechaza | total |
| RF-23 | El encargado usa la PWA; ve costos, no ganancias ni ventas en plata; precio de grupo solo el Dueño | solo lo del encargado |
| RN-21 | Alta y vista simple: PIN y auditoría. Borrador de oferta o pedido del encargado: auditoría. Cambio de precio y rechazo bajo costo: auditoría | esas filas |
| RN-25 | El encargado no guarda bajo el piso, ni con PIN | total |
| 7.2 USUARIO | rol `ENCARGADO`, `vista_simple` | total |
| RF-17, RF-90, RF-16, RF-92 | Comparar costos, pedido borrador, cartel, costo con impuestos | solo lo que usa el encargado desde el celular |

### Casos de prueba
- CP-124: vender, cobrar, cambiar costo, activar oferta y mandar pedido dan 403; sin ganancias ni ventas en plata.
- CP-125: costo $1.500; $2.100 se guarda y se audita a su nombre; $1.400 no.
- CP-126: oferta del celular no rige hasta que el Dueño la activa.
- CP-127: no aparece en el cambio de operador de la PC y su PIN no sirve.
- CP-128: cambia inicio y tamaño; los permisos son iguales.

### Reglas que aplican
Centavos y `cambiarPreciosTx` con historial; piso de costo; claves de solicitud (alta, precio, oferta, pedido); ruta del celular cerrada por defecto; PIN y auditoría; migración solo hacia adelante; lámina antes de código.

## Fuera de alcance
- Vender sin sistema y copia de datos: T-AND2-01 y 04 (esa copia tendrá que respetar el rol).
- Compra encargada y permiso «Hace las compras» (RF-78, RF-94): T-AND2.
- Modo Mayorista, pack/bulto y «costo visto» (RF-24, RF-42): AND-2.
- Publicar ofertas (RF-57): AND-3. Asistente en el celular: T-AND1-03.
- Cargar listas o boletas, resultados y sugerencias de ofertas, grupos, stock, mandar o recibir pedidos.

## Dependencias
- Usa vinculación, operador y PIN por celular (AND1-01) y productos, precio, etiquetas, carteles y faltantes (AND1-02). Sus [Persona] no frenan.
- Ya existen: pedido `BORRADOR` (catalogo), oferta `BORRADOR` (ofertas), `GET /api/compras/listas/comparar` (RF-17), faltantes.

## Huecos (decisiones propuestas; ninguna bloquea)
| # | Hueco | Opciones | Recomendación |
| :--- | :--- | :--- | :--- |
| 1 | Qué es «comparar costos» | a) comparación de listas RF-17; b) además historial de compras; c) pantalla nueva | a) dentro de la ficha, más el historial que la ficha ya trae; solo lectura. Sin datos: «No hay listas de este producto» |
| 2 | Qué pedidos en borrador toca | a) todos; b) solo los propios | b) crea, edita y descarta los suyos; el Dueño los ve y manda en la PC |
| 3 | Ofertas: estado y edición | a) crea y edita solo sus BORRADOR; b) cualquier borrador | a) el servidor fuerza `BORRADOR` (hoy el vacío es ACTIVA) y el margen mínimo por defecto, sin forzar piso ni PIN; no activa, finaliza ni toca activas |
| 4 | Tipos de oferta en el celular | a) todos; b) precio y por cantidad | b) de producto; combos y cruzada quedan en la PC |
| 5 | El simulador y la ficha muestran margen o ganancia | a) mostrar; b) ocultar y sacar en el servidor | b) ve costo, precio y «queda por debajo del mínimo»; ni margen $/% ni ventas |
| 6 | «Carteles de ofertas activas» | a) ACTIVA vigentes; b) también programadas | a) validado en el servidor, también al imprimir y reintentar; sin modelos ni PDF |
| 7 | Anotar faltantes y comparar no tienen botón en RF-99 | a) en la ficha de «Ver un precio»; b) botones nuevos | a) también el cambio de precio; faltante: anotar y quitar como el Cajero |
| 8 | Vista simple en Cajero o Dueño: «Vender» y «Más» no están en los botones, y CP-128 pide lo mismo | a) se pierden; b) enlace chico «Más» a lo común; c) sexto botón | b) solo para quien tiene esas funciones; anotar en DELEGADO (roza «solo botones grandes») |
| 9 | Botones según rol | — | Cajero: Ver un precio, Producto nuevo, Etiquetas. Encargado y Dueño: los cinco |
| 10 | Inicio y secciones del encargado en vista común | a) las 5 de RF-23; b) recortadas | b) solo lo permitido; sin ventas, caja, clientes, cobros, notas ni avisos |
| 11 | Costo en el alta | a) obligatorio; b) opcional | b) con la elección de impuestos de RF-92; si hay costo y el precio queda debajo, no se crea. No cambia costos existentes |
| 12 | Precio de grupo, pesable, libre | — | Grupo: rechazar («solo el Dueño»), ya lo hace. Pesable: precio por kg. Libre: no. Igual al costo vale |
| 13 | PIN del encargado en la PC | a) rechazar sin sumar intentos; b) «PIN incorrecto» con intentos | a) no sale en la lista de la caja y el servidor lo trata como inexistente; un operador ENCARGADO guardado en la caja no vale |
| 14 | PIN repetido y autorizaciones | — | Único entre todos los usuarios, como hoy. No autoriza nada; las acciones «con PIN» le quedan negadas aunque se mande el del Dueño |
| 15 | Sesión en el celular | a) como cajero; b) vence a 15 min | a) queda elegido hasta salir o cambiar; mismo bloqueo por persona |
| 16 | Baja, reactivar, desbloquear, permisos | — | Igual que cajero, con PIN y auditoría (`USUARIO_REACTIVADO`); sin los tres permisos de cajero; no se convierte de rol |
| 17 | Vista simple: quién y cuándo rige | — | Solo desde la PC con PIN del Dueño, para cualquier persona; rige en el próximo pedido de sesión del celular |
| 18 | Proveedores, para pedidos y comparación | — | Solo nombre y lo necesario del pedido; sin deudas ni pagos. Sin `asignar-proveedor` |

## Contradicciones
- `.claude/rules/seguridad.md` dice que `SiemprePIN` queda «solo para emparejar y cambiar el PIN del Dueño»; RN-21, `permisos-y-pin.md` y ADR 0143 suman el pedido del código de vinculación. Corregir la regla (no es cambio al maestro).
- La regla dice que los costos se le sacan «al Cajero»; hay que sumar qué se le saca al Encargado (margen y ganancia).
- RN-21 nombra «Reactivar un cajero»; para el encargado se aplica la fila «usuarios» (PIN y auditoría).

## Riesgos
- `shared/permisos/celular.go`: todo rol que no es Dueño pasa por `atenderCajero`. El Encargado necesita lista propia, cerrada por defecto. Los carteles hoy son `SoloDueno`.
- `shared/permisos/permisos.go` (caja): `Rol != Cajero` es acceso total.
- `shared/usuarios/operador.go`: en PWA solo se respeta un operador guardado si es Cajero.
- Revisar los `Rol == RolCajero` (contabilidad, pos, backups, fiscal, configuración, `proveedores.go`, `contabilidad/.../mermas.go`): varios tratan como Dueño al que no es Cajero.
- `usuario.rol` tiene `CHECK IN ('DUENO','CAJERO')` (0001): la migración reconstruye una tabla con muchas FK.

## Decisiones (delegadas, 2026-12-30)
Se toman las 18 recomendaciones. Además:
- Notas del turno, avisos y WebSocket de datos: RN-30 no los nombra, el encargado no los recibe.
- El Dueño, en su celular, también arma ofertas y pedidos en borrador (RF-99 le da los cinco botones) y ve los de todos. Activar y mandar sigue siendo en la PC.
- El borrador guarda quién lo armó. En la PC se ve ese nombre en la oferta, para que el Dueño sepa qué revisar.
