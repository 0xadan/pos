# Análisis — T-PC4-07 Antigüedad del fiado y saldo vencido

## Tarea (del plan)
> Plazo de pago general y por cliente, tramos 0–30 / 31–60 / +60 días, lista de deudores por antigüedad y aviso al asignar con `W` (RF-86). *Acepta:* CP-62, CP-63 y escenarios `@PC-4` de HU-07.

Marcas: ninguna ([Persona]/[Bloquea] no hay). Modo backend: tiene parte de backend grande; la pantalla queda diferida.

## En alcance
| ID | Qué pide (resumen) | Parte de esta tarea |
| :--- | :--- | :--- |
| RF-86 | Plazo (`fiado_plazo_dias` o `CLIENTE.plazo_dias`), 3 tramos, saldo vencido FIFO, lista ordenada por deuda más vieja, aviso en `W`, recordatorio `wa.me` con vencido, offline | total (cálculo, datos y API; lo visible, diferido) |
| RF-71 | Límite, aviso con `W`, lista de deudores con `wa.me` | solo la antigüedad/vencido sobre lo existente |
| RF-21 | Saldo = suma de movimientos | tramos suman exactamente el saldo |
| RF-44 | `wa.me` con texto prearmado, nunca envío solo (S9) | solo el dato «monto vencido» para el texto |
| RN-01 | FIFO por `fecha_hora, id`; ajuste de devolución va primero a su propio cargo | solo el orden de descuento |
| RN-21 | Fiado sobre límite pide PIN y audita; cambio de configuración con PIN | no se agrega acción nueva salvo lo de hueco 3 |
| 10.5 | `fiado_plazo_dias` entero 1–365, por defecto 30 | total |
| 7.2 | `CLIENTE.plazo_dias` (NULL = general) | total (migración + alta/edición) |

Reglas de RF-86: cargos = CARGO, SALDO_INICIAL, AJUSTE>0; créditos = PAGO y AJUSTE<0, se suman y descuentan del cargo más viejo (`fecha_hora`, `id`); antigüedad = días de calendario de Buenos Aires hasta hoy; vencido si antigüedad > plazo (el día del plazo no vence); saldo ≤ 0 = nada vencido; SALDO_INICIAL cuenta desde su fecha de carga.

### Escenarios de la etapa en curso
- `@PC-4` HU-07 «Lista de deudores con saldo vencido»: API de deudores devuelve saldo $6.000 = 3.000 (0–30) + 3.000 (31–60), vencido 3.000, orden por deuda más vieja y dato para el texto `wa.me`. Backend: sí. «Marcado Vencido» y el enlace: pantalla diferida.
- `@PC-4` HU-07 «Aviso de saldo vencido al asignar con W»: el cliente (ficha/consulta de `W`) trae el monto vencido; cobrar fiado dentro del límite no pide PIN. Backend: sí (dato y no-PIN). El aviso «Tiene $3.000 vencidos»: pantalla diferida.
- Los `@PC-1` de HU-07 (venta a cuenta, fiado sobre límite) ya están; no se rompen.

### Casos de prueba del criterio *Acepta*
- CP-62 — plazo 30; cargos 10.000 (70 d), 5.000 (40 d), 3.000 (5 d), pago 12.000 → 3.000 + 3.000 + 0, vencido 3.000; 30 días exactos no vence y 31 sí; `plazo_dias`=60 → vencido 0; saldo a favor → 0.
- CP-63 — vencido 3.000, límite 20.000, saldo 6.000: aviso sin bloquear; fiado de 2.000 sin PIN, de 15.000 con PIN; `wa.me` menciona 3.000 vencidos; sin teléfono, botón deshabilitado; sin internet.

### Reglas de CLAUDE.md que aplican
- Dinero en centavos `int64`, sin float ni redondeo; la suma de tramos = saldo.
- Fechas en UTC guardadas, días de calendario en Buenos Aires (reutilizar `CalcularDiasDeudaBA`).
- Offline primero (solo lecturas locales; nada de red).
- Auditoría RN-21: cambiar `fiado_plazo_dias` es cambio de configuración (PIN + auditoría, ya cubierto por `shared/configuracion`); editar el plazo de un cliente: ver hueco 3.
- Registros de solo agregado: no se tocan `movimiento_cc` ni `imputacion_cc`; el cálculo de antigüedad es derivado (no se guarda) y no usa `imputacion_cc` (hueco 1).
- Teclado/RN-15 y ayuda `H`: solo pantalla diferida. `CHANGELOG`: anotar. Interfaz gráfica (ADR 0028): anotar la pantalla en `FRONTEND-PENDIENTE.md`.
- Toda función por API (Android reutiliza backend).

## Pantalla diferida (modo backend → `docs/tareas/FRONTEND-PENDIENTE.md`)
- Lista de deudores: columnas por tramo, marca «Vencido», orden, botón `wa.me` con texto (el armado del enlace vive en `frontend/src/lib/whatsapp.ts`; el backend solo da el monto) y botón deshabilitado «sin teléfono».
- Aviso «Tiene $X vencidos» al asignar con `W` (no bloquea, sin sonido de error).
- Campo «plazo de pago» en la ficha del cliente y `fiado_plazo_dias` en Configuración; mostrar también en la consulta rápida.

