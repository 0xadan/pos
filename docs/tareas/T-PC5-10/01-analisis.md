# Análisis — T-PC5-10 Asistente IA: consultas

## Tarea (del plan)
> Asistente en lenguaje natural con funciones de lectura de un catálogo cerrado (RF-82, RN-24). Después de T-PC5-06; depende de T-PC4-02 (roles). *Acepta:* CP-52, CP-53, CP-55 a CP-57 y el escenario `@PC-5` de HU-23 (hay dos `@PC-5`: «Consulta de más vendidos» y «No cambia precios»).

Marcas: ninguna. Modo backend (§12.2): toda la tarea es backend; la pantalla «Asistente» (sección 11) va a `FRONTEND-PENDIENTE.md`.

## En alcance
| ID | Qué pide | Parte de esta tarea |
| :--- | :--- | :--- |
| RF-82 | Consultas en lenguaje natural con funciones de lectura; muestra los datos usados; procesa en el backend | total en backend (API); celular = T-AND1-03 |
| RN-24 | Solo Dueño; solo catálogo; nunca cambia nada; pedido y función registrados sin borrado; sin secretos ni datos de clientes al proveedor; topes de pasos/tiempo/pedidos por día; lo leído es dato; sin internet/clave avisa | total salvo «borradores» y «boletas» (T-PC6-09) |
| RN-21 | Auditoría: el asistente no ejecuta acciones sensibles; sí queda registro propio | solo registro |
| RNF-06 | LLM bajo demanda, con cupo diario | cupo diario |
| 7.2 | Tablas de solo agregado `ASISTENTE_CONVERSACION`, `_MENSAJE`, `_PASO` (`_ADJUNTO` es de T-PC6-09) | migración nueva (número con `reservar.py`) |
| 10.5 | `asistente_enabled: false` en `features.json` (hoy no existe; `ia_module_enabled` sí) | agregar |

### Escenarios `@PC-5` (HU-23)
- «Consulta de más vendidos»: respuesta igual al ranking de 7 días + pedido registrado con la función.
- «El asistente no cambia precios»: «subí 10% el aceite» → responde que no puede; ningún precio cambia.
- `@PC-6` (boleta) y `@AND-1` (celular): fuera.

### CP del *Acepta*
- CP-52 con adaptador falso: coincide con el ranking y queda `ASISTENTE_PASO`. CP-53: función fuera de catálogo rechazada, registrada, nada cambia. CP-55: sin internet avisa y una venta en efectivo se cobra igual. CP-56: Cajero o dispositivo no autorizado → 403 y cero llamadas al proveedor. CP-57: corte a los 6 pasos con aviso. (CP-54 es T-PC6-09.)

### Reglas de CLAUDE.md que aplican
- Centavos int64 / milésimas / pb: los números salen de funciones, no del modelo (10.2); el modelo no calcula importes.
- Hexagonal: `compras_ia` no importa adaptadores; la caja no importa la IA (prueba de S7 existente); puertos `Conversador` y `Herramienta` con adaptador real (Gemini, `net/http`, `x-goog-api-key`) y falso (`POS_LLM=falso`; pruebas nunca Gemini real).
- Tablas de registro solo agregado. Offline: sin red/clave el asistente avisa, la caja sigue.
- Secretos y logs: nunca la clave ni el contenido sensible en logs. Permisos: ruta nueva clasificada en `shared/permisos` (ADR 0052, hay prueba que obliga); Cajero 403.
- Red: Gemini ya figura en CLAUDE.md solo para «Quitar fondo»; hay que ampliarlo (ADR nuevo + CLAUDE.md).

## Catálogo de herramientas de LECTURA (fase 1)
Reusar servicios existentes, leer del pool de lectura, con tope de filas, fechas validadas y recorte.
| Herramienta | Base existente | Entra |
| :--- | :--- | :--- |
| `ventas_resumen` | `GET /api/informes/ventas` (RF-64, por día/medio/producto/rubro) | sí |
| `productos_mas_vendidos`, `rentabilidad` | T-PC5-06 (`/api/informes/rentabilidad`, `mapa-productos`, ADR 0055) | sí; costos solo porque el Dueño las usa |
| `buscar_producto` | `catalogo` `BuscarProductos` (RF-01) | sí (sin costo si se decide, ver P4) |
| `historial_precio_costo` | `GET /api/productos/{id}/historial` | sí |
| `compras_resumen` | `GET /api/compras` | sí |
| `comparar_costos` | solo historial de compras (T-PC6-01 no existe) | sí, solo con compras reales (hay base); sin listas de corredores |
| `cobros_recibidos` | `GET /api/cobros-recibidos` | sí, **sin pagador** |
| `etiquetas_pendientes` | `GET /api/etiquetas` | sí |
| `ofertas_vigentes` | `GET /api/ofertas` | sí |
| `caja_turno_actual` | `contabilidad` | sí, **sin efectivo esperado** (arqueo ciego) |
| `reposicion_sugerida` | depende de T-PC6-02 (no existe) | **no** → T-PC6-09 |

