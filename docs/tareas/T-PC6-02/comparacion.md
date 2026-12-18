# Comparación lado a lado — T-PC6-02 (F4)

## disenador — T-PC6-02
Veredicto: CAMBIOS REQUERIDOS

Referencia: `../pos-rediseno/almacen/render/<Nombre>.png` (los 22 estados tienen dibujo en Almacén; manda sobre el boceto de Mostrador, `diseno-mostrador/SKILL.md`). App: `frontend/e2e/tmp-reposicion-comparacion.spec.ts`, 1366×768, 22 capturas + 3 extras. Diferencia de píxeles (fuzz 8 %): 0,6–1,9 % en pantallas; 7 % en modales (el dibujo no pinta la página detrás del velo: no es diferencia). Sin bloqueantes: estructura, textos, orden, colores de base y tamaños táctiles (botones de fila 44, «−»/«+» 48, primario del modal 60) coinciden.

- [IMPORTANTE] `frontend/src/components/compras/reposicion/PedidoBorrador.svelte:414` — El pie «Incluir último costo» mide 54 px sin costos y 74 px con costos; en el dibujo mide 66 px en los dos (`PedidoBorrador`, `PedidoBorradorCostos`), así que la tabla salta 20 px al tildar. Además la casilla arranca en x=291 (dibujo 295) y el rótulo en 327 (dibujo 334). Propuesta: alto fijo 4.125em, `px-[1.375em]`, separación casilla–rótulo 0.9375em.
- [IMPORTANTE] `frontend/src/lib/reposicionVista.ts:166` (`fechaFila`) — La fecha sale «9/12 09:30», «2/12 09:40»; el dibujo pone «09/12 09:30», «02/12 09:40» (`Pedidos`, `PedidoEnviadoSinTelefono`). Propuesta: día con dos dígitos.
- [IMPORTANTE] `frontend/src/components/compras/reposicion/ModalEnviarPedido.svelte:82` — «✓ Copiado» queda como secundario blanco con texto oscuro; en `PedidoEnviarCopiado` es fondo verde suave, borde verde y texto verde (estado de éxito). Propuesta: clase de éxito mientras `copiado`.
- [IMPORTANTE] `frontend/src/components/compras/reposicion/PedidoEnviado.svelte:62` — El aviso ámbar de `PedidoYaEnviado` / `PedidoNoEditable` no tiene la «✕» de cerrar que muestra el dibujo. Propuesta: pasar `onCerrar`.
- [MENOR] `frontend/src/components/compras/reposicion/ReposicionLista.svelte:193` — «Reintentar» sale neutro (borde gris, texto oscuro); en `ReposicionNoCarga` tiene borde y texto rojo de error.
- [MENOR] `ReposicionLista.svelte:177` — En `ReposicionNoCarga` el dibujo mantiene «Del 10/12 al 16/12» junto a los chips; la app no lo muestra cuando falla la carga.
- [MENOR] `ReposicionLista.svelte:243` y `PedidosLista.svelte:124` — El estado vacío usa el ícono «lista»; `ReposicionVacia` y `PedidosVacia` dibujan una caja (archivo). `EstadoVacio` no tiene ese ícono: falta agregarlo.
- [MENOR] `ReposicionLista.svelte:122` — En los dibujos, el rubro de los pesables lleva un cuadradito de color antes del nombre («▪ Fiambrería» rosa, «▪ Verdulería» verde); la app no lo pinta. La respuesta de `/api/reposicion` no trae color de rubro: pregunta para el Dueño si se suma o se saca del dibujo.
- [MENOR] `ReposicionLista.svelte:164` — Campo «Otro»: texto centrado y 98 px de ancho; dibujo alineado a la izquierda y 94 px. El borde rojo de error no se pudo ver: la captura tiene el foco puesto (anillo azul) y el valor es 91 en vez de 120 (dato de la spec).
- [MENOR] `ReposicionLista.svelte:214,233` — Fila de grupo de 56 px (dibujo 57: 56 + borde); al final de la lista se acumulan 3 px. El renglón marca · rubro queda a 23 px del nombre (dibujo 18).
- [MENOR] `PedidosLista.svelte:31,104` — Columna «Estado» 14 px más a la izquierda (x=1083, dibujo 1097) y «Productos» termina en 922 (dibujo 925); el nombre del proveedor sale de 17 px (dibujo 18).
- [MENOR] `ModalEnviarPedido.svelte:81` — «Sin teléfono» deshabilitado sale blanco con borde tenue; en `PedidoEnviarSinTelefono` es relleno beige sin borde (como el de la cabecera de `PedidoEnviadoSinTelefono`, que sí coincide).
- [MENOR] `ModalEnviarPedido.svelte:75` — Teléfono con más espaciado entre letras (arranca en x=799; dibujo 813).
- [MENOR] `components/gestion/Insignia.svelte` (uso en `PedidoEnviado.svelte:65`, `PedidoBorrador.svelte:420`, `PedidosLista.svelte`) — «✓ Enviado», «✓ Guardado»: el tilde es el carácter pegado al texto; el dibujo usa ícono con separación (insignia 6 px más ancha). En `PedidoEnviado.svelte:66` la fecha ocupa 171 px (dibujo 160; parece 17 px contra 16).
- [MENOR] `components/gestion/AvisoGestion.svelte:38` — Avisos de una línea de 51 px (dibujo 53); lo de abajo queda 2–3 px más arriba en `ReposicionProveedorBaja`, `ReposicionNoCarga`, `Pedido*Baja`, `PedidoYaEnviado`.
- [MENOR] `PedidoBorrador.svelte:420` — Tras un 409 al guardar (`PedidoProveedorBaja`, `PedidoProductoBaja`) la app oculta «✓ Guardado»; el dibujo lo deja. La app es más honesta (no se guardó): pregunta para el Dueño, no lo cambiaría.

Fuera de la tarea (navegación compartida, se anota): la app no muestra «Control» y «Conciliación» sale sin ícono; las insignias de Ofertas y Cobros son datos.

No comparable: `ComprasReposicion` (la spec no simula compras; solo se verificó la cabecera, que coincide: «Proveedores · Reposición · Leer boleta · + Cargar compra»). Extras sin dibujo: `extra-PedidoBorradorPesables` (la cantidad «4,2» no lleva «kg» en el campo), `extra-Reposicion-1920`, `extra-PedidoBorradorCostos-1920`.

Verificado sin hallazgos: cabeceras y migas de las 5 pantallas, chips de días y de estado, desplegable de proveedor, tabla con filas de grupo (insignias «Borrador» y «Sin teléfono», «Armar pedido» / «Editar pedido»), filas del borrador (72 px, «−»/«+», cantidad, pack, bultos, quitar), columna «Último costo» y total, modales de enviar y descartar (marco, cabecera, pie, textos), pedido enviado (tabla + «Texto enviado»), avisos de error y ámbar (color y texto).

Nota de la spec temporal: se agregó salir del borrador antes de montar la escena siguiente (`borrador36`), porque el guardado pendiente al desmontar caía en la escena nueva.

> Los 4 hallazgos importantes se corrigieron en el commit de cierre de la pantalla; los menores quedan listados arriba.
