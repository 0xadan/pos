# Prompts para corregir y mejorar con los informes

Un prompt por chat, en este orden. Cada uno se pega tal cual. Todos empiezan con el **bloque común**.

Antes de empezar conviene contestar las decisiones de la sección «Decisiones» del final: varios prompts dependen de ellas.

---

## Bloque común (va al principio de cada prompt)

```
Vamos a corregir hallazgos de la auditoría del 2026-12-26. Los informes están en docs/auditoria/
(INFORME_BACKEND.md, INFORME_FRONTEND.md, INFORME_UX.md; el detalle de cada agente, en
docs/auditoria/backend, frontend y ux).

Reglas de esta sesión:
- Trabajá solo los hallazgos que te nombro. Leé cada uno entero en su informe y en el entregable
  que cita antes de tocar nada.
- Primero comprobá que el hallazgo sigue siendo cierto en el código de hoy (el árbol cambió
  después de la auditoría y alguna cita archivo:línea puede haberse corrido). Si no lo podés
  reproducir, decímelo y no lo "arregles".
- Cada error se corrige con una prueba que falla antes y pasa después (flujo /pos:corregir).
- No amplíes el alcance ni rediseñes. Cambios chicos. Mouse y teclado, todo a la vista, sin
  plegables.
- No edites docs/analisis-funcional.md: si hace falta, proponé el cambio en docs/propuestas/.
- Un cambio que modifica una lámina aprobada del lienzo va como propuesta, no se programa.
- Nada de ARCA, Mercado Pago, Drive, Gemini ni impresora reales.
- Al terminar: make test-frontend o las pruebas de Go de los paquetes tocados, la e2e de las
  specs afectadas, CHANGELOG, y marcá cada hallazgo como «Corregido <fecha> <commit>» en una
  tabla nueva al final del informe correspondiente (sección «Seguimiento»).
- Si algo es una decisión mía y no está contestada, frená y preguntame.
```

---

## 1. Poner las pruebas al día (va primero: sin esto no se puede medir nada)

```
[bloque común]

Tarea: dejar las suites en verde SIN cambiar el comportamiento de la aplicación.
Leé la sección «Suites» de docs/auditoria/INFORME_BACKEND.md (B-003) y F-016 de INFORME_FRONTEND.md.

1. Las 27 pruebas de Go que quedaron viejas: actualizalas a lo que hoy decide cada ADR
   (0133 PIN una vez; 0132 tarjeta sin lote y llave controlar_lotes; 0135 fotos de internet;
   texto de la tecla J; columna vence_el; renglón de oferta del ticket). Por cada una decime
   qué esperaba, qué espera ahora y qué ADR lo respalda. Si alguna resulta ser un error real
   del código, NO toques la prueba: avisame.
   Cuidado con TestServidor_FuentesCodigos_SoloLoopback: es la guarda de salidas a internet;
   sumale Carrefour y Jumbo a conciencia.
2. La prueba sin explicar: backend/internal/shared/configuracion/aviso_retiro_test.go:150
   (TestAvisoRetiro_GuardarOtraLlaveNoLoPierde). Investigá si es un error real (la huella que
   devuelve el guardado no coincide con la de la lectura siguiente) y decime antes de tocar.
3. Las 3 de Vitest (FuentesCodigos.test.ts, FormProducto.test.ts:132).
4. La e2e: corré make test-e2e, clasificá las 66 fallas por causa (la mayoría espera una ventana
   de PIN que ya no aparece por ADR 0133) y actualizá las specs. Las que muestren un error real
   de la aplicación, listalas aparte sin arreglarlas.
5. make test-race de a un paquete (fiscal/servicio, pagos/servicio, pos/servicio,
   pos/adaptadores/http): en la auditoría llegaron al tope de 45 min corriendo juntos.
6. Sumá las pruebas que faltan: B-019 (tarjeta a mano con controlar_lotes apagado, que es lo
   que corre en el local) y B-020 (fotos de internet).

Al final: make test, make lint y make test-e2e en verde, y decime qué quedó sin commitear.
```

## 2. Precios en la ficha de producto (los dos más graves de uso)

