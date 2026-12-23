# Propuesta 0086 — Salir de un cobro mixto devolviendo lo cobrado

- Estado: aprobada por delegación (2026-12-23); pendiente de aplicar al maestro
- Detectada en: lienzo «POS desde cero», lámina K-Mixto-falta (T-NUE-17)
- Secciones del documento maestro: RF-06, 7.4 y RN-21

## Motivo

La lámina ofrece «Devolver los $10.000 y salir». Hoy una venta con una parte cobrada no se puede editar ni cancelar.

## Cambios

### RF-06

Texto actual:

```text
Cada medio se registra por separado como un `PAGO`. | Must | PC-1/PC-2 | OBJ-02 |
```

Texto propuesto:

```text
Cada medio se registra por separado como un `PAGO`. Con una parte ya cobrada por Mercado Pago se puede salir del cobro devolviéndola, con PIN del Dueño: QR y Point por API (con clave idempotente, consultando antes de reintentar); una transferencia, o lo que Mercado Pago no devuelva, queda anotado para devolver a mano. No se registra `PAGO` ni comprobante, y el ticket vuelve a editarse. | Must | PC-1/PC-2 | OBJ-02 |
```

### 7.4 (diagrama de la venta)

Texto actual:

```text
    EsperandoPago --> EnCurso: intento vencido, cancelado, rechazado o sin respuesta (pasa a Manual)
```

Texto propuesto:

```text
    EsperandoPago --> EnCurso: intento vencido, cancelado, rechazado o sin respuesta (pasa a Manual), o partes cobradas devueltas
```

### RN-21 (fila nueva)

Texto actual:

```text
  | Devolución parcial que pasa la mitad del total de la venta | Sí | Sí |
```

Texto propuesto:

```text
  | Devolución parcial que pasa la mitad del total de la venta | Sí | Sí |
  | Salir de un cobro mixto devolviendo lo cobrado | Sí | Sí |
```

## Qué no cambia

- Sin estados nuevos en las cuatro máquinas. Nunca se borra un intento ni se repite un cobro.
