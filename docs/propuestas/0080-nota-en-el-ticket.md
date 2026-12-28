# Propuesta 0080 — Nota en el ticket

- Estado: aprobada y aplicada (2026-12-23, el Dueño delegó la decisión; maestro v3.22)
- Detectada en: rediseño «POS desde cero» (N3, T-NUE-02)
- Secciones del documento maestro: 11.1 y 7.2 (`VENTA`)

## Motivo

«Retira a las 18» o «para la vecina del 3.º B» hoy se anota en un papel aparte.

## Cambios

### 11.1, ticket no fiscal

Texto actual:

```text
cliente y saldo si es fiado; leyenda **"Documento no válido como factura"**; si algún comprobante quedó `PendienteCAE`, la leyenda "Comprobante en trámite".
```

Texto propuesto:

```text
cliente y saldo si es fiado; leyenda **"Documento no válido como factura"**; si algún comprobante quedó `PendienteCAE`, la leyenda "Comprobante en trámite". Si la venta tiene nota, sale al pie como «Nota: …». La nota es un texto corto (hasta 120 letras) que se escribe o borra solo con el ticket abierto, se ve en la venta y sale también en la reimpresión.
```

### 7.2, `VENTA` (campo nuevo después de `motivo_cancelacion`)

```text
string nota "hasta 120 letras; solo cambia En curso"
```

## Qué no cambia

- La factura impresa no lleva la nota. La nota no pide PIN ni se audita.
