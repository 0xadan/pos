# Propuesta 0082 — Mensaje al pie del ticket

- Estado: aprobada y aplicada (2026-12-23, el Dueño delegó la decisión; maestro v3.22)
- Detectada en: rediseño «POS desde cero» (N12, T-NUE-11)
- Secciones del documento maestro: 11.1

## Motivo

El pie del ticket es fijo y el Dueño quiere cerrar con un renglón propio («¡Gracias por su compra!»).

## Cambios

### 11.1, ticket no fiscal (se agrega a continuación de la nota, propuesta 0080)

Texto actual:

```text
se ve en la venta y sale también en la reimpresión.
```

Texto propuesto:

```text
se ve en la venta y sale también en la reimpresión. El último renglón es el mensaje al pie del comercio (Configuración, hasta 42 letras), si está cargado; no reemplaza a la leyenda.
```

## Qué no cambia

- La leyenda «Documento no válido como factura» se mantiene. La factura, el cierre y los demás impresos no llevan el mensaje.