## Datos que NO pueden salir (ni al modelo ni a la respuesta)
Clientes (nombre, DNI/CUIT, domicilio, teléfono), fiado y cuenta corriente, pagador de cobros recibidos, auditoría, tokens/certificados/claves/PIN/cookies, efectivo esperado y diferencia del arqueo ciego, receptor de comprobantes, secretos de cuentas de cobro. Nombres de producto/boletas se tratan como datos, nunca como instrucciones (delimitados en el prompt).

## Fuera de alcance
- Borradores, `encolar_etiquetas`, `proponer_oferta`, carteles, `cargar_boleta`, `ASISTENTE_ADJUNTO`, columnas `origen`/`asistente_paso_id`, CP-54 → T-PC6-09.
- `reposicion_sugerida` → T-PC6-02/T-PC6-09; listas de corredores en `comparar_costos` → T-PC6-01.
- Acceso desde celular/Tailscale → T-AND1-03; pantalla «Asistente» (diferida; también ignorar el lector con sonido en el modal, RN-15) → FRONTEND-PENDIENTE.

## Dependencias
- Previas: T-PC4-02 (Dueño por dispositivo, `shared/permisos`), T-PC5-06, `compras_ia` (clave cifrada, `POS_LLM`, `config/ia.json`), WS por dispositivo (ADR 0010) para progreso.
- Deja: puertos `Conversador`/`Herramienta` y tablas para T-PC6-09 y T-AND1-03.
- ADR a escribir (propuesta 0022): ubicación/puertos/límites/tablas; Gemini function calling (modelo y costo).

## Huecos y preguntas
| # | Pregunta | Opciones | Recomendación | ¿Bloquea? |
| :--- | :--- | :--- | :--- | :--- |
| 1 | Topes numéricos: cupo diario de pedidos (no definido); 6 pasos y 90 s sí | a) 30/día b) 50/día c) configurable en `ia.json` | c) con 30 por defecto | no |
| 2 | `config/ia.json` apunta a `/v1beta/interactions` (usado en categorización y fondo); ¿function calling por ahí o `generateContent`? | a) Interactions b) generateContent | verificar en F1 contra la API; si hay duda, a) para no sumar endpoint | no |
| 3 | «Solo el Dueño»: ¿basta operador Dueño verificado en el dispositivo (ADR 0052 §2) o pide PIN por pedido? | a) Dueño verificado b) PIN cada vez | a) | no |
| 4 | ¿Costos y márgenes pueden ir al proveedor de IA? RN-24 solo veda secretos y datos de clientes | a) sí (Dueño) b) no | a), con registro; confirmar | no |
| 5 | `asistente_enabled` y `ia_module_enabled`: ¿cuál manda? Sin clave = «avisa» | a) ambas deben estar activas | a) | no |
| 6 | Retención: «nunca se borran» vs privacidad; texto del pedido se guarda completo | a) guardar texto y resultados recortados b) solo hash | a) | no |
| 7 | Rutas y respuesta: `/api/asistente/{estado,conversaciones,mensajes,cancelar,historial}`; ¿respuesta síncrona o 202 + WS? | a) 202+WS b) síncrona | b) para backend; WS opcional | no |
| 8 | «Muestra los datos usados» en la API | a) devolver pasos con argumentos y resultado recortado | a) | no |

## Riesgos
- Inyección por nombres de producto: validar siempre en el backend y mantener catálogo sin escritura (probar con nombre hostil).
- Un solo pedido a la vez + pool de lectura para no frenar la caja (RNF de caja).
- Que el modelo invente cifras: la respuesta final debe citar los datos del paso; probar con falso.
- Una fuga por serialización: las herramientas devuelven DTO propios con lista blanca, no las estructuras de dominio.
