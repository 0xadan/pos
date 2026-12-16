# Diseño — T-PC4-04 Resumen diario y avisos de salud

Bocetos en `../pos-rediseno/bocetos/T-PC4-04/project/<Nombre>.dc.html`; PNG en `../pos-rediseno/bocetos/T-PC4-04/render/<Nombre>.png`. Generador: `gen/gen.py` (usa las bases de caja de `../T-PC4-02/gen/`). Render: `make lienzo FRONTEND=/home/arod/Projects/pos/frontend LIENZO=../pos-rediseno/bocetos/T-PC4-04 PANTALLAS="…"`. Comparado con `CajaOperadorCajero` y `CierreZ` del lienzo. **Aprobado por el Dueño (2026-12-15) con los cambios de abajo, ya aplicados.**

| Artboard | Estado | Base | Guía |
| :--- | :--- | :--- | :--- |
| `CajaAvisoAdvertencia`, `…1920` | Caja con un aviso de advertencia | `CajaOperadorCajero` (+`1920`) | 2.2, 3.9 una línea |
| `CajaAvisoGrave` | Caja con un aviso grave | ídem | 3.9 |
| `CajaAvisosVarios`, `…1920` | Caja con 2 avisos (1 grave) | ídem | 3.9 |
| `AvisosLista` | Lista que abre «Ver los 2» en la caja | `Cancelar` (640×460, sin pie) | 2.3, 3.9 |
| `CierreZAvisos` | Previa del Z con 3 avisos | `CierreZ` | 3.9 |
| `AvisosListaZ` | Lista que abre «Ver los 3» en la previa | `Cancelar` (640×460, sin pie) | 2.3, 3.9 |
| `CierreZCerrado` | Resultado del Z: «Turno cerrado» + «Enviar resumen» | `CierreZ` (marco) + `CobroQR` (panel) | 2.3, 3.10 |
| `CierresEnviarResumen` | Lista de cierres (F6) con «Enviar resumen» | `Espera` (como `ModalReimprimirCierre`) | 3.3 en modal |
| `Resumen` | Texto + «Copiar» + «Abrir WhatsApp» | `Cancelar` (marco, 640×600) | 2.3, 3.5 recuadro de dato |
| `ResumenCopiado` | Recién copiado | ídem | 3.8 |
| `ResumenError` | No cargó el resumen | `CobroRechazado` (panel) | 3.10 |

## Decisiones
1. **Banda = el aviso de una línea de la caja**, en su mismo lugar (el ticket no pierde líneas). Advertencia: ámbar con «!». Grave: rojo con «✕». Sin avisos no hay nada.
2. **Siempre una línea.** Con varios se ve el más grave (el primero de la API) y «Ver los N» abre la lista.
3. **La ✕ de la banda** la cierra hasta el próximo turno. En el Z no hay ✕.
4. **Resultado del Z (pantalla nueva):** hoy el modal se cierra solo. Queda abierto en 760×520; «Listo» (y la ✕) vuelven a la caja. No muestra el backup de este Z (es de T-PC6-14).
5. **Lista de cierres:** «Enviar resumen» secundario a la izquierda de «Reimprimir», en cada fila.
6. **Resumen:** modal «Enviar resumen» con el campo `texto` en un recuadro de dato. «Abrir WhatsApp» es negro (el verde es solo de cobrar). «Copiar» pasa a «✓ Copiado» un momento; sin aviso aparte.
7. **Error del resumen:** panel «No se pudo armar el resumen» + «Reintentar» (texto del frontend); los dos botones del pie, apagados.
8. **Cargando:** no se dibujó (es local); mientras tanto, los dos botones apagados.
9. Combinaciones: aviso de la caja dentro de un modal (sin ✕); panel de espera con círculo verde «✓»; secundario en verde claro para «✓ Copiado».

## Decisiones del Dueño (2026-12-15)
1. **Textos con punto final**, corregidos en el backend: «Hay 3 facturas trabadas hace más de 24 h.» (antes «comprobantes sin CAE») y «Falta cargar la frase del backup.» (antes «…faltó la frase del Dueño»). Los demás: «El último backup no se pudo crear.», «El último backup no se subió a Drive.», «Queda poco espacio en el disco (7,5 % libre).».
2. **Facturas trabadas no va en la banda de la caja** (ya está el chip «2 sin facturar»): ni cuenta en «Ver los N» ni sale en su lista. En el Cierre Z sí.
3. **Los avisos no llevan a ningún lado.**
4. **Otro aviso de la caja** (transferencia, código inexistente) tapa la banda mientras está; después la banda vuelve.
5. **Resultado del Z sin avisos:** solo «Turno cerrado» / «Cierre Z Nº 214 · Faltan $300» y el pie.
6. **Previa del Z:** una línea con «Ver los N» que abre la lista encima del cierre; el cierre no crece.
7. **La lista de cierres se titula «Cierres»** (antes «Reimprimir cierre»).
8. **Resumen:** CUIT con guiones (27-30000002-4) y «Diferencia de caja: Faltan $300». Cambio del backend.
