# T-DIS-03 — Cierre

Cobro y sus medios con el diseño «Mostrador» (tandas 0–6 y la corrección de la revisión). Solo capa visual: no cambia cuándo se cobra ni cuándo se factura, ni las reglas de cobro. No hay teclas nuevas: `config/atajos.json` no cambia.

Cambios principales: lista de medios fija a la izquierda sin ninguno elegido al abrir; botón verde con el monto; billetes y vuelto grandes; paneles de transferencia, QR y tarjeta con esperas que muestran el estado; fiado con tres cifras; cobro mixto con «Ya pagado / Falta» y botón para sumar otro medio; lista bloqueada en mixto y en el PIN; atajos visibles con Alt o «Teclas»; cobro de cuenta con el marco y el estilo nuevos.

Revisión (F4): ronda 1 con 5 IMPORTANTES, todos corregidos (lista bloqueada en mixto y PIN, caso de transferencia rechazada, valores exactos del cobro de cuenta, entradas de `docs/ideas.md`, y la entrada de CHANGELOG). Ronda 2 sin bloqueantes ni importantes.

Pruebas (bitácora de F3): Vitest 3127 en verde, `make lint` limpio, e2e del cobro 72 en verde (`cobro-diseno`, `cobro-cc-diseno` y specs de caja).

Pendiente: la verificación completa (F5, `05-verificacion.md`) y la revisión visual del Dueño. Las capturas automáticas comparan el cobro; el resto de las pantallas tuvo solo ruido de 1–2 px.

Ideas fuera de alcance (ver `docs/ideas.md`): teclado numérico en pantalla.

Siguiente zona: según el plan de rediseño.

Mensaje de commit propuesto:

```
T-DIS-03: cierre, diseño Mostrador en el cobro y sus medios

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
```

Pasos [Persona]:
1. Revisar visualmente el cobro (medios, mixto, fiado, PIN y cobro de cuenta) contra el diseño de Claude Design.
2. Confirmar que la lista de medios bloqueada en mixto y PIN le resulta clara.
3. Aprobar el cierre para commitear.
