# Cierre — T-PC2-03 (Intentos de cobro y QR estático de Mercado Pago)

Estado del verificador (05): NO LISTO solo por el PIN en stderr, preexistente; el Dueño decidió cerrar y abrir `FIX-20261209-pin-en-stderr`.

## Qué se hizo
- Intentos de cobro (`intento_cobro`, migración `0015`, solo agrega) con máquina de estados 7.4 más D2 y D4.
- Puerto `OrdenesMP` con adaptador real (`net/http`, 5 s, sin redirecciones) y falso (por prefijo de token). Cuerpo determinista y clave por intento (ADR 0030).
- Seguimiento cada 2 s por intento abierto, que retoma los cobros tras reiniciar. Salida a Manual si Mercado Pago no contesta. Pago tardío: aviso y vínculo (D1, D6).
- Pantalla de espera (`EsperaQR.svelte`) con cuenta regresiva, Cancelar cobro (`Esc`), Verificar ahora, Generar otro QR, Pasar a Manual y Confirmar a mano.
- ADR 0030, propuestas 0019 (CP-16 y visor) y 0020 (columnas de 7.2). CLAUDE.md: Stack y regla Red. ADR 0029: punto 7 reemplazado (anotado en su estado).
- Atajos: sin teclas nuevas (`3` ya era el medio QR; no está en `config/atajos.json`). La ayuda `H` no cambia.

## Qué quedó fuera (diferido)
- T-PC2-04: M3 (lock por intento en el seguidor), R2-1 (`Timeout` sin orden con token rechazado o sin conexión pasado `vence_en`), F-D1 (índice «un abierto por cuenta» para todos los medios), poller con control de tasa (429).
- Propuestas pendientes de aprobación: 0019 (CP-16, RF-52, visor) y 0020 (`imprimir`, `visto_en`, `created_at`, `mp:PAY…` en 7.2). El maestro no se editó.
- Fuera de la etapa: transferencias (T-PC2-05, 09), Point (06), Aprobar manualmente y mixtos (07), medición (08), visor (PC-5), fiscal (PC-3).

## Desvíos para informar al Dueño
- Botón **Cobrar (Espacio)** nuevo en la caja (ADR 0028: operable con mouse).
- Con varias cuentas QR integradas se preselecciona la primera.
- La venta cobrada por QR sale sin la elección «Con/Sin impresión» (el estado del cobro no la trae).
- La espera está en `components/EsperaQR.svelte` (el plan decía `components/cobro/`).

## Entrada de CHANGELOG
Ya está en `CHANGELOG.md` (sección Agregado, una sola entrada de T-PC2-03). Texto vigente:
```markdown
- T-PC2-03: **cobro con QR de Mercado Pago**. Con la integración prendida (Configuración → Opciones) y una cuenta con caja, `3` → «Cobrar con QR (Enter)» (o `P` para imprimir) carga el monto en el QR impreso de la caja y la venta se confirma sola, con sonido.
```

## Mensaje de commit propuesto
```text
T-PC2-03: intentos de cobro y QR estático de Mercado Pago
```

## Pendientes antes del commit
1. **Secreto en logs**: el test `…Y_OutboxReinicio` imprime el PIN `7391` en stderr (1 de 100 corridas, también en la base). Es preexistente. Decide el Dueño: cortarlo aquí (volver a F3) o aceptarlo y abrir una tarea aparte.
2. Revisión: aprobada en ronda 2 por pagos, dinero, datos y caja (seguridad y alcance, en ronda 1). Sin pendientes de revisión.

## Pasos [Persona]
Con Mercado Pago real, montos chicos, backend sin `POS_MP` (pasos 2 a 4 de `docs/tareas/T-PC2-02/05-verificacion.md`):
- a) Cobrar con QR y cancelar sin pagar: no queda orden abierta en MP.
- b) Órdenes A y B en la misma caja: la segunda no se abre con la primera todavía abierta.
- c) Dejar vencer una orden: «Generar otro QR» usa referencia y clave nuevas.
- d) Pagar con el celular: la venta se confirma sola. Anotar el ID de pago (`PAY…`) y compararlo con el intento.
- e) Imprimir o descargar el QR de la caja desde MP (se baja una vez; el POS no lo imprime).
- f) Con la cuenta ya conectada, usar **Reemplazar token** con un token real y verificar que sigue conectada.
- En todos: el token no aparece en la terminal ni en `./.dev-data`.

## Aprobación
- Dueño aprobó: sí (2026-12-09) · Commit: ver git log (T-PC2-03)
