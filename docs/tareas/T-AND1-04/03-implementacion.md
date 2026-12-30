# Implementación — T-AND1-04

## Tanda 1: rol y permisos (backend)
- Hecho según el plan: migración 0137, `permisos/encargado.go`, caja que falla cerrada, `CrearUsuario`, `FijarVistaSimple` (`usuarios/vista_simple.go`), `PersonaDe`.
- `ListarActivos` sigue trayendo encargados (lo usa `/api/celular/personas`); el filtro va en `GET /api/usuarios`.
- `permisos/rutas.go` (Vedadas) suma `PUT /api/usuarios/{id}/vista-simple`; `rutas-sin-celular.txt` ya lo traía de las pruebas.
- Carteles siguen `SoloDueno` hasta la tanda 2.
- Pendiente: `POST /api/usuarios/{id}/pin` con un encargado y formato malo responde «El PIN del cajero…» (el contrato solo pide el texto en el alta).
- Pendiente: documentación (`docs/sistema/`, `.claude/rules/seguridad.md`, ADR 0147, CHANGELOG) al cierre; rótulo de `USUARIO_VISTA_SIMPLE` en `auditoriaVista.ts` (tanda 3).

## Tanda 2: borradores, costos, alta y carteles (backend)
- Hecho: `ofertas/{servicio,adaptadores/http}/borrador_celular|celular.go`, `catalogo` (`borrador_pedido_celular.go`, `borradores_celular.go`, alta con costo, piso del «+5 %»), permisos, carteles del Encargado, mensaje de PIN del encargado.
- La migración 0137 no cambió. Sin dependencias nuevas.
- Desvío: en PUT y descartar de un pedido se mira el estado antes que el autor (al enviar, `usuario_id` pasa a quien envía): un pedido enviado ajeno da 409 y no 404.
- Desvío: descartar una oferta convertida en combo o grupo en la PC da 409 `solo_en_pc` (mismo control que editar; el contrato no lo listaba).
- Pruebas a corregir (qa): `celulares_encargado_carteles_test.go` l. 56 (`GET /api/carteles` es una lista y `pide` espera un objeto) y l. 130 (mismo PNG con `copias=2` da `cartel_en_cola`).
- Pendiente: rótulos de `OFERTA_BORRADOR` y `PEDIDO_BORRADOR` en `auditoriaVista.ts` (tanda 3) y documentación al cierre.

## Tanda 2, ajustes del orquestador
- `POST /api/celular/productos` acepta `costo_otros_impuestos_pb` y guarda el desglose en porcentajes. `POST /api/catalogo/costo-con-impuestos` queda abierta a Dueño y Encargado: el celular no redondea plata.
- Dos pruebas de carteles estaban mal armadas (decodificaban una lista como objeto; repetían el PNG).

## Tanda 3 — PC
- Alta con «Qué es», llaves de vista simple con PIN, columna «Igual para todos los encargados», «La armó Marta», rótulos de auditoría. Rojo: 8 pruebas; después, verde.
- Desvíos: «Usuario nuevo» sigue en la cabecera del panel; la nota del PIN y el ancho de la derecha, como hoy; los botones de la fila bajan de renglón en vez de cortarse.

## Tanda 4 — celular
- 4a: vista simple (inicio, pie fijo, ver precio, costos, precio, alta por pasos, etiquetas) y vista común del Encargado.
- 4b: ofertas, pedidos y carteles; costo e IVA en el alta común.
- Desvíos: el resumen de un pedido nuevo no muestra el costo estimado (lo muestra guardado); los pesables se piden por kilo; el producto de una oferta no se cambia (se descarta y se hace otra); el IVA ofrece siempre 21 %, 10,5 % y sin IVA; la fecha usa el control de Android; «se pisa con» no se muestra.

## Comparación con las láminas (68 capturas)
- Corregido: aclaración pegada en «Llevando varios», «Se acabó» termina en su pantalla de hecho, «Ver los faltantes» en lugar fijo, nombre y estado de la llave en un renglón.
- Desvíos que quedan: el importe toma los puntos al salir del campo, como en el resto de la app; el aviso de error va a 14 px, más legible; «Más» del Cajero suma Faltantes, Notas del turno e Instalar, y no muestra Avisos, que son solo del Dueño; Pedidos suma «Ver los faltantes».
- No comparado a ojo: cámara, estados sin conexión y listas de costos cargadas.