```
[bloque común]

Hallazgos: U-124 y U-125 de INFORME_UX.md
(frontend/src/components/productos/BloquePrecioProducto.svelte).
- U-124: al tipear el costo, el margen se calcula con el primer dígito, queda absurdo y no deja
  guardar.
- U-125: cargar el costo cambia el precio de venta solo, sin preguntar, y el campo Margen no
  coincide con «Ganás … %».
Reproducilos primero en la aplicación (make dev) y con una prueba de Vitest. Tocan precios:
revisá con el revisor de dinero. Antes de programar U-125 decime qué opciones hay (no tocar el
precio si la persona no cambió margen; pedir confirmación; mostrar «precio sugerido») y esperá
mi respuesta.
```

## 3. Facturas y cobros recibidos

```
[bloque común]

Hallazgos:
- B-002 / F-002: Nota de Crédito parcial repetida si se pierde la respuesta y se reabre la
  ventana (la clave se crea al montar la ventana).
- B-004 / F-013: aviso «trabada hace más de 24 h» de una factura recién rechazada.
- B-007: «Facturar» a mano un cobro recibido no mira si la plata se devolvió.
- B-015: cobro recibido con factura pedida y trabada no aparece en Facturación pendiente.
- B-023 / F-014: factura_pedida que el backend no manda.
- F-007: «Todas las facturas salieron.» con ventas sin factura debajo.
- F-008: «Conectado con ARCA» sin haberlo probado.
- B-014: la prueba manual de ARCA que puede aprobar algo no probado.
Usá los revisores fiscal y de pagos. Idempotencia y máquina de estados del comprobante intactas.
```

## 4. Facturar a nombre del cliente en una venta chica (necesita mi decisión)

```
[bloque común]

Hallazgo: B-001 / F-001. Hoy, bajo el tope de RN-09, el DNI o CUIT que carga la caja se
descarta y la factura sale a Consumidor Final (ADR 0041 punto 14), pero el cobro muestra
«Cliente: CUIT…».
Decisión mía: [ESCRIBIR ACÁ: A) facturar a nombre siempre que se cargue el documento;
B) dejar la regla y que la pantalla no prometa nada; C) otra].
Si es A: redactá la propuesta al documento maestro y el ADR que reemplaza ese punto, y esperá
mi aprobación antes de programar. Si es B: corregí solo la pantalla.
```

## 5. Caja y cobro: lo que ve el cajero

```
[bloque común]

Hallazgos de INFORME_FRONTEND.md e INFORME_UX.md:
- F-004 y el resumen de la última venta (frontend/src/lib/ultimaVenta.ts): fiado anunciado
  como «cobrada»; cobro mixto que solo nombra el efectivo.
- F-003: la tecla C del cobro no hace nada.
- F-005: «Cobrar de nuevo» no repite el rubro confirmado ni el receptor.
- F-006: pedidos sin plazo (lib/api.ts): la caja queda trabada si la respuesta no vuelve.
  Sin reintentos a ciegas: al vencer el plazo se consulta el estado, no se repite el cobro.
- F-011: PinEnVentana con onEnter manda una lectura del lector como PIN
  (components/base/PinEnVentana.svelte:66-72; revisá los 7 usos de VentanaConPin).
- Del informe UX, sección 3.5 y 4.2: Esc que cancela una espera o descarta partes anotadas sin
  preguntar; dos «Falta» con importes distintos en el cobro mixto; «Sin conexión con el
  sistema.» que queda después de reconectar; retiro e ingreso que cierran sin confirmar nada.
Usá el revisor de caja. La e2e de caja tiene que pasar.
```

## 6. Backend: errores medios que quedan

```
[bloque común]

Hallazgos de INFORME_BACKEND.md: B-008 (reloj que retrocede y Cierre Z), B-009 (copia previa
a actualizar cifrada con la frase tipeada), B-010 (asistente suma compras anuladas), B-011,
B-012, B-013 (grupos de precio y ofertas), B-024 (elegir a qué cobro corresponde una
transferencia: solo el Dueño, ya decidido).
De a uno, cada uno con su prueba. B-008 y B-009: decime las opciones antes de programar.
```

## 7. Rendimiento

```
[bloque común]

Hallazgos: B-005 y B-006 (cobros recibidos: motivo uno por uno dentro del Cierre Z, y lectura
de todos los cobros sin facturar tras cada cobro), B-016, B-017, B-018.
Medí antes y después con el revisor de rendimiento, pensando en la PC del local (4 GB de RAM).
No cambies resultados: solo cómo se consulta. Migraciones nuevas solo hacia adelante.
```

## 8. Seguridad

