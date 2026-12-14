# Estado — T-DIS-04 Diseño «Mostrador»: modales de la caja

| Campo | Valor |
| :--- | :--- |
| Fase actual | cerrada |
| Próximo paso | F4 revisión; decidir el tope de tamaño del JS (+6,7 %) |
| Plan aprobado | sí (2026-12-14): 02-plan.md = 01-relevamiento.md §22 (tanda 0 en serie + carriles A–D en worktrees) |
| Commit base | 709935c |
| Etapa | Rediseño |
| Marcas | como el diseño, incluidas funciones nuevas y API chicas (decisión 1 de 2026-12-14) |

## Nota del Dueño (2026-12-13)
«Hay cosas que después vamos a tener que cambiar que no me gustaron» (de lo hecho en T-DIS-02/03). Detalle: «no respetás los diseños que hicimos» en general. Ejemplos: en la caja, al seleccionar una línea aparecen la X de quitar y el + para sumar uno más; el ticket se llena de arriba hacia abajo. Antes de seguir con los modales: relevamiento de fidelidad de caja y cobro contra el lienzo y corrección.

## Decisiones del Dueño (2026-12-14; reemplazan las preguntas de 01-analisis §5)
1. Alcance: como el diseño, todo, incluidas las funciones nuevas (atajos de valores, motivos en píldoras, «+ Nuevo cliente», búsqueda de ventas por importe, columnas Medio y Factura, «Ticket promedio», pestañas Recargo/Descuento y Retiro/Ingreso, títulos y textos del lienzo), con las API chicas que pidan. Se respetan las reglas del maestro: atribución de Open Food Facts (ADR 0021), elección de factura para la NC (ADR 0044) y no afirmar reintegros automáticos.
2. Teclado numérico en pantalla como el diseño (Pesable, Genérico, Movimiento, Proveedor, Fondo fijo, Ajuste, PIN), reutilizando `lib/tecladoNumerico.ts`.
3. PIN del Dueño en una ventanita aparte como el lienzo, con teclado, que se abre al confirmar; mismo control RN-21 y misma auditoría.
4. Cierres: pantalla del Z y declaración por billete como el diseño; el X sigue aparte como arqueo ciego (maestro §10), con el mismo estilo; se mantienen lotes de tarjeta y el aviso de tickets en espera aunque el lienzo no los dibuje.
5. Método de T-DIS-05: relevamiento lado a lado, programador con Opus, comparador con Fable antes de commitear, agentes en paralelo en worktrees cuando no se pisan.
6. Plan aprobado: tanda 0 en serie y carriles A–D en paralelo (01-relevamiento §22); API chicas: ticket promedio e impresión del informe, medios y factura (y filtro por importe) en la lista de ventas, precio y precio anterior en etiquetas, `tema` en la ayuda.
7. Declaración por billete: se agregan $5.000, $200 y $100 a las denominaciones del lienzo.
8. Informe y Ventas: píldoras Hoy / Ayer / Esta semana del lienzo + un botón chico «Otro rango» que abre Desde/Hasta.
9. Detalles: Ingreso «Cambio / Aporte del Dueño / Otro»; Devolución «Vencido o en mal estado / Se equivocó / Otro»; Cancelar y Movimiento sin motivo preelegido («Otro» pide escribirlo, obligatorio donde hoy lo es); «Solo imprimir (cierre X)» dentro del Z como el lienzo (solo imprime); clientes con deuda primero; devolución de pesables todo o nada; la ventanita de PIN dice para qué es; «a la cuenta del cliente» → «Devolvele $X por <medio>».
10. (Reemplaza el «todo o nada» de pesables de la 9) Devolución de pesables parcial con un campo de kilos en lugar de − / + (RF-33: total o parcial). Se descarta la propuesta 0038.
11. Se acepta el tamaño del JS: 225.495 B gzip (+7,2 % sobre T-DIS-05); es la nueva base de referencia.

## Bitácora
| Fecha | Quién | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-13 | Claude Code | F0 | Registro creado; el Dueño pidió arrancar («dale armalo») |
| 2026-12-14 | Claude Code | F1 | Dueño: «dale, arrancá T-DIS-04»; decisiones 1–5; lado a lado de 21 modales en pos-rediseno/t-dis-04/lado-a-lado |
| 2026-12-14 | Claude Code | F2 | Relevamiento de Fable (01-relevamiento.md: 102 visuales, 49 funciones, 34 reglas); plan aprobado y decisiones 6–9 |
| 2026-12-14 | Claude Code | F3 | Tanda 0: MarcoModal (MarcoCobro lo envuelve), TecladoNumerico único, Segmentado, Pildoras, CampoGrande, PildorasPeriodo, VentanaPin (G), montaje de CajaPC, constantes en e2e/ayudas.ts, specs por carril |
| 2026-12-14 | Claude Code | F3 | Integración: marco compartido, CajaPC, 2 bugs (flechas de la Ayuda con style= bajo CSP, id del título de Movimiento), 18 specs ajustadas; Vitest 3440, lint, make test, e2e 420 en verde; JS gzip 224.404 B (+6,7 %, pasa el tope) |
| 2026-12-14 | Claude Code | F4 | Correcciones de revisión del frontend (lector en Z y PIN, monedas, NC en anulación, factura omitida) y diferencias del comparador final; lado a lado recapturado |
| 2026-12-14 | Claude Code | F7 | Dueño aprueba el cierre (decisiones 10 y 11); falta la devolución parcial de pesables con kilos |
| 2026-12-14 | Claude Code | F7 | Devolución parcial de pesables (d7d453a); tarea cerrada |
