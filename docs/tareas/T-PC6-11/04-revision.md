# Revisión — T-PC6-11 Pruebas de fallas

Revisores: alcance, datos, pagos, fiscal, seguridad, pruebas

## Ronda 1 (2026-12-16, diff 8d94901..HEAD)

| # | Revisor | Nivel | Hallazgo | Estado |
| :--- | :--- | :--- | :--- | :--- |
| A1 | alcance | IMPORTANTE | `AnotarZSinBackup` puede anotar FALLIDO falso al arrancar sobre una base restaurada (el `VACUUM INTO` del Z es anterior a su fila de `backup`); falta afirmarlo en `TestFallas_RestaurarCierreZEnCarpetaLimpia` | pendiente |
| A2 | alcance | MENOR | 03-implementacion.md: matriz de tanda 1 dice «rojo esperado» | pendiente |
| A3 | alcance | MENOR | ESTADO.md atrasado | pendiente |
| D1 | datos | MENOR | Z viejo sin fila tras un Z posterior con backup: límite conocido, anotarlo | pendiente |
| D2 | datos | MENOR | `RegistrarBackup` loguea «no se pudo crear el backup local» cuando actúa `AnotarZSinBackup`; mensaje engañoso | pendiente |
| D3 | datos | MENOR | `fallas_backup_z_test.go`: DROP/DELETE/CREATE TRIGGER sin transacción | pendiente |
| D4 | datos | MENOR | `fallas_disco_test.go`: `subirTope` en `t.Cleanup` | pendiente |
| P1 | pagos | IMPORTANTE | Invariantes: venta confirmada con intento abierto (Creado/EsperandoPago/Timeout) = 0; a lo sumo 1 intento abierto por venta | pendiente |
| P2 | pagos | IMPORTANTE | `kill9CobroAbierto`: en Point un 200 en efectivo nunca es válido (Fatal); en QR verificar intento viejo Vencido/Cancelado con 0 PAGO y cierre anterior a la confirmación; si hubo 200, igual cubrir CP-36 (clave/referencia nuevas) | pendiente |
| P3 | pagos | IMPORTANTE | Invariantes: PAGO con intento apunta a intento Aprobado de la misma venta y mismo monto; intento Aprobado con venta no confirmada rompe | pendiente |
| F1 | fiscal | IMPORTANTE | `fallas_corte_test.go` ventana 2: no falla si se reintenta sin `FECompConsultar`; exigir orden consultar→solicitar o `VerificarSecuencia` vacío | pendiente |
| F2 | fiscal | IMPORTANTE | Falta ventana «CAE emitido en ARCA, proceso muerto antes de guardar (Intentos=0)»: CAE adoptado, 1 solicitud, consulta previa | pendiente |
| F3 | fiscal + pagos | IMPORTANTE | Excluir `ComprobanteEmisionPedida` de `EN_PROCESO` tapa huérfanos fiscales; la exclusión solo para `PENDIENTE` y esperar 0 `EN_PROCESO` de cualquier evento | pendiente |
| F4 | fiscal | MENOR | Invariante: a lo sumo 1 `ComprobanteEmisionPedida` por comprobante | pendiente |
| S1 | seguridad | MENOR | `entornoDesdeCero`: no dejar que el `env` del llamador pise los `POS_*=falso` (o Fatal) | pendiente |
| S2 | seguridad | MENOR | Revisar el log del subproceso contra PIN y frase | pendiente |
| T1 | pruebas | IMPORTANTE | Mutación 2 viva en pruebas nuevas (`cobro_parcial.go:218` sin mirar intento abierto): caso de efectivo con intento abierto y sin aprobado | pendiente |
| T2 | pruebas | IMPORTANTE | Mutación 3 viva (`seguidor_qr.go` sin `!intentoAbierto(cur)`): segundo `seguir()` que llegue a `cobrado`, o demostrar que es equivalente | pendiente |
| T3 | pruebas | IMPORTANTE | `TestFallas_CorteEntreZYBackup` falla sin `RecuperarHuerfanos`: aclarar la dependencia | pendiente |
| T4 | pruebas | MENOR | `Kill9_OutboxEntregando` 44 s: riesgo de tope con carga | pendiente |
| P5 | pagos | MENOR | Impresión 1–2 copias: aceptado como al menos una vez (ADR 0018) | aceptado |

Mutaciones (revisor-pruebas): 1 muerta (orden de `UltimoZSinBackup`), 2 viva, 3 viva, 4 muerta (doble `VentaConfirmada`), 5 muerta (`RecuperarHuerfanos`).
