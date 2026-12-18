# Revisión — T-PC6-13

Revisores: alcance, datos, dinero, pagos, fiscal, seguridad, pruebas · Rondas: 1 (+ correcciones)

Sin BLOQUEANTES en ningún revisor.

| Revisor | Hallazgo | Severidad | Estado |
| :--- | :--- | :--- | :--- |
| alcance | `UsosFondo == nil` deja «Quitar fondo» sin tope (fail-open) | IMPORTANTE | ✅ corregido: falla cerrado (`ErrLLMNoDisponible`), `TestQuitarFondo_SinRegistroFallaCerrado`; las pruebas HTTP cablean el registro |
| alcance | Nombres de archivo/puerto/pruebas distintos al plan; ESTADO atrasado | MENOR | ✅ anotado en `03-implementacion.md`; ESTADO al día |
| datos | El uso se consume aunque Gemini falle | IMPORTANTE | Aceptado por decisión (hueco 3a del Dueño delegado: cuentan los pedidos que llegan al LLM, como boletas y asistente); escrito en `02-plan.md` y CHANGELOG |
| datos | `masVendidos`: un cálculo viejo puede pisar uno nuevo | IMPORTANTE | ✅ corregido: solo se guarda si no hay uno más nuevo (`sinonimos.go`) |
| datos | Trigger `_sin_reemplazo` redundante con la PK; condición del trigger duplicada con 0021 | MENOR | Aceptado (igual que las demás tablas de registro; 0021 no se edita) |
| datos | `CambiarEstado`: lectura de `g` fuera de la tx | MENOR | Aceptado: el `AND estado = ?` + `RowsAffected` es justamente la guarda contra la carrera |
| dinero | `CostoEstimado` con importe negativo trunca hacia cero (devolución deja 1 ctvo residual) | IMPORTANTE | ✅ corregido: redondeo por magnitud, `TestCostoEstimado_DevolucionSimetrica_RN17` |
| dinero | Pago sin CUIT no suma a totales; borde de diciembre | MENOR | Aceptado: sale como inconsistencia; `Mes` cubierto por la prueba de borde `03:00:00Z` |
| pagos | Un envoltorio de la terminal perdería `CobraSinIntento` | IMPORTANTE | ✅ comentario en `pagos/dominio/terminal.go` (hoy no hay envoltorios; la guarda falla cerrado) |
| pagos | Contrato del outbox solo compara texto; `sync.Map` de `sinCUIT` sin tope | MENOR | Aceptado (pocas entradas; un reinicio vuelve a avisar una vez) |
| fiscal | `> 24h` en conciliación vs `>= 24h` en la alerta de contingencia | MENOR | Aceptado: ADR 0056 #3 dice «más de 24 h»; la alerta es otra regla |
| fiscal | `tope.go` SQL con `-3 hours`; `ResumenTopesAl` evalúa el certificado al fin del mes; `Mes.Fin` ignora error; mensajes «El pago…» para cobros; envoltorios `zonaBA` | MENOR | Aceptados (sin efecto hoy; anotados) |
| seguridad | `condiciones.go:114,141` con error crudo; `fondo.go` log con `err` | MENOR | ✅ corregidos (`atributosError`, `motivoLLM`) |
| pruebas | 9 mutaciones, 1 sobrevive (`> 24h` → `>= 24h`) al correr solo `fiscal/dominio` | IMPORTANTE | ✅ verificado: la mutación muere con `TestConciliacion_PendienteBordeDe24Horas` (`fiscal/servicio`) |
| pruebas | `usos_fondo.go` sin prueba en su paquete | MENOR | Aceptado: lo cubre `compras_ia/servicio` con SQLite real |

Pendiente que pidió la auditoría (PC-5 H3): revisión de T-PC5-05 y T-PC5-07 — no se hizo en esta tarea (fuera del diff); queda anotado en `AUDITORIA-PC-5.md` para el cierre de PC-6.

## Revisión pendiente de T-PC5-05 y T-PC5-07 (PC-5 H3)
`revisor-seguridad` y `revisor-datos` sobre el código de hoy: **sin BLOQUEANTE ni IMPORTANTE**. Menores anotados (no se tocan): `VisorQR` expone `venta_id` al visor (`pos/servicio/seguidor_qr.go:35`); mermas sin `LOG_AUDITORIA` (RN-21 no las lista; la tabla guarda quién y cuándo); `usuarioDeNota` cae al Dueño sin operador (ruta solo del Dueño); `merma_consumo.dispositivo_id` admite NULL aunque el servicio lo exige; trigger `_sin_reemplazo` y suma sin chequeo de desborde (inalcanzable).

## Pantalla (2026-12-17, carril c3, claude)
Revisores: alcance, datos, dinero, pagos, fiscal, seguridad, pruebas · pantalla: alcance (sin bloqueantes ni importantes; menores: la e2e de conciliación no comprueba el destino de «Revisar»). Cierre: Dueño delegado APROBADO.
