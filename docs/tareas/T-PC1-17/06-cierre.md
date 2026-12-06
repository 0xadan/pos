# Cierre — T-PC1-17 Impresora Epson TM-T20II, cajón y reimpresión

Estado: **cerrada salvo [Persona]**. Lo automático está verde (`make test`, `make lint`, `make test-e2e`, guardarraíles, trazabilidad). Falta que el Dueño pruebe con la impresora real.

## Qué se hizo
- **Repartidor de `VentaConfirmada`** (`pos/servicio/repartidor.go`): único manejador del evento. Publica los derivados `CajonAperturaPedida` (si hay efectivo) y `TicketImpresionPedida` (si se eligió imprimir) en la misma transacción que marca el evento como procesado. Cada derivado trae `vence_en` (cajón 60 s, ticket 120 s).
- **Hardware** (`backend/internal/hardware/`): ticket no fiscal (11.1) con acentos y ñ en PC858 (tabla propia), corte parcial, pulso del cajón por `ESC p`, manejadores idempotentes con avisos a la caja por WebSocket, adaptador real `usblp` (no bloqueante, con drenaje) y `FakeImpresora` con golden files en `testdata/escpos/`.
- **Reimpresión `P`** (`pos/servicio/reimpresion.go`, `POST /api/caja/ticket/reimprimir-ultimo`): última venta confirmada del dispositivo, cualquier turno, línea «REIMPRESIÓN», auditoría `TICKET_REIMPRESO` sin PIN, sin tocar el ticket en curso. Sin ventas: 404 «No hay ticket para reimprimir.».
- **Pantalla**: `P` en Escaneo reimprime; avisos de falla de la impresora (no bloquean la caja); ayuda `H` con `P` habilitada, `G` y `F6` siguen «Próximamente».
- **Configuración**: `POS_IMPRESORA` (`falso` en `make dev`, `frontend/e2e/servidor.sh` y `paquete.sh`), `config/impresora.json` (`{"columnas":48,"cajon_pin":2}`) y `config/comercio.json` (datos de ejemplo, no reales).
- **Subcomando** `pos-server prueba-impresora [cajon]`.
- **Documentación**: ADR 0018, CHANGELOG, CLAUDE.md (sección Hardware, regenerado con `generar.py`), propuestas 0005 a 0008 al documento maestro (sin editarlo).

## Qué quedó fuera
- `G` (abrir cajón sin venta, T-PC1-19); tickets internos y `F6` (T-PC1-18); etiquetas (T-PC1-20); reimpresión desde `Alt+T` (T-PC1-22); medios Manual y HU-16 (T-PC1-23); pantalla de configuración (T-PC1-24); udev, CUPS e instalación (T-PC1-26). La regla udev de `/dev/epson-pos` todavía no existe: hasta T-PC1-26, usar `POS_IMPRESORA=/dev/usb/lp0` si no está el enlace.
- Factura, QR y «Comprobante en trámite» (PC-3). `DLE EOT`. Recuperar el aviso al reconectar el WS.
- Las propuestas 0005 a 0008 se aplican al maestro solo con aprobación del Dueño.

## Desvíos del plan para aprobar
Según `04-revision.md` y `03-implementacion.md` (columna «Visible para el Dueño»):

| Desvío | Por qué | Decisión del Dueño |
| :--- | :--- | :--- |
| `P` también anda sin turno abierto (y no con turno cargando o en error) | «Último ticket de cualquier turno», como `V` | Aprobar o pedir cambio |
| Aviso «descartado» del ticket y del cajón visibles hasta «ok» o cerrar con el botón (Esc no los cierra) | No estaba fijado; el cajero tiene que ver la falla | Aprobar |
| Sonido de error y dos avisos a la vez (ticket y cajón) | Hallazgo de revisor-caja (ronda 1) | Aprobar |
| El mensaje de `P` se va solo a los 5 s | No estaba fijado | Aprobar |
| Datos largos del comercio, operador, medio o cliente se recortan a N columnas (no se parten) | La especificación solo pide no pasar de N | Aprobar |
| Texto de la página de prueba («Prueba de impresora», «Ancho: N columnas», «Si se lee bien, está lista.») | Para que el Dueño sepa qué mirar | Aprobar |
| Ticket que no se puede componer se descarta enseguida con aviso (no se reintenta) | Es determinista; reintentar no lo arregla | Aprobar |
| Mensajes de `prueba-impresora` (ENXIO/ENODEV → «No se encontró la impresora», `EBUSY` → «ocupada», escritura parcial → «recibió solo una parte») | Mensajes cortos para el Dueño | Aprobar |
| **`pos-server prueba-impresora cajon` pide el PIN del Dueño y audita `CAJON_ABIERTO`** (origen «consola», en «Caja PC») | Lo marcó revisor-seguridad (RN-21). Decidido por el Dueño el 2026-12-06 | Decidido. Ver ADR 0018 |