```
[bloque común]

Hallazgos: B-021 (la actualización no comprueba quién hizo el paquete), B-022 (bloqueo del PIN
fijo de 5 minutos y sin aviso), y los bajos de la sección 7 de INFORME_BACKEND.md.
Android queda fuera. Para B-021 proponeme el esquema de firma antes de programar (es una
decisión técnica: va con ADR).
```

## 9. Experiencia de uso, por tandas (un chat por tanda)

```
[bloque común]

Tarea: la tanda [1 | 2 | 3 | 4 | 5] de la sección 6 de docs/auditoria/INFORME_UX.md
(«Lista completa: qué sacaría, qué juntaría, qué movería»).
- Leé antes docs/auditoria/CRITERIOS_UX.md y la sección 2 del informe («Lo que está bien y no
  hay que tocar»): nada de eso se rompe.
- Los ítems marcados ◆ cambian diseño aprobado: NO los programes; armame la propuesta con el
  antes y el después para que yo decida.
- Los marcados $ tocan precios o plata: con prueba y revisor de dinero.
- Por cada ítem: comprobá en la aplicación que el problema sigue, hacé el cambio más chico que
  lo resuelve, y sacá una captura de antes y después a 1920×1080 y 1366×768.
- No compares contra el lienzo salvo para ver si un ítem toca una lámina.
Empezá por mostrarme la lista de ítems de la tanda con lo que vas a hacer en cada uno, y esperá
mi OK.
```

Variante para los temas que cruzan toda la aplicación (un chat por tema): reemplazar la tarea por
«la sección 3.1 (avisos y carteles)», «3.2 (importes repetidos)», «3.3 (palabras con dos
sentidos)», «3.5 (teclado)», «3.6 (callejones sin salida)» o «3.7 (errores lejos del campo)».

## 10. Estructura del frontend (un chat por mejora)

```
[bloque común]

Tarea: la mejora F-1xx de la sección 5 de INFORME_FRONTEND.md. Orden recomendado: mensaje de
error único; validadores de la API en un módulo; borrar los exportados sin uso; que stores/ y
lib/ no importen de components/; una sola tabla de pantallas.
Es un cambio de estructura: el comportamiento no cambia. Antes de tocar, asegurate de que haya
pruebas que cubran lo que movés (si no hay, escribilas primero). Sin cambios visibles.
Al final: make test-frontend y la e2e de las specs afectadas.
```

## 11. Estructura del backend (un chat por mejora)

```
[bloque común]

Tarea: la mejora de la sección 6 de INFORME_BACKEND.md que te nombro: [prueba de cruces de
tablas entre módulos | contrato de campos del outbox | lista única de tareas de fondo | tabla
de casos común a los dos motores de cobro | PIN y clave_solicitud en shared].
Es un cambio de estructura: el comportamiento no cambia. Usá el arquitecto para el plan y
mostrámelo antes de programar. Al final: make test y make lint.
```

## 12. ARCA a producción (cuando lo anterior esté cerrado)

```
[bloque común]

Leé la sección 5 de INFORME_BACKEND.md («¿Se puede pasar a producción?»). Armame con
/pos:persona la guía paso a paso de los 10 pasos manuales, en orden, con qué tengo que ver en
pantalla en cada uno y qué hago si falla. No ejecutes nada contra ARCA: los pasos los hago yo.
```

---

## Decisiones que conviene contestar antes

Están completas en la sección 10 de `INFORME_BACKEND.md` (18), la 7 de `INFORME_FRONTEND.md` y la 7 de `INFORME_UX.md` (13). Las que traban prompts:

1. **Factura a nombre en una venta chica** (prompt 4).
2. **¿Un Cajero puede «Corregir y reenviar» una factura con el PIN del Dueño?** (prompt 3).
3. **Cargar el costo, ¿puede cambiar el precio de venta?** (prompt 2).
4. **El descuento del 10 % al ticket, ¿queda fijo en pesos o sigue al total?** (prompt 5 o 9).
5. **¿La cajera ve los avisos de ARCA y de retiro en medio de una venta?** (prompt 9, sección 3.1).
6. **«Seña» y «dar de baja»: qué palabra queda para cada cosa** (prompt 9, sección 3.3).
7. **Reloj que retrocede: ¿el Cierre Z avisa o frena?** (prompt 6).
8. **Firma de las actualizaciones** (prompt 8).
