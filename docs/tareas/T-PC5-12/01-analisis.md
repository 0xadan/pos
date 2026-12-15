# Análisis — T-PC5-12 Combos sugeridos y resultado de ofertas

## Tarea (del plan)
> Combos sugeridos desde las ventas (RF-85 a) y resultado real de cada oferta al terminar su vigencia (RF-85 b). Depende de T-PC5-06 (rentabilidad real o estimada). *Acepta*: escenario «Combo sugerido desde las ventas» de HU-11 (@PC-5).

Marcas: ninguna. Modo backend: hay parte de backend; la pantalla («Combos sugeridos», panel de resultado) queda diferida.

## En alcance — Backend
| ID | Qué pide | Parte de esta tarea |
| :--- | :--- | :--- |
| RF-85 a | Analizar ventas de 90 días y listar pares/grupos que se compran juntos (tickets, frecuencia relativa) con el descuento máximo seguro (RN-25); aceptar = oferta en BORRADOR | total (la IA para título/orden es opcional, ver huecos) |
| RF-85 b (resultado) | Al terminar la vigencia: avisos mostrados y aceptados, ventas asociadas y margen | total. El simulador de RF-85 b ya lo hizo T-PC5-01 (ADR 0054 punto 16) |
| RN-25 | Piso y descuento máximo seguro, truncado, en dominio | se reutiliza `ofertas/dominio` (`Evaluar`, `CostoUnitario`) |
| RN-17 | Costo real o estimado, marcado | el combo y el margen del resultado indican real/estimado |
| RN-18 / RN-08 | Ofertas con `oferta_id` y AJUSTE | el resultado lee `item_venta.oferta_id` |
| RN-21 | `OFERTA_BAJO_PISO` | el borrador nace sin forzar; activar ya pide PIN si está bajo el piso (existente) |
| HU-11 | Escenario «Combo sugerido desde las ventas»: 120 tickets hamburguesa+pan, 35 con cheddar → «Hamburguesa + pan → cheddar», aceptar = borrador que no se aplica en caja hasta activar | backend: API de sugerencias + `POST` aceptar |

### Escenarios @PC-5 de la etapa
- HU-11 «Combo sugerido desde las ventas»: test de servicio con ventas sembradas (120/35) y borrador `origen=SUGERIDA`, sin efecto en caja.

### CP relacionados
- CP-58 descuento máximo seguro (≥ piso, +1 centavo no cumple) también sobre la sugerencia. CP-59/60/61 ya cubiertos por T-PC5-01; CP-61: sugerencias y resultado no afectan la caja (offline, sin IA).

### Reglas de CLAUDE.md que aplican
Centavos int64 / pb / milésimas (nada de float para importes ni para el piso; frecuencia relativa en pb); dominio sin adaptadores (el análisis en `ofertas`, lectura de ventas por puerto como el resto; `pos` no importa `ofertas` y viceversa); tablas de registro solo de agregado; offline primero (todo local, sin red); IA solo texto, nunca números (`POS_LLM=falso` en pruebas); mensajes en español rioplatense; Interfaz (ADR 0028): API que cubra toda acción de la pantalla futura; CHANGELOG, `FRONTEND-PENDIENTE.md` y nueva tanda de números de migración/ADR con `reservar.py`.

## Reutiliza
- `ofertas/dominio` (`Evaluar`, piso, costo estimado), `Servicio.Crear` (borrador, `origen=SUGERIDA` ya permitido en CHECK), `Simular`, `Alertas`.
- `oferta_aviso` (mostrado/aceptado, UNIQUE venta+oferta) e `item_venta.oferta_id` con índice parcial: base del resultado.
- T-PC5-06: `Rentabilidad` / ranking (ganancia real vs estimada, comisión prorrateada) para el margen de las ventas asociadas; `pos/servicio/rentabilidad.go` ya tiene filtros por fechas.

## Fuera de alcance
- Pantalla «Combos sugeridos» y panel de resultado → diferido (FRONTEND-PENDIENTE).
- Imagen/texto/WhatsApp, candidatos por baja rotación o vencimiento → T-PC5-04/05 y T-PC6-09 (borradores de IA).
- Simulador al editar la oferta (hecho en T-PC5-01); recálculo de ofertas ya vendidas; cambios a la caja.

## Dependencias
- Usa T-PC5-01 (ofertas, avisos, migración 0039) y T-PC5-06 (rentabilidad), ya integradas. Estado.md lista tareas previas de PC-4 sin tildar: verificar que no bloqueen.
- Deja preparado: borradores para T-PC6-09 y el asistente (T-PC5-10).

## Huecos y preguntas
| # | Pregunta | Opciones | Recomendación | ¿Bloquea? |
| :--- | :--- | :--- | :--- | :--- |
| 1 | Tamaño de grupos | a) pares + terna «A+B → C» b) hasta N | a) pares y ternas (el ejemplo del doc es terna con complemento C) | no |
| 2 | Umbrales para listar (mín. tickets, frecuencia) | a) fijos en `config/` b) sin umbral | a) `config/combos.json` leído al arrancar (inválido corta, como rentabilidad ADR 0055); mín. 5 tickets, top 20 | no |
| 3 | Qué producto es el complemento | a) el menos frecuente del grupo b) el de mayor margen | a) menos frecuente (en el ejemplo, cheddar); disparadores el resto | no |
| 4 | Productos excluidos | a) genéricos, SENA/ENVASE, pesables (ADR 0054 p.12), sin precio b) todos | a) excluirlos | no |
| 5 | Tipo de oferta al aceptar y vigencia | a) CRUZADA (descuento en $ = máximo seguro) con vigencia por defecto N días b) COMBO | a) CRUZADA; vigencia 30 días editable en borrador | no |
| 6 | Descuento = 0 (sin margen) | a) listar marcado «sin margen» b) ocultar | a) ocultar de aceptación, mostrar con descuento 0 | no |
| 7 | Rol de la IA | a) solo título/orden, opcional b) nada | b) en esta tarea plantilla de título fija; la IA llega en T-PC6-09 | no |
| 8 | «Margen» del resultado y «ventas asociadas» | a) líneas con `oferta_id` de ventas CONFIRMADAS menos devoluciones, margen neto de T-PC5-06 con real/estimada b) solo bruto | a) | no |
| 9 | Cuándo se calcula el resultado | a) derivado al leer (FINALIZADA o vigencia vencida) b) tabla | a) derivado, sin escritura (como `alertas`); también parcial para ACTIVA | no |
| 10 | Cacheo de sugerencias | a) calcular al pedir b) tabla | a) al pedir; sin tabla; aceptar = `Crear` con origen SUGERIDA y evita duplicar si ya hay oferta con el mismo conjunto | no |

## Riesgos
- Medio-bajo. Consulta pesada sobre 90 días en HDD/CPU de entrada: una sola consulta agregada, solo bajo demanda, nunca en la caja.
- Duplicar lógica de costo/piso en vez de reutilizar el dominio; límite entre módulos `ofertas` y `pos` (puerto de lectura de ventas).
- Que la aceptación active por error: debe nacer BORRADOR (RN-21 sigue en la activación).