## Revisión
- Ronda 1: revisor-alcance CAMBIOS (ADR, CHANGELOG, CLAUDE.md y propuestas: hechos en F6; desvíos: en esta tabla), revisor-dinero APROBADO, revisor-datos APROBADO, revisor-pagos CAMBIOS (corregido y aprobado en ronda 2), revisor-seguridad APROBADO con la decisión de `prueba-impresora cajon`, revisor-caja CAMBIOS (corregido y aprobado en ronda 2).
- Menores anotados en el ADR 0018 (riesgos aceptados, notas para PC-3, deuda).

## Entrada de CHANGELOG
```markdown
- T-PC1-17: la caja ya imprime en la Epson TM-T20II y abre el cajón. Todavía no se probó con la impresora real: la prueba la hacés vos (ver `docs/tareas/T-PC1-17/06-cierre.md`).
  - **Cajón:** al confirmar un cobro con efectivo (solo, o combinado con fiado) se abre el cajón. Si el cobro es solo fiado o con otros medios, no se abre.
  - **Ticket no fiscal:** si elegiste imprimir (`Enter` o `P`, según la configuración de impresión), sale el ticket con el nombre, la dirección y el teléfono del comercio (`config/comercio.json`; si falta un dato, esa línea no sale), la fecha y hora, el número de ticket, el operador, los productos con cantidad o peso y precio, los pagos y el vuelto. Si es fiado, sale el cliente y su saldo. Todo con acentos y ñ, y termina con la leyenda «Documento no válido como factura» y corte de papel.
  - **Reimprimir con `P`:** en Escaneo, `P` reimprime el último ticket que se cobró en la caja, aunque sea de otro turno. Sale con la línea «REIMPRESIÓN» y la fecha original. Podés apretarlo con un ticket en curso: el ticket sigue como estaba. Queda anotado en el registro de auditoría, sin pedir PIN. Sin ventas, suena un error y avisa «No hay ticket para reimprimir.».
  - **Si la impresora falla** (apagada, sin papel, tapa abierta o desconectada): la venta queda cobrada igual. El cajón se intenta un minuto y el ticket hasta unos dos minutos; si no sale, la caja avisa «No se imprimió el ticket Nº …» o «No se pudo abrir el cajón». Si después sale bien, la caja lo avisa. Si el cajón no abrió, lo podés abrir con `G` cuando llegue (T-PC1-19).
  - **Prueba de la impresora:** `pos-server prueba-impresora` imprime una hoja de prueba (encabezado, acentos, ñ, regla de columnas y corte). `pos-server prueba-impresora cajon` solo abre el cajón: pide el PIN del Dueño y queda registrado en la auditoría.
  - **Configuración:** la ruta de la impresora se elige con `POS_IMPRESORA` (por defecto `/dev/epson-pos`; `falso` para pruebas). El ancho del ticket (42 o 48 columnas) y el pin del cajón (2 o 5) están en `config/impresora.json`.
```

## Mensaje de commit propuesto
```text
T-PC1-17: impresora TM-T20II, cajón y reimpresión con P

Co-Authored-By: Claude Haiku 5.5 <noreply@anthropic.com>
```

Archivos para el commit (no incluir `backend/server`, `con`, `docs/propuestas/plan-respaldo-ia-agy.md` ni `testdata/starpos/VENTAS_*.csv`, que son ajenos a la tarea). Las propuestas 0005 a 0008 van en el mismo commit como borradores, sin tocar `docs/analisis-funcional.md`.

## Pasos [Persona]

**Lo hace el Dueño.** Ningún agente simula este paso.

### Qué necesitás
- La PC del local con la Epson TM-T20II conectada por USB, con papel, tapa cerrada y encendida.
- Un cajón conectado a la impresora (RJ11).
- Los datos reales del comercio (nombre, dirección y teléfono).
- Tiempo estimado: 40 minutos.

### Pasos
1. **Autotest.** Desde la carpeta del proyecto, corré las pruebas automáticas para confirmar que la PC está bien (no toca la impresora).
   ```bash
   cd ~/Projects/pos && make test && make lint
   ```
