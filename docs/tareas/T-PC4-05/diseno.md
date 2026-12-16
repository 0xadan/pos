# Diseño — T-PC4-05 Informe de control

Bocetos en `../pos-rediseno/bocetos/T-PC4-05/project/<Nombre>.dc.html`; PNG en `../pos-rediseno/bocetos/T-PC4-05/render/<Nombre>.png` (1366×768; el informe de ventas no tiene versión 1920). Generador: `gen/gen.py`. Render: `make lienzo FRONTEND=/home/arod/Projects/pos/frontend LIENZO=../pos-rediseno/bocetos/T-PC4-05 PANTALLAS="Control ControlPorUsuario ControlVacio ControlError ControlCsv"`. Comparado con `Informe` del lienzo. **Aprobado por el Dueño el 2026-12-15** con los cambios de abajo, ya aplicados.

| Artboard | Estado | Base | Guía |
| :--- | :--- | :--- | :--- |
| `Control` | Semana con 6 eventos (3 cajones, 2 anulaciones, 1 descuento), vista «Eventos» | `Informe` (marco, segmentado, tarjetas, pie) + `Ventas` (chips, tabla) | 2.3, 3.2, 3.4, §7 «Informe de aperturas» |
| `ControlPorUsuario` | La misma semana, vista «Por usuario» (Marta y Dueño) | ídem | 3.4 |
| `ControlVacio` | «Hoy» sin eventos | ídem + `CajaVacia` | 3.10 vacío |
| `ControlError` | No cargó | ídem + panel de `CobroRechazado` (como `ResumenError` de T-PC4-04) | 3.10 error |
| `ControlCsv` | Recién descargado el CSV | ídem | 3.8 (como «✓ Copiado» de T-PC4-04) |

## Decisiones
1. **Modal propio «Informe de control»**, 960×680: el mismo marco y alto que hoy tiene el informe de ventas en la app (el artboard `Informe` mide 660 porque no tiene las píldoras de período). Se abre desde «Caja y cierres», al lado de «Informe de ventas» (no se dibujó el menú; sin tecla nueva).
2. **Misma estructura que el informe de ventas:** segmentado arriba («Eventos | Por usuario»), píldoras «Hoy · Ayer · Esta semana» + «Otro rango» (el componente que ya existe, sin cambios), tres tarjetas de resumen y el recuadro con la tabla.
3. **Tarjetas:** cantidad grande (28/800) y, a la derecha en la misma línea, el importe (18/700). «Cajón sin venta» no lleva importe. Las tres neutras: ninguna en ámbar (la receta de la guía pintaba «Sin venta», pero acá todo es de control).
4. **Tabla de eventos:** Fecha · Tipo · Usuario · Autorizó · Motivo · Importe. El tipo va en texto 600, sin insignia (no es un estado). Motivo, autorizante o importe vacíos: «—». Orden: del más nuevo al más viejo. Filas de 52: entran 4 y el resto se desplaza.
5. **No se muestran** `detalle` ni el número de venta: la entrada no los pide; quedan en el CSV.
6. **Por usuario:** una fila por usuario con las cinco cifras del contrato; sin fila de total (ya está en las tarjetas).
7. **Vacío:** la tabla conserva la cabecera, tarjetas en 0 y «Descargar CSV» apagado. Texto de la entrada, con punto final.
8. **Error:** panel en el lugar de la tabla con «Reintentar»; tarjetas con «—» y CSV apagado. Uno solo para todos los errores.
9. **CSV:** el botón pasa a «✓ Descargado» un momento. No empuja la tabla (hoy el informe de ventas mete un aviso verde arriba con el nombre del archivo).
10. **Sin «Imprimir»** (el backend no lo tiene) y sin PIN. **Cargando** no se dibujó (es local): tarjetas con «—» y CSV apagado.
11. Combinación nueva: tarjeta de resumen con dos cifras.

## Decisiones del Dueño (2026-12-15)
1. Modal aparte (no una pestaña del informe de ventas).
2. «Por usuario» en pestaña.
3. Eventos del más nuevo al más viejo: la pantalla invierte el orden de la API.
4. Solo lo ve el Dueño (la ruta ya está vedada al Cajero en `shared/permisos/rutas.go`).
5. «Cajón sin venta» y «Autorizó» quedan.
6. Sin número de venta en la pantalla (queda en el CSV).
7. CSV: solo el botón «✓ Descargado», sin texto al lado.
8. Con punto final: «Sin eventos en el período.» y «No se pudo cargar el informe.».
9. Datos de ejemplo: el usuario y autorizante se llama «Dueño», no «Adán».
