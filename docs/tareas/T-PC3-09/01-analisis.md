# Análisis — T-PC3-09 Tope anual, proyección y recategorización

## Tarea (del plan)
> Ventana de 12 meses, alertas 80/95%, CUIT sugerido, proyección, recordatorio en enero y julio (RF-11, RF-70, RN-02). Acepta: CP-09 y escenarios de HU-21.

Marcas: ninguna (T-PC2-08 está `cerrada salvo [Persona]`, no bloquea). Riesgo previsto: alto (fiscal).
Contexto del Dueño (AUTONOMO.md): restar NC con CAE; tope anual con vigencia (RF-09 parcial, arrastre de T-PC3-01); los rubros no se cargan (10.6 #4) y los CUIT se alternan solo por el tope.

## En alcance
| ID | Qué pide (resumen) | Parte de esta tarea |
| :--- | :--- | :--- |
| RF-09 | CUIT: tope anual con vigencia (el resto lo hizo T-PC3-01) | solo "tope anual con vigencia" (tabla `TOPE_MONOTRIBUTO`: categoría + fecha) |
| RF-11 | Facturado por CUIT en ventana móvil de 12 meses; alerta 80% y 95%; sugerir el CUIT con más margen; la pantalla aclara que mide lo facturado, no los ingresos brutos de ARCA | total |
| RF-70 | Proyección "a este ritmo llega al tope en N meses"; recordatorio al inicio de enero y julio (vence 5/2 y 5/8) con el facturado de 12 meses | total |
| RN-02 | Facturado = Facturas − NC de 12 meses; 80% amarilla, 95% roja; topes con fecha de vigencia; sugiere, nunca cambia de CUIT solo | total |
| RN-16 | El CUIT sugerido = el de más margen; hoy es "la primera cuenta apta en el orden actual" (T-PC3-05 hueco 11; T-PC3-04 punto 3) | solo reemplazar ese criterio por el margen |
| RN-01 / ADR 0040 | La `C` (efectivo/fiado) usa el CUIT sugerido, modificable | usa el nuevo sugerido |
| CU-02 paso 5 | "Recalcula el % de tope" al emitir | el cálculo se hace al consultar (derivado), no hay cache a mantener |

### Escenarios de la etapa en curso
- `@PC-3` HU-21 "Recordatorio de recategorización" — 1/7 al abrir la caja: aviso "Recategorización hasta el 5 de agosto" con el facturado de 12 meses de cada CUIT.
- `@PC-3` HU-21 "Proyección de tope" — CUIT al 60% facturando 8% del tope por mes: la pantalla Fiscal dice "A este ritmo llega al tope en 5 meses".
- HU-08 y CU-02: citan RF-11 pero sus escenarios son de T-PC3-04/05 (ya cerrados); solo se vuelve a correr que sigan en verde.

### Casos de prueba del criterio *Acepta*
- CP-09 — CUIT al 79% en 12 meses → alerta amarilla (el escenario del maestro dice 79% con el umbral en 80%: ver hueco 3); no cambia de CUIT solo; sugiere otro.

### Reglas de CLAUDE.md que aplican
- Dinero en centavos `int64`; porcentajes en puntos básicos (nada de float); redondeo solo en `shared/dinero`. La proyección "N meses" también sin float.
- Fechas en UTC guardadas; ventana de 12 meses y "enero/julio" en America/Argentina/Buenos_Aires.
- Offline primero: todo se calcula con datos locales, sin consultar ARCA.
- Toda función por API (la PWA la reutiliza); no depender de atajos: botón gráfico (ADR 0028).
- Auditoría RN-21 si se edita el tope (hueco 7). Una factura por pago digital y CUIT de la cuenta (RN-16): el sugerido solo preselecciona.
- Tablas de registro de solo agregado: comprobantes no se editan; el acumulado es una consulta.
- Teclado RN-15 / ayuda `H`: si se agrega atajo, entra en `config/atajos.json` y la ayuda.

## Fuera de alcance (y quién lo hace)
- Cargar `CUIT_RUBRO` y preselección por rubro → no se hace (10.6 #4); sin filas = factura todo.
- Resumen diario con % de tope por CUIT (RF-58) → PC-4; tablero celular (RF-79) → AND-3.
- Avance del tope dentro de la conciliación y exportación (RF-89, RF-48) → T-PC5-08 (reutiliza el cálculo de esta tarea).
- Facturar cobros recibidos (RN-23, "las alertas de tope cuentan estas facturas") → T-PC3-11; el cálculo ya las cuenta por ser comprobantes.
- NC de `Alt+W` (sin NC) → "Para revisar" de T-PC3-07; recategorización real de ARCA (ingresos brutos totales) → no se calcula.
- Cambio automático de CUIT → prohibido por RN-02.
- Contingencia/estados → T-PC3-08 (ya mergeada).

## Dependencias
- Usa: `cuit_monotributo.categoria` (0013/0018, texto libre sin tabla de topes); `comprobante_fiscal` (tipo 11 y 13, `monto_centavos`, `fecha_cbte`, `estado`, `cbte_asociado_id`; 0019/0024/0026); aptitud de cuenta/CUIT (`pos/servicio/aptitud_cobro.go`, T-PC3-05); `C` y selector de CUIT (T-PC3-04); NC con CAE (T-PC3-07).
- No existe tabla `TOPE_MONOTRIBUTO` ni consulta de acumulado (verificado en `backend/migrations/`): las crea esta tarea (migración nueva ≥ 0029).
- Deja preparado para: T-PC3-10 (CUIT sugerido en el flujo de 100 comprobantes), T-PC3-11, PC-4 (RF-58), T-PC5-08.

## Huecos y preguntas
| # | Pregunta | Opciones | Recomendación | ¿Bloquea? |
| :--- | :--- | :--- | :--- | :--- |
| 1 | Qué suma el facturado: ¿qué estados cuentan y con qué fecha? | a) Facturas/NC con CAE (`FacturadaCAE`, `ConNCParcial`, `AnuladaConNC`; NC solo con CAE) por `fecha_cbte`; b) también `PendienteCAE`; c) por fecha de creación | a (el maestro dice "con CAE" y T-PC3-07 dice que solo NC con CAE descuentan). Una factura `AnuladaConNC` suma su monto y la NC lo resta | sí |
| 2 | Valores de los topes por categoría: ¿vienen precargados o los carga el Dueño? El maestro no da montos | a) tabla vacía y pantalla para cargar categoría + monto + vigencia (RF-09); b) semilla con los topes actuales de ARCA | a, sin inventar montos; sin tope cargado no hay %, se muestra "Falta cargar el tope" y no se sugiere | sí |
| 3 | CP-09 dice 79% y "alerta amarilla", pero RN-02 pone la amarilla en 80%: contradicción | a) amarilla desde 80%, y 79% sin alerta; b) el CP usa 79% por error de tipeo | a (la RN manda; propongo corregir el CP al 80% como propuesta, sin editar el maestro). Roja desde 95% (≥) | no |
| 4 | "Sugerir el CUIT con más margen": ¿margen absoluto o relativo? ¿Qué CUIT se descartan (sin cert/PV, certificado vencido, tope pasado)? | a) tope − facturado en centavos, solo entre CUIT con certificado y PV; b) % libre | a; si un CUIT está al 100% o más no se sugiere; empate → menor CUIT. Las dos alertas no frenan la venta | sí |
| 5 | "Se alternan solo por el tope": ¿desde qué punto se pasa al otro CUIT? | a) siempre el de más margen (se alterna solo); b) usar uno hasta el 80% y recién ahí pasar al otro | b encaja con el 10.6 #4 ("se usa hasta acercarse al tope"), pero RF-11 dice "más margen". Elijo a, y el modal avisa en 80/95% | sí |
| 6 | Recordatorio: ¿cuándo aparece y cuándo se descarta? | a) al abrir la caja el 1/1 y el 1/7 y hasta el 5/2 y 5/8, una vez por turno con botón "Entendido"; b) todos los días del período | a para el "1 de julio" del escenario, y repetirlo hasta la fecha límite hasta que lo cierren; no bloquea la apertura | no |
| 7 | Proyección: ¿qué es "ritmo promedio" y qué pasa sin historia? | a) facturado de 12 meses ÷ meses con actividad, o ÷ 12; b) últimos 3 meses | a: ÷ 12 si el CUIT tiene 12 meses de historia (si empezó antes, ÷ meses desde el primer comprobante); sin comprobantes, "sin datos"; ya superado = "ya llegó al tope". Meses = techo entero | sí |
| 8 | ¿Quién edita el tope y se audita? | a) Dueño con PIN y auditoría nueva (`TOPE_EDITADO`, suma a RN-21: requiere propuesta); b) sin PIN | a, con propuesta en `docs/propuestas/`; sin editar el maestro | no |
| 9 | Dónde se ve: el maestro habla de "pantalla Fiscal" (Configuración → CUITs hoy) | a) panel de tope en `Configuracion/Cuits` más aviso en caja; b) vista nueva | a, sin vista nueva | no |
| 10 | Aviso 80/95 en caja: ¿cuándo y a quién? | a) en el modal de cobro y al abrir la caja; b) solo en la pantalla Fiscal | a (CP-09 "sugiere otro"); sin PIN | no |
| 11 | Si cambia la categoría o llega un tope nuevo a mitad de ventana, ¿qué tope se usa? | a) el vigente hoy para toda la ventana; b) por mes | a (el maestro dice "se busca por categoría y fecha") | no |
| 12 | ¿Ventana móvil en días o en meses calendario? | a) desde el mismo día hace 12 meses; b) mes cerrado + actual | a (fecha de hoy menos 12 meses, hora Argentina) | no |

## Riesgos
- Contar mal NC o estados cambia qué CUIT se sugiere: pruebas de tabla con NC parcial/total, `PendienteCAE` y comprobantes de otro CUIT.
- Una NC emitida fuera de la ventana de la factura original: la NC resta cuando se emite (`fecha_cbte` de la NC), no cuando se facturó. A confirmar.
- Cobros de cuenta (`Alt+W`) facturados sin NC al devolverse: el acumulado queda alto (arrastre de T-PC3-07).
- Sin tope cargado el sugerido vuelve al orden actual; no puede romper el cobro.