2. **Ver la impresora conectada.** Debe aparecer el ID `04b8:0e15` (Seiko Epson). Si aparece otro ID, anotalo.
   ```bash
   lsusb | grep -i 04b8
   ls -l /dev/usb/lp0 /dev/epson-pos 2>&1
   ```
   Si `/dev/epson-pos` no existe (la regla udev llega en T-PC1-26), usá `/dev/usb/lp0` en los pasos siguientes.
3. **Compilar el programa** (si no lo hiciste) y **prueba de la hoja**. Imprime el encabezado, `áéíóúüñÑ¿¡º$`, una regla de 48 columnas y el corte. No abre el cajón.
   ```bash
   cd ~/Projects/pos && make build
   POS_IMPRESORA=/dev/epson-pos dist/pos-server prueba-impresora
   ```
4. **Prueba del cajón.** Te pide el PIN del Dueño (no se ve al escribirlo; si todavía no lo configuraste, primero `dist/pos-server dueno-pin`). Con el PIN correcto abre el cajón con el pin 2 y queda anotado en la auditoría; con un PIN incorrecto no abre. Si no abre, cambiá `cajon_pin` a `5` en `/var/lib/pos/config/impresora.json` y repetí.
   ```bash
   POS_IMPRESORA=/dev/epson-pos dist/pos-server prueba-impresora cajon
   ```
5. **Datos reales del comercio.** Editá `/var/lib/pos/config/comercio.json` con los datos reales. Mantené la misma forma que `config/comercio.json` (sin campos de más). Si el archivo tiene un error, el programa no arranca y te dice cuál campo.
   ```bash
   sudo nano /var/lib/pos/config/comercio.json
   ```
   Este archivo no va al repositorio: no lo subas ni lo pegues en el chat.
6. **Ticket largo con acentos y `P`.** Arrancá el programa con la impresora real (sin `falso`). Abrí la caja con `F`, cargá un producto con descripción larga (unos 60 caracteres, con acentos y ñ), más un pesable, y cobrá en efectivo con `Enter` e imprimiendo (`P` en el cobro, o la opción de imprimir). Después apretá `P` en Escaneo para reimprimir.
   ```bash
   cd ~/Projects/pos && POS_IMPRESORA=/dev/epson-pos dist/pos-server
   ```
7. **Fallas de la impresora.** Repetí un cobro en efectivo en cada caso y anotá qué pasa con la venta y con el aviso de la caja:
   - **Tapa abierta:** abrila, cobrá, y cerrala después de unos segundos.
   - **Sin papel:** sacá el rollo, cobrá, y ponelo de nuevo.
   - **Apagada:** apagala, cobrá, y encendela después de unos segundos.

   La venta tiene que quedar cobrada en todos los casos. Si la impresora vuelve dentro de unos dos minutos, el ticket tiene que salir solo; si no, usá `P` después.

### Qué deberías ver
- Si sale bien: la hoja de prueba se lee bien, sin cortes a la derecha; con acentos y ñ correctos; el cajón abre con `cajon`; el ticket tiene los datos reales del comercio, el «REIMPRESIÓN» al apretar `P`, y no hay pulso en un cobro sin efectivo.
- Si la regla sale cortada: cambiá `columnas` a `42` en `/var/lib/pos/config/impresora.json`.
- Si no abre el cajón: cambiá `cajon_pin` a `5`.
- Si un acento sale como `?`: anotá cuál. Todas las letras de la línea `áéíóúüñÑ¿¡º$` tienen que salir bien.
- Si la caja avisa «No se imprimió el ticket Nº …» con la impresora encendida: anotá el mensaje completo y el número de ticket.

### Qué anotar y devolver
- Salida de `lsusb`, `prueba-impresora` y `prueba-impresora cajon` (con el pin que funcionó).
- Valores finales de `columnas` y `cajon_pin` usados.
- Una foto de la hoja de prueba y del ticket largo con `P`.
- Para cada falla (tapa, papel, apagada): qué pasó con la venta, qué avisó la caja y cuánto tardó el ticket en salir.
- ⚠️ No pegues tokens, contraseñas, certificados ni los datos reales del comercio en el chat ni en el repositorio.

### Resultado (lo completa el agente con lo que informa el Dueño)
- Fecha: pendiente
- Resultado: pendiente
- Decisión sobre `prueba-impresora cajon` (RN-21): pide PIN y audita (Dueño, 2026-12-06)

## Aprobación
- Dueño aprobó: pendiente · Commit: pendiente
- Desvíos de la tabla: pendiente
- Propuestas 0005 a 0008 en el maestro: pendiente (cada una aparte, con `POS_DOC_APROBADO=1`)
