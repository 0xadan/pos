# Diseño — T-PC5-04 Fotos de productos

Bocetos en `../pos-rediseno/bocetos/T-PC5-04/` (`project/*.dc.html`, PNG en `render/`, generador `gen/gen.py`). **Aprobado por el Dueño (2026-12-16) con la corrección del panel.**

## Artboards (13)
- Ficha, 1366×768: `ProductoFotoVacia` (sin foto), `ProductoFoto` (con foto), `ProductoFotoQuitandoFondo` (espera), `ProductoFotoSinFondo` (ya sin fondo), `ProductoFotoYaSinFondo` (409 `ya_sin_fondo`), `ProductoFotoErrorSubir` (413), `ProductoFotoErrorFondo` (503).
- Modales, 1366×768: `ProductoFotoWebcam`, `ProductoFotoWebcamSinCamara`, `ProductoFotoAntesDespues`, `ProductoFotoQuitar`.
- Caja: `CajaPesablesFoto` (1366×768) y `CajaPesablesFoto1920` (1920×1080), pestaña Fiambrería con botones con foto y sin foto.

## Base y patrones
- Ficha: `t-dis-06/bocetos/ProductoFichaPesable` (= `ProductoFicha` del lienzo con los campos reales). Se suma una tarjeta «Foto» arriba del historial, en la columna de 300 px; lo demás no cambia.
- Caja: `bocetos/T-PC4-02/gen/base-caja*.json` con el operador en la cabecera (T-PC4-02). Modales: `Cancelar` (640×460), marco de §2.3.
- Guía: botón chico 44 y peligro secundario (§3.1), deshabilitado con el motivo, recuadro de dato y vacío (§3.5, §3.10), aviso de una línea con ✕ (§3.9, `UsuariosError`), espera en una fila (§3.10), panel «!» con dos salidas (§3.10), pie con una primaria o roja llena (§2.3).
- Fotos de ejemplo: siluetas neutras como T-PC5-02; «con fondo» = mostrador gris, «sin fondo» = silueta sobre blanco con borde.

## Textos fijados por el contrato o la entrada
- Contrato (`02-plan.md`), tal cual: «La foto pesa más de 5 MB. Elegí una más liviana.», «No se pudo conectar con la IA. Probá más tarde.», «Esta foto ya no tiene fondo.». Los demás errores del contrato van en el mismo aviso con su mensaje textual.
- Entrada: «Subir foto», «Sacar con la webcam», «Quitar fondo», «Quitar foto». El maestro (RF-56, RF-63) no fija textos de pantalla.
- Propios: «Foto», «Sin foto», «Quitar fondo manda la foto a Google.», «Quitando el fondo…», «Puede tardar 45 segundos.», «✓ Sin fondo», «Sacar», «No se encontró la cámara», «Reintentar», «Fondo quitado», «Antes», «Después», «Listo», «¿Quitar la foto?».

## Decisiones
1. Aviso de Google: una línea fija bajo los botones, solo cuando «Quitar fondo» está disponible. Sin confirmación previa.
2. Sin foto solo se ven «Subir foto» y «Sacar con la webcam»; «Quitar fondo» y «Quitar foto» aparecen con foto (el 409 `sin_foto` no llega a verse).
3. Espera: fila azul en la tarjeta y los cuatro botones de foto deshabilitados; el resto de la ficha sigue andando.
4. Errores: aviso rojo de una línea arriba de la ficha, con ✕. `ya_sin_fondo` y `quitando_fondo` van en azul («i»).
5. Ya sin fondo: el botón pasa a «✓ Sin fondo» deshabilitado y se va la línea de Google.
6. Webcam: modal con vista 4:3; «Sacar» sube la foto y cierra. Sin cámara o sin permiso: panel «!» con «Reintentar» y «Subir foto».
7. Antes/después: modal que se abre al terminar de quitar el fondo (el «antes» lo guarda la pantalla; la API no lo devuelve).
8. «Quitar foto» pide confirmación mostrando la foto, sin texto.
9. Caja: miniatura de 2,5em (40 px; 2,25em con 3 columnas) a la izquierda del nombre y el PLU debajo del nombre. El precio no se corta en «100 / g».

## Decisiones del Dueño (2026-12-16)
1. Panel: si algún botón de la categoría tiene foto, todos van iguales: misma altura (5,4em con 2 columnas, 6,2em con 3) y PLU debajo del nombre; el que no tiene foto deja el lugar de la miniatura vacío (`fondo`). En una categoría sin ninguna foto, el botón queda como hoy.
2. Al Cajero se le oculta «Quitar fondo»; el aviso de tope de T-PC6-13 va en el lugar de la línea de Google.
3. No se agrega `sin_fondo`: alcanza el aviso del 409. Sin «Volver a la anterior» (a ideas).
4. La webcam saca y sube directo. «Quitar foto» va con confirmación.
5. Miniatura de 40 px. En 1920, precio en dos renglones.
6. Los mensajes del contrato quedan como están.
