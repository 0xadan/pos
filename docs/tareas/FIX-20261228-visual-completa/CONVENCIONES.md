# Reglas comunes (puntos 11 a 34): cómo se escribe y con qué pieza

El Dueño aprobó los 99 puntos de `docs/auditoria/2026-12-28-visual-completa.md`. Estas son las formas únicas.

- **Salir (11).** «Volver» donde se carga o confirma algo (también «Volver al cobro», «Volver a la lista»); «Cerrar» donde solo se mira. Nunca «Cancelar» para salir. Los dos, botón secundario (blanco), pegado a la izquierda del principal. «Cancelar el cobro» y «Cancelar el ticket» son acciones, no salidas: quedan.
- **No cargó (12).** `base/ErrorCarga.svelte` («No se pudieron leer los…», `onReintentar`; `sinFoco` en la caja). En lugar de la lista, la tabla o las tarjetas; con datos viejos a la vista, arriba y con `texto="Se muestra lo último que se supo."`. Nunca un cero, «No hay…» ni una tabla vacía por un error.
- **Cargando y guardando (13).** `base/Cargando.svelte` mientras se lee. Al mandar, el botón dice «Guardando…» (o su verbo) y lleva `ocupado={…}` de `Boton`, no `disabled`.
- **Error de un dato (14).** `error={…}` del `Campo` (rojo y texto debajo) y foco en ese campo. Un error del sistema, `Aviso tipo="error"` arriba.
- **No se puede deshacer (15).** El botón que abre: `variante="peligro"`. El que confirma: `peligro-lleno`. Siempre la misma forma para «Dar de baja».
- **Botones (16).** Todo lo que se toca es un `Boton` con borde, en todas las filas y no solo en la elegida. Nada de enlaces sueltos que parecen texto para acciones. WhatsApp: «Mandar por WhatsApp» (a alguien) y «Publicar» (ofertas).
- **Crear y guardar (19).** «Producto nuevo», «Cuenta nueva», «CUIT nuevo»: arriba a la derecha, ícono `mas`. «Guardar» sin ícono, salvo el tilde al confirmar dentro de una ventana.
- **Ventanas (20).** Ya resuelto en `base/Ventana.svelte`: el borde de arriba no se mueve.
- **Plata (21).** `formatearPantalla`; por kilo, `precioElKilo` («$12.000 el kilo»); en fiambrería, «$1.200 los 100 g» (RF-63); negativos, `formatearConMenos` («−$4.500», sin espacio).
- **Cuándo (22).** `cuandoVisible` («Hoy 10:40», «28/12 10:40», el año solo si no es este) y `diaVisible`, de `lib/fechaAR.ts`. Sin «ayer» ni minúscula. Para cargar una fecha a mano, campo escrito «dd/mm/aaaa».
- **Cortes (23).** El ancho libre va a la columna de texto; si no entra, dos renglones.
- **Vacío (26).** `base/EstadoVacio.svelte`, con recuadro, sin ícono salvo en la pantalla completa; el botón para empezar, adentro.
- **Apagado (27).** Lo pone `Boton` solo (gris, borde punteado). Sacar los `disabled:border-dashed!` y parecidos sueltos. El borde punteado no se usa en nada que ande, salvo las zonas para soltar un archivo y `EstadoVacio`.
- **Filtros (28).** `FilaBotones variante="pildoras"` para filtrar; segmentos para elegir una opción al cargar.
- **Prender y apagar (29).** `base/Llave.svelte`, con una línea que diga qué hace.
- **Títulos (24, 25).** Encabezado en un renglón a 1366. La pestaña lleva el número; el panel no lo repite.

## Lo que no se toca
La ayuda H conserva todos los atajos. Toda acción con mouse, con botón a la vista. Nada de plegables. Ningún aviso de plata, cobro sin confirmar, factura, PIN o seguridad se saca: se dice mejor. Sin rediseños: piezas que ya existen y tokens.

## Medidas (31; detalle de N- y V- en `docs/auditoria/2026-12-28-visual.md`)
- Filas de tabla: 40 px de lámina (`h-10`, `min-h-10`) con un renglón y 50 (`min-h-12.5`) con dos. Encabezado de tabla, el de `base/Tabla.svelte`.
- El importe principal de cada fila va en negrita y a la derecha, con 12 px o más hasta la columna siguiente. El botón del renglón, siempre en el borde derecho.
- Título de ficha: `text-pantalla font-extrabold`. Tarjetas de resumen: `base/TarjetaNumero.svelte`.
- IVA: lista (`ListaElegir`) en todos lados. Fecha a mano: `dd/mm/aaaa` escrito.

## Repartir sin pisarse
Cada uno toca solo los archivos de su sección. `components/base/**`, `app.css`, `lib/dinero.ts`, `lib/fechaAR.ts`, `CHANGELOG.md`, `docs/sistema/` y `ESTADO.md` los toca solo el orquestador: si hace falta un cambio ahí, se pide en el informe.
