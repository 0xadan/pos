# Cierre — T-NUE-157 Oferta que se apaga sola bajo el costo

## Resumen
- Si el costo de un producto pasa el precio de una oferta, la oferta se apaga sola en la misma transacción del cambio de costo (RN-25, CP-150). La caja deja de aplicarla a lo que se cargue después; lo que ya estaba en un ticket no cambia.
- Documentado: ADR 0153 (tabla `oferta_apagada` y puerto `AlCambiarPrecios`), propuesta 0193 para el maestro, `docs/sistema/` de ofertas, carteles, catálogo, flujos, ticket y datos, y la regla de `enTxConPrecios` en `CLAUDE.md` y `.claude/rules/dinero.md`.
- Propuesta 0193: (a) y (b) ya están en el código por delegación; falta que el Dueño las apruebe para el maestro. (c) espera su decisión.
- No hay teclas nuevas: `config/atajos.json` y la ayuda `H` no cambian.

## Archivos tocados (documentación)
- `CHANGELOG.md` (entrada nueva en «Agregado»).
- `docs/decisiones/0153-oferta-apagada-tabla-y-aviso-de-costo.md` (nuevo).
- `docs/propuestas/0193-oferta-apagada-seguimiento-y-rn-25.md` (nuevo, pendiente de aprobación).
- `docs/sistema/`: `modulos/ofertas.md`, `modulos/ofertas-carteles.md`, `modulos/pos-ticket.md`, `modulos/catalogo-precios.md`, `flujos/ofertas.md`, `flujos/cambio-de-precio.md`, `datos/ofertas-carteles-etiquetas.md`, `README.md`; `generado/` regenerado.
- `.claude/rules/dinero.md` y `CLAUDE.md` (línea de `cambiarPreciosTx`, ahora dentro de `enTxConPrecios`); adaptadores regenerados con `generar.py`.
- `docs/ideas.md`: tres pendientes fuera de alcance.
- No tocados: `docs/analisis-funcional.md` (lo cambia el Dueño con la propuesta 0193), `docs/PLAN_IMPLEMENTACION.md` (la tilda el orquestador), `docs/tareas/SIM-*`, `docs/diseno/`.

## Entrada de CHANGELOG
- **Una oferta que queda por debajo del costo se apaga sola.** Si sube el costo de un producto y el precio de la oferta queda más bajo que lo que te cuesta, la caja deja de aplicarla a lo que se cargue desde ese momento; lo que ya estaba en un ticket no cambia. En Hoy te aparece «Sacá el cartel de…», con «Ya lo saqué», y en Ofertas figura como «Apagada sola: bajo el costo». Para volver a prenderla la corregís y la guardás; si el precio sigue por debajo del costo, te pide tu PIN. Si el costo baja después, no vuelve sola. Las ofertas que no quedan bajo el costo siguen igual (T-NUE-157, ADR 0153).

## Mensaje de commit propuesto
```
T-NUE-157: la oferta se apaga sola cuando el costo pasa su precio

Si el costo de un producto pasa el precio de una oferta, la oferta se
apaga en la misma transacción del cambio de costo (RN-25, CP-150). Queda
en oferta_apagada (migración 0147) y catalogo avisa a ofertas por
AlCambiarPrecios (ADR 0153).

Co-Authored-By: Claude Fable 5.2 <noreply@anthropic.com>
Claude-Session: https://claude.ai/code/session_01Rxqm1mQ1uBV9Yp6i9Wtz62
```

## Pasos [Persona]
- Ninguno obligatorio: el Dueño pidió no hacer pruebas a mano.
- Cuando quiera, puede mirar en Ofertas una oferta «Apagada sola: bajo el costo» (con «Ya lo saqué» y «Guardar») y en Hoy el aviso «Sacá el cartel de…».
- Aprobar o cambiar la propuesta 0193: (a) y (b) para llevarlas al maestro; (c) decide si una oferta forzada con PIN se apaga cuando el costo la pasa después de guardarla.
