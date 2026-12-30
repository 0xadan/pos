# 0147 — Encargado y vista simple: lista propia cerrada, borradores con clave y vista simple

- Estado: aceptada (2026-12-30, por delegación del Dueño, `docs/tareas/DELEGADO-20261230.md`)
- Tarea: T-AND1-04
- Requisitos: RF-23, RF-26, RF-99, RN-21, RN-30; 7.2 (propuesta 0177); CP-124 a CP-128

## Contexto

El Encargado (RF-99, RN-30) usa solo el celular: consulta precios y costos, crea productos con costo, cambia precios,
imprime etiquetas y carteles, anota faltantes y arma ofertas y pedidos en borrador. No vende, no cobra y no ve ganancias
ni ventas. Hasta ahora el celular se pensaba con el Cajero como base, así que cada ruta nueva podía abrirle algo de más.
Además, la vista simple (botones grandes, una cosa por pantalla) se prende o apaga por persona.

Tres cosas del diseño pedían una decisión técnica: cómo se cierra el permiso del Encargado, qué datos nuevos hacen falta
(autor de un borrador y clave para no repetir un alta por un corte) y cómo se cambia la tabla `usuario` para sumar el rol.

## Opciones

| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. Lista propia cerrada (`permisos/encargado.go`) y rol `ENCARGADO` con su propio mapa | Lo que no está en la lista no pasa, sea cual sea el nivel de la ruta; no se hereda nada del Cajero; la prueba de lista exacta lo cuida | Una ruta nueva se decide en tres lugares (`Celular`, `Encargado`, `Vedadas`) |
| B. Derivar el Encargado del Cajero y sacarle permisos | Menos código | Cualquier ruta nueva del Cajero le llega al Encargado por defecto; un descuido abre plata |
| C. Permisos por bits en `usuario` | Configurable por persona | Más columnas, más pantallas; el Encargado no tiene que poder elegir nada |
| D. Clave de solicitud en `solicitud_celular` | Reusa una tabla | Exige `producto_id` y `tipo IN ('PRECIO','ALTA')`, es de solo agregado y un pedido descartado se borra; obliga a rehacer una tabla de registro |

## Decisión

1. **Rol con lista propia cerrada.** `ENCARGADO` tiene el mapa `permisos.Encargado`; para ese rol manda solo el mapa, sea cual
   sea el nivel de la ruta. Lo que no está ahí da 403 `sin_permiso` «Un encargado no puede hacer esto.». `atenderEncargado`
   nunca llama a `atenderCajero`, y las rutas decodifican estricto: los costos solo los acepta el alta. Todo nivel saca las
   claves que contengan `margen`, `ganancia`, `rentabilidad`, `vendid`, `ventas_` o `facturad`.
2. **La caja falla cerrada.** `Aplicar` deja pasar a `DUENO` y a `CAJERO`; cualquier otro rol, también en `/ws`, recibe 403.
   `CambiarOperador` en la caja no acepta un encargado: devuelve el error de PIN incorrecto antes de verificar, sin intento
   y sin auditoría.
3. **`GET /api/usuarios` sin encargados por defecto.** Solo el Dueño con `?incluir_bajas=1` los recibe. Así ningún cliente
   viejo los ofrece para operar la caja (CP-127). `HistorialPrecio` pide las bajas para mostrar el nombre del encargado.
4. **Migración 0137 con `defer_foreign_keys`.** `usuario` se rehace con el mismo nombre (auxiliar, DROP, CREATE, INSERT
   nombrando columnas, DROP auxiliar). Nunca `RENAME`, que falla con las 45 referencias. Las claves foráneas de las hijas se
   controlan al COMMIT. Es la primera migración con esta receta (`docs/sistema/recetas/migracion.md`).
5. **Columnas fuera de 7.2.** `oferta.armada_por_usuario_id`, `oferta.clave_solicitud`, `oferta.huella_solicitud`,
   `pedido_proveedor.clave_solicitud` y `pedido_proveedor.huella_solicitud`, todas NULL en las filas viejas, con índice único
   parcial sobre la clave. El autor de un pedido ya es `usuario_id`. Por estas columnas se escribe la propuesta 0177 (solo texto).
6. **Descartar una oferta es pasarla a FINALIZADA.** Es la misma transición que hace `Finalizar`. Ya FINALIZADA: 204 sin auditar.
   Descartar un pedido borrador se hace con 204 si sigue en BORRADOR; el control de autor va dentro de la transacción.
7. **Autor de cada oferta.** `Insertar` guarda el operador en toda alta, también de la PC. Un Encargado ve y toca solo las suyas
   (lo ajeno da 404); el Dueño ve todos los borradores y, en la PC, el nombre de quien la armó.
8. **Costo con impuestos abierto al celular.** `POST /api/catalogo/costo-con-impuestos` queda para Dueño y Encargado. Es una
   cuenta del costo del alta (RF-92); el celular no redondea plata. El Encargado puede sumar IVA y otros impuestos al alta;
   el grupo de precio sigue solo del Dueño.
9. **Vista simple.** `usuario.vista_simple` (0/1) la fija el Dueño con PIN para cualquier persona activa, también para sí
   mismo. El Encargado la tiene prendida por defecto. Cambia en el próximo `GET /api/celular/sesion`.

**Riesgo aceptado.** `bajo_minimo` (booleano de `simular` y de `OfertaCelular`) permite deducir el margen mínimo probando
precios. El precio mínimo no viaja ni se muestra. Se acepta porque el Encargado ya ve el costo y el Dueño lo sabe; el control
real es que el servidor rechaza el precio bajo el piso, no que la respuesta lo esconda.

**Riesgo aceptado 2.** Un pedido ajeno ya enviado da 409 `pedido_no_editable`, no 404. El estado se mira antes que el autor
porque al enviar el pedido pasa a nombre de quien lo envió, y quien lo armó tiene que saber que ya salió. Un pedido ajeno en
borrador sí da 404.

## Consecuencias
- Una ruta nueva se decide en `Celular`, en `Encargado` y, si no es para celular, en `Vedadas`. La prueba de lista exacta y el
  recorrido de todos los patrones lo cuidan.
- Un cliente viejo que pida `GET /api/usuarios` no ve encargados para operar la caja.
- La vista simple y la vista común del Encargado son la misma app; cambia solo lo que muestra el inicio.
- No hay puertos, adaptadores, outbox ni estados nuevos. No hay dependencias nuevas.
- Cambios en `CLAUDE.md`: ninguno. Cambios en `.claude/rules/seguridad.md`: qué no ve el Encargado, y que `SiemprePIN` vale también al emparejar un celular.

## Cómo se revierte
- Código: quitar `RolEncargado` del alta y del mapa `permisos.Encargado`; los encargados dados de alta quedan sin poder entrar.
  Hasta entonces, dar de baja a cada encargado (`activo = 0`) es la vuelta rápida y no borra nada.
- Datos: la migración 0137 no se edita (es hacia adelante). Para volver atrás se escribe una migración 0138 que rehaga
  `usuario` sin el rol nuevo, o se deja el rol sin uso. Las columnas nuevas de `oferta` y `pedido_proveedor` quedan NULL y no molestan.
- Sin borrar nada de los registros: las ofertas y pedidos armados quedan como están.
