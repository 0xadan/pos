# Comparación lado a lado (F4) — T-PC4-08 Notas para el turno siguiente

Referencia: `../pos-rediseno/almacen/render/<Nombre>.png` (fuente `almacen/project/<Nombre>.dc.html`). App: capturas de la iteración 2 (`capturas-notas/<Nombre>.png`), 1366×768 y `CajaNotasVarias1920` a 1920×1080. Se miraron los 16 pares enteros y ampliados (banda, botón de la cabecera, menú, tarjetas, insignias, avisos y pies), con muestreo de colores y medición de bordes píxel a píxel. No se miró el código.

**Veredicto: CAMBIOS REQUERIDOS** (2 correcciones menores y 1 punto a verificar).

## Tabla por artboard

| Artboard | Resultado | Detalle |
| :--- | :--- | :--- |
| `CajaNota` | Coincide | Banda 155–207, fondo `#E4ECFA`, borde `#9DB6E3`, «i», texto, autor y ✕ en su lugar. Botón «Hecha» 44 de alto (aceptado). |
| `CajaNotasVarias` | Coincide | «Hecha» y «Ver las 3» en el mismo lugar (±2 px de ancho por la letra). Alto 44 (aceptado). |
| `CajaNotasVarias1920` | **Diferencias** | Corrección 1: los botones de la banda no crecen. |
| `CajaNotaLarga` | Coincide | Corta con «…» una letra más tarde que el dibujo (ancho de letra, ver deliberadas 5). |
| `CajaNotaMarcada` | Coincide | Pasa a la nota siguiente con «Ver las 2». |
| `CajaNotasConAviso` | Coincide | Igual a `CajaNotasVarias` (aceptado). |
| `CajaAvisoTrasNotas` | Coincide | Botón «3 notas» 9–53 de alto, `#E4ECFA`, ícono y texto iguales. Sin aviso de salud ni «2 sin facturar» (aceptado). |
| `CajaNotasConCliente` | Coincide | Botón «3 notas» en la cabecera, sin banda. Sin «vencidos» ni «Debe» (aceptado). |
| `CajaCierresNotas` | Coincide | «Notas» en la segunda fila de Turno, «3 pendientes» en ámbar, mismas medidas. |
| `Notas` | Coincide | Marco 760×620, chips, tarjetas (230–310, 320–400, 410–519 en los dos), «Hecha» de 56 y pie idénticos. |
| `NotasHechas` | **Diferencias** | Corrección 2: tilde de la insignia. |
| `NotasVacia` | Coincide | Ícono de 28 y «No hay notas pendientes.» centrados igual. |
| `NotasError` | Coincide | Aviso rojo y «Reintentar» iguales. |
| `NotaNueva` | Coincide | Marco 640×460, área con foco, «0 / 200», «Dejar nota» apagado. |
| `NotaNuevaTope` | Coincide | Mismo corte de renglones, «195 / 200», botón `#123F33`. |
| `NotaNuevaError` | **Diferencias** | Punto 3: color del botón «Dejar nota». |

## Diferencias a corregir

1. **Botones de la banda a 1920×1080** (`CajaNotasVarias1920`). «Hecha» y «Ver las 3»: en la app miden 44 px de alto (y 204–248); en el dibujo, 49 px (y 201–250), porque van en `em` (`height: 2.75em` sobre letra `0.875em`) y crecen con la pantalla como el resto de la banda. En la app quedaron con alto fijo. Tiene que ser «el mayor entre 44 px y 2,75em»: 44 a 1366 (lo ya aceptado) y 49 a 1920. Revisar que la ✕ (`2.75em` de lado en el dibujo) siga la misma regla. Probable: el componente de la banda de la nota en `frontend/src/components/caja/` (el que dibuja «Hecha» / «Ver las N»).
2. **Tilde de la insignia de las hechas** (`NotasHechas`, «✓ Ana · hoy 8:12»). En la app el tilde es más chico (unos 7 px de ancho) y queda pegado al nombre (unos 2 px); en el dibujo es el carácter «✓» a 14 px en negrita (unos 10 px de ancho) seguido de un espacio normal (unos 4 px). Además la insignia mide 25 px de alto en la app y 24 en el dibujo (`padding: 4px 10px`, letra 14/700). Fondo `#E3F2EA` y color coinciden. Probable: el modal de la lista de notas en `frontend/src/components/caja/` (la tarjeta de «Hechas»).
3. **Botón «Dejar nota» con el error a la vista** (`NotaNuevaError`): en la app sale `#0C2D24`; en el dibujo, `#123F33` (igual que en `NotaNuevaTope`, donde la app sí da `#123F33`). Lo más probable es que la captura lo tome con el mouse encima después del clic; verificar. Si es un estado propio («guardando» o apretado que no se suelta tras el error), tiene que volver a `#123F33`. Probable: el modal «Nueva nota» en `frontend/src/components/caja/`, o el paso de la captura en el e2e.

## Diferencias deliberadas para el Dueño (no son fallas)

1. Sin «2 sin facturar» en la cabecera: datos de prueba. Por eso «3 notas» queda pegado al botón del teclado (x 942–1041 contra 811–908).
2. Sin aviso de salud (T-PC4-04) en `CajaAvisoTrasNotas` ni «$3.000 vencidos» / «Debe $6.000» (T-PC4-07) en `CajaNotasConCliente`; `CajaNotasConAviso` igual a `CajaNotasVarias`.
3. Botones de la banda de 44 px de alto a 1366 (mínimo táctil) contra 38,5 del dibujo.
4. Datos de la caja: ticket vacío («Ticket nuevo», $0, Cobrar apagado), 6 productos en vez de 9, sin «Pagos que no pasaron por la caja», cliente «Marta Gómez …» en vez de «Juan Pérez».
5. Letra: el dibujo se renderiza con «Adwaita Sans» antes que Inter, así que los textos difieren 1 a 2 % de ancho (por ejemplo, el título de la tarjeta mide 268 px en la app y 272 en el dibujo). No es un cambio de tamaño ni de peso.
6. Fondo de los modales: en el dibujo es un gris liso; en la app se ve la caja (o la lista, en «Nueva nota») debajo del velo, como en el resto de los modales.
7. En `CajaCierresNotas` el botón «Caja y cierres» de la cabecera queda resaltado mientras el menú está abierto; el dibujo no lo resalta. Viene del menú ya hecho (T-DIS-07), no de esta tarea.
8. El cursor del área de texto no sale en las capturas (parpadeo); el anillo de foco sí y coincide.
