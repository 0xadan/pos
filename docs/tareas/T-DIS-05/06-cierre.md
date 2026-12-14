# Cierre — T-DIS-05 Fidelidad al lienzo: caja y cobro

Base: commit `709935c`. Última corrida de F4 con las correcciones del comparador: Vitest 3254, `make lint` y e2e 310, todo en verde. La verificación de cierre está en `docs/tareas/T-DIS-05/05-verificacion.md` (lo escribe otro agente).

## Qué se hizo
- **Tanda 0:** endpoint `POST /api/caja/ticket/items/{id}/sumar` (decisión 3) para el botón **+**; solo productos y packs, con sus pruebas de dominio, servicio, HTTP y Vitest.
- **Tanda 1:** ayudas comunes para las specs del cobro (`e2e/ayudas.ts`); 31 specs las usan.
- **Tanda 2, ticket:** llenado de arriba hacia abajo (decisión 5), ✕ y **+** solo en la línea elegida, «3×» solo si la cantidad es mayor que 1, detalle de línea solo cuando aporta, último en amarillo sin etiqueta, pesables como fila normal con el detalle de kg (decisión 11).
- **Tanda 3, caja:** cabecera, campo Código, búsqueda, avisos, vuelto, código inexistente, menús y «Teclas» como el lienzo.
- **Tanda 4, cobro en efectivo y cobro de cuenta:** abre con Efectivo elegido y foco en «Recibido»; teclado numérico en pantalla con montos con formato; marco común del cobro (velo, título y alturas).
- **Tanda 4b, teclado (decisión 13):** los dígitos siempre escriben el monto; el medio se cambia con ↑/↓, tocándolo o con `Alt+1`…`Alt+5`. Ayuda `H` actualizada.
- **Fiado:** cifras de lo que debe, esta compra y lo que va a deber; «Sin tope» y aviso de límite con PIN; «Cambiar» el cliente.
- **Medios (tanda 5) y mixto (tanda 6):** transferencia, QR, tarjeta y esperas dibujadas dentro del cobro, con cuenta regresiva en línea gris y «Revisar ahora» secundario; mixto con «Ya pagado» y «Falta», menú flotante para sumar otro medio y un tramo por vez.
- **Correcciones de revisión:** `Esc` en el buscador de clientes del cobro de cuenta cierra solo el buscador; dos mutaciones sobrevivientes de `/sumar` cubiertas.
- **Comparador (D1–D16):** 29 pantallas comparadas lado a lado con el lienzo; corregidas las diferencias de márgenes, teclas, medios, menú del mixto y rótulos (capturas en `pos-rediseno/t-dis-05/final2/`).

## Desvíos aceptados respecto del lienzo
- **✕ de quitar y «Crear producto» en 44 px** (el lienzo los dibuja más chicos): se dejan por el criterio táctil del ADR 0028.
- **Sin «Sin internet»:** el aviso de la caja sigue diciendo «Sin conexión con el sistema» (decisión 4; va a ideas).
- **Paneles previos al envío** (QR, transferencia, Point antes de mandar la orden): el botón verde dice «Cobrar con QR $X», «Esperar transferencia $X» o «Cobrar con Point $X», porque el lienzo no dibuja ese paso. El texto no promete nada falso.
- **Menú del mixto:** cuando se abre tapa en parte el vuelto (el lienzo no dibuja ese estado).
- **Tarjeta del vuelto:** 148 px contra 146 px del lienzo (diferencia de métrica de la fuente).
- **Bitácoras:** «+ Pagar una parte con otro medio» pasa al pie en mixto (no entra junto a la lista de medios); «Otros medios» en mixto (el lienzo solo dibuja el mixto secuencial); nota «(Sin cliente asignado)» en fiado (ADR 0028); «Cuotas» y «Marca» sin las flechas nativas del campo; en un `<select>` con foco, las flechas siguen siendo del select.

## Qué quedó fuera
- **Pesables:** como el lienzo (fila normal con el detalle de kg), confirmado por el Dueño en la decisión 11; deja sin efecto la decisión 2 de T-DIS-02.
- **Pasa a `docs/ideas.md`** (2026-12-14):
  - «Sin internet» en caja y cobro (necesita backend).
  - Reasignar `Alt+1…5` del cobro desde `config/atajos.json` (el archivo no admite esas teclas). Ver propuesta 0037.
  - Revisor de dinero (menores): pack con dos códigos de igual cantidad; pegado ambiguo «1,250.50»; **+** con «Agrupar líneas» apagado crea línea nueva.
  - Botón **−** en la línea elegida (el lienzo lo dibuja junto al **+**; el Dueño pidió solo el **+**).
- **Propuesta 0037** (`docs/propuestas/0037-cobro-digitos-monto-alt-medios.md`): la sección 5 del documento maestro dice que `1`…`5` eligen el medio en el modal. Lo implementado (decisión 13) lo cambia. No se edita el maestro sin aprobación.

## Entrada de CHANGELOG
```markdown
- T-DIS-05: caja y cobro como el diseño «Mostrador» (ticket de arriba hacia abajo, ✕ y + solo en la línea elegida, cobro con teclado numérico, medios con Alt+1…5, esperas nuevas y Esc en el buscador del cobro de cuenta).
```

La entrada completa, en rioplatense y para el Dueño, está en `CHANGELOG.md`, sección «Sin publicar», bajo «Cambiado».

## Mensaje de commit propuesto
```text
T-DIS-05: fidelidad al lienzo en caja y cobro
```

## Pasos [Persona]
- Revisar las capturas lado a lado en `pos-rediseno/t-dis-05/final2/` (22 pantallas: caja, cobro, paneles previos, mixto con menú, esperas, transferencia, Point y rechazo).
- Aprobar la propuesta 0037 (teclado del cobro en el documento maestro).

## Aprobación
- Dueño aprobó: sí (2026-12-14), junto con la propuesta 0037 (maestro v3.9). El desvío de `config/atajos.json` queda cubierto por la propuesta y por `docs/ideas.md`. Commit: el de cierre «T-DIS-05: fidelidad al lienzo en caja y cobro».
