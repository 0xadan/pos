# Revisión — T-PC6-11 Pruebas de fallas

Revisores: alcance, datos, pagos, fiscal, seguridad, pruebas

## Ronda 1 (2026-12-16, diff 8d94901..HEAD)

| # | Revisor | Nivel | Hallazgo | Estado |
| :--- | :--- | :--- | :--- | :--- |
| A1 | alcance | IMPORTANTE | `AnotarZSinBackup` puede anotar FALLIDO falso al arrancar sobre una base restaurada (el `VACUUM INTO` del Z es anterior a su fila de `backup`); falta afirmarlo en `TestFallas_RestaurarCierreZEnCarpetaLimpia` | corregido: arreglo en `UltimoZSinBackup` (no anota si hay `RESTAURAR_BACKUP` posterior al cierre); aserción en restaurar + 2 casos de tabla |
| A2 | alcance | MENOR | 03-implementacion.md: matriz de tanda 1 dice «rojo esperado» | corregido (nota de cierre en 03) |
| A3 | alcance | MENOR | ESTADO.md atrasado | corregido |
| D1 | datos | MENOR | Z viejo sin fila tras un Z posterior con backup: límite conocido, anotarlo | anotado como límite en 03 |
| D2 | datos | MENOR | `RegistrarBackup` loguea «no se pudo crear el backup local» cuando actúa `AnotarZSinBackup`; mensaje engañoso | corregido (línea propia de AnotarZSinBackup; sin Warn engañoso) |
| D3 | datos | MENOR | `fallas_backup_z_test.go`: DROP/DELETE/CREATE TRIGGER sin transacción | corregido (una transacción) |
| D4 | datos | MENOR | `fallas_disco_test.go`: `subirTope` en `t.Cleanup` | corregido (t.Cleanup) |
| P1 | pagos | IMPORTANTE | Invariantes: venta confirmada con intento abierto (Creado/EsperandoPago/Timeout) = 0; a lo sumo 1 intento abierto por venta | corregido (invariantes nuevas) |
| P2 | pagos | IMPORTANTE | `kill9CobroAbierto`: en Point un 200 en efectivo nunca es válido (Fatal); en QR verificar intento viejo Vencido/Cancelado con 0 PAGO y cierre anterior a la confirmación; si hubo 200, igual cubrir CP-36 (clave/referencia nuevas) | corregido (Point 200 = Fatal; QR verifica intento viejo y CP-36 con otra venta; sin timestamps de cierre en la base: se afirma por estado final) |
| P3 | pagos | IMPORTANTE | Invariantes: PAGO con intento apunta a intento Aprobado de la misma venta y mismo monto; intento Aprobado con venta no confirmada rompe | corregido (Aprobado con venta EsperandoPago permitido por cobro parcial) |
| F1 | fiscal | IMPORTANTE | `fallas_corte_test.go` ventana 2: no falla si se reintenta sin `FECompConsultar`; exigir orden consultar→solicitar o `VerificarSecuencia` vacío | corregido (espía de orden consultar→solicitar) |
| F2 | fiscal | IMPORTANTE | Falta ventana «CAE emitido en ARCA, proceso muerto antes de guardar (Intentos=0)»: CAE adoptado, 1 solicitud, consulta previa | corregido (TestFallas_CorteFiscal_CAEEmitidoProcesoMuertoSinGuardar_RN10) |
| F3 | fiscal + pagos | IMPORTANTE | Excluir `ComprobanteEmisionPedida` de `EN_PROCESO` tapa huérfanos fiscales; la exclusión solo para `PENDIENTE` y esperar 0 `EN_PROCESO` de cualquier evento | corregido (0 EN_PROCESO de cualquier evento; exclusión solo PENDIENTE) |
| F4 | fiscal | MENOR | Invariante: a lo sumo 1 `ComprobanteEmisionPedida` por comprobante | corregido en ronda 2 (a lo sumo 1 no PROCESADO por comprobante, ADR 0045) |
| S1 | seguridad | MENOR | `entornoDesdeCero`: no dejar que el `env` del llamador pise los `POS_*=falso` (o Fatal) | corregido (Fatal si POS_* ≠ falso) |
| S2 | seguridad | MENOR | Revisar el log del subproceso contra PIN y frase | corregido (log del subproceso vs PIN y frase) |
| T1 | pruebas | IMPORTANTE | Mutación 2 viva en pruebas nuevas (`cobro_parcial.go:218` sin mirar intento abierto): caso de efectivo con intento abierto y sin aprobado | corregido (TestFallas_EfectivoConIntentoAbierto_SinAprobado_YConAprobado; la mutación muere) |
| T2 | pruebas | IMPORTANTE | Mutación 3 viva (`seguidor_qr.go` sin `!intentoAbierto(cur)`): segundo `seguir()` que llegue a `cobrado`, o demostrar que es equivalente | corregido (TestFallas_AprobadoDuranteLaCaida_DosVueltasMismoPago; la mutación muere) |
| T3 | pruebas | IMPORTANTE | `TestFallas_CorteEntreZYBackup` falla sin `RecuperarHuerfanos`: aclarar la dependencia | corregido (dependencia por PLUBalanzaExportacionPedida; ahora espera el drenaje) |
| T4 | pruebas | MENOR | `Kill9_OutboxEntregando` 44 s: riesgo de tope con carga | corregido (1,3–4 s solo; topes holgados) |
| P5 | pagos | MENOR | Impresión 1–2 copias: aceptado como al menos una vez (ADR 0018) | aceptado |

Mutaciones (revisor-pruebas): 1 muerta (orden de `UltimoZSinBackup`), 2 viva, 3 viva, 4 muerta (doble `VentaConfirmada`), 5 muerta (`RecuperarHuerfanos`).

## Ronda 2 (2026-12-16, diff 56849ec..HEAD)
- pagos: P1, P2, P3, F3 resueltos. MENOR nuevo: el 200 en efectivo para Point tras el SIGKILL se acepta porque el TerminalPoint falso olvida la orden y la informa «expired»; queda anotado en 03 (no se distingue el camino de cierre). Aceptado.
- fiscal: F1, F2, F3 resueltos (mutación «enviar sin FECompConsultar» muere en las dos ventanas). F4 estaba marcado y no hecho → corregido en esta ronda.
- pruebas: mutaciones 2, 3 y 6 (A1: sin la condición RESTAURAR_BACKUP) muertas; 0 vivas. IMPORTANTE de flakiness: muestreo de EN_PROCESO 10 s cerca de PlazoEmision 9 s → subido a 20 s.
- Sin BLOQUEANTES ni IMPORTANTES abiertos.

Mutaciones totales: 8 probadas (ronda 1: 5; ronda 2: 3), todas muertas al cierre.