## Fuera de alcance (y quién lo hace)
- Usuarios Cajero, roles y «desde PC-4 no pide PIN si el operador ya es Dueño» → T-PC4-02.
- Envío automático de recordatorios → prohibido (S9).
- Bloquear ventas por vencido → no existe (RF-86: sin bloquear).
- Informe de deuda en resumen diario → T-PC4-04 (si lo pidiera).

## Dependencias
- Existe: `cliente` (migración 0007, sin `plazo_dias`), `movimiento_cc` con `fecha_hora` y `venta_id`, `imputacion_cc` (0020), `Deudor` + `GET /api/clientes/deudores` (hoy ordena por saldo y da `DiasDeuda` desde el último movimiento), `GET /api/clientes/{id}`, `/movimientos`, `ResumenClienteEn` (lo usa `pos`), `SuperaLimiteFiado` + PIN en `pos/servicio/cobro.go`, `shared/usuarios.RequierePIN`, `shared/flags`.
- Falta: columna `cliente.plazo_dias` (migración nueva, reservar número con `reservar.py`; hoy la última es 0034); `fiado_plazo_dias` NO está en `config/features.json` ni en `flags` (el documento 10.5 sí lo lista; los flags validan campos estrictos); cálculo de tramos; campos en la API; `DatosCliente` y alta/edición con plazo.
- T-PC4-02 y T-PC4-03 sin tildar: **no hay dependencia real**. El aviso con `W` no usa PIN; el PIN del límite es de PC-1 y ya funciona con el Dueño; el plan solo declara dependencia de T-PC4-02 para T-PC4-08 y T-PC5-10. T-PC4-03 es independiente. Se puede seguir.
- Deja preparado para: T-PC4-04 (resumen diario, si cita deuda vencida) y la pantalla.

## Huecos y preguntas
| # | Pregunta | Opciones | Recomendación | ¿Bloquea? |
| :--- | :--- | :--- | :--- | :--- |
| 1 | ¿El FIFO de RF-86 se calcula sobre `movimiento_cc` (suma de créditos) o sobre `imputacion_cc`? Difieren: `imputacion_cc` solo se llena desde T-PC3 y exceptúa casos; RF-86 dice «todo lo pagado se descuenta de los más viejos» | a) calcular al vuelo desde movimientos, con el ajuste de devolución primero a su cargo (`venta_id`); b) leer `imputacion_cc` | a (RF-86 define el cálculo propio; no depende de datos históricos incompletos) | no |
| 2 | ¿Cómo se reconoce «el ajuste de un fiado devuelto» y «su propio cargo»? Se infiere por `AJUSTE<0` con `venta_id` igual al del `CARGO`; si el ajuste supera ese cargo, el resto sigue FIFO | a) por `venta_id`; b) por nota | a | no (confirmar con `RegistrarDevolucionEnTx`) |
| 3 | ¿Editar `plazo_dias` de un cliente se audita/pide PIN? RN-21 no lo lista (el límite tampoco: solo la venta sobre límite) | a) sin PIN, solo `updated_at` como hoy; b) auditar sin PIN; c) PIN | a: igual que el límite | no |
| 4 | Rango del plazo por cliente | a) 1–365 como el general; b) 0–365 (0 = vence al día siguiente) | a; NULL = general | no |
| 5 | Forma de «ordenar por la deuda más vieja» y qué pasa con la `min_dias` actual de deudores | a) ordenar por antigüedad máxima de parte pendiente (desc), desempate saldo; `min_dias` queda, sobre esa antigüedad; b) reemplazar `DiasDeuda` | a, con `DiasDeuda` mantenido por compatibilidad (los tests actuales lo usan) | no |
| 6 | ¿«Aviso con `W`» sale en `GET /api/clientes/{id}` y en la lista/búsqueda, o en la respuesta de abrir cobro? | a) campos `vencido_centavos`, `tramos` y `plazo_efectivo_dias` en la salida de cliente (búsqueda, ficha, deudores) ; b) endpoint aparte | a (una sola función de dominio, barato, sirve a `W` y a Android) | no |
| 7 | Cliente con deuda pero saldo ≤ 0, dado de baja o con `fiado_enabled=false` | a) sin tramos y vencido 0 (baja: no aparece en deudores, ya es así); `fiado_enabled=false`: los endpoints ya responden `ErrFiadoDeshabilitado` | a | no |
| 8 | Valor por defecto de `fiado_plazo_dias` si falta en `features.json` ya instalado | a) agregarlo al catálogo de flags (etapa PC-4, `AplicaInstante`) y a `config/features.json` con 30; lo viejo sin el campo lo rechaza la validación estricta | a, con el mismo patrón de las demás claves nuevas | no |
| 9 | Texto del `wa.me` | a) lo arma el frontend con `vencido_centavos` (como `whatsapp.ts`); b) el backend devuelve el texto | a (RF-44 ya vive en frontend) | no |

## Riesgos
- Fecha de corte: la «hoy» y la fecha del cargo deben compararse por día de calendario de BA, no por 24 h (CP-62 borde 30/31).
- Cargos del mismo instante: orden por `id`.
- `AJUSTE` de devolución mayor al cargo propio: el resto sigue FIFO (no negativo).
- Cambiar `Deudor`/`Cliente` toca los tests de `contabilidad/adaptadores/http` y `pos` (usa `ResumenClienteEn`): mantener campos existentes.
- La validación estricta de `features.json` hace que un archivo vigente sin `fiado_plazo_dias` corte el arranque si se vuelve obligatorio.
