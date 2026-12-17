# T-PC5-05 — Revisión F4 (pantalla del visor del cliente)

Rango revisado: `git diff 6eedd0a1..HEAD` (tanda 0 backend `visor.go` + pruebas; tanda 1 pantalla; tanda 2 e2e). El e2e ya corrió 3/3 verde y no se reejecutó. Revisores en paralelo; ninguno editó código.

Resumen: **0 BLOQUEANTES**, **3 IMPORTANTES** (2 de caja, 1 de pruebas), varios MENORES.

## Alcance (`pos:revisor-alcance`)

- BLOQUEANTE: ninguno.
- IMPORTANTE: ninguno.
- MENOR — `CHANGELOG.md`: faltaba la entrada de T-PC5-05 en el rango revisado (para F6; al momento de esta revisión hay una entrada sin commitear en el working tree).
- MENOR — `frontend/e2e/servidor.sh:55-58`: enciende `visor_cliente_enabled` para todo el backend e2e; está comentado y justificado, anotarlo como cambio de infraestructura de pruebas.
- MENOR — la comparación lado a lado de los 10 estados del boceto no se ve en el diff; confirmar que quede registrada en `docs/tareas/T-PC5-05/` antes de cerrar.
- Verificado: el diff sigue el plan sin adelantar etapas; documento maestro sin cambios; trazabilidad 2/2 (RF-52, CP-16); HU-13 @PC-5 cubierto por `frontend/e2e/visor-cliente.spec.ts:64-65` (`visorCliente_HU13_CP16`); sin teclas ni dependencias nuevas.

## Caja (`pos:revisor-caja`)

- BLOQUEANTE: ninguno.
- IMPORTANTE — `frontend/src/components/visor/FilaVisor.svelte:11`: hex suelto `border-[#ede6d8]`; ya existe el token `--color-superficie-2` (`frontend/src/app.css:33`). Arreglo: `border-superficie-2`.
- IMPORTANTE — `frontend/src/stores/visor.svelte.ts:195-197`: con `cobro_visor` Aprobado muestra «¡Gracias!» + «Pagaste $<monto QR>» aunque el QR sea solo una parte de un pago mixto (venta todavía sin cerrar), tapando ticket y total 5 s. El plan (`02-plan.md:48`) lo define así sin contemplar el mixto. Arreglo: «¡Gracias!» solo si el monto aprobado cubre el total (`montoCentavos >= ticket.totalCentavos`); si no, dejar el ticket. O anotarlo como deliberado en `ESTADO.md`.
- MENOR — `frontend/src/views/VisorCliente.svelte:41-90`: muchos valores arbitrarios en `em` (`text-[6em]`, `rounded-[12px]`, `w-[34em]`); la escala por ancho está justificada en `diseno.md:18`, anotarlo como deliberado y usar tokens `rounded-*` si existen.
- MENOR — `frontend/src/stores/visor.svelte.ts:164-167`: si el GET falla al reconectar queda el ticket anterior sin reintento; opcional reintentar una vez a los 2 s.
- Verificado: el visor no registra teclas (RNF-16 intacto, la caja no se monta en esa ruta); sin botones ni sonidos (solo lectura); no expone costos ni líneas internas; «Sin conexión» a los 5 s y GET al volver sin pisar un WS más nuevo (`versionWS`); `404 visor_apagado` manejado; textos en rioplatense; íconos con `aria-hidden` y texto que acompaña.

## Pruebas (`pos:revisor-pruebas`)

Mutaciones (en copias en `$TMPDIR`, borradas con `scripts/agentes/borrar-tmp.sh`):

1. `backend/internal/pos/servicio/visor.go:73` `CantidadMilesimas <= 0` → `< 0`: **VIVA** (`TestVisor_AjustesSumadosSinLineasInternas` sigue en verde).
2. `visor.go:81` recargo sumado a descuento: muerta.
3. `frontend/src/stores/visor.svelte.ts:45` sin la guarda `antes === versionWS`: muerta.
4. (extra) `visor.svelte.ts:58` `quitarGracias()` incondicional en `aplicarTicket`: muerta.

- BLOQUEANTE: ninguno.
- IMPORTANTE — `backend/internal/pos/servicio/visor_test.go` (~120-150): la mutación 1 sobrevive; el filtro de líneas suprimidas no tiene prueba directa. Arreglo: afirmar `len(Items)` exacto y la ausencia del ítem suprimido (Fideos) con una línea que llegue con cantidad 0 a `VistaVisor`; si `SuprimirItem` ya la quita antes, el chequeo sobra o hay que armar el caso desde la base.
- MENOR — `visor_test.go`: faltan recargo sin descuento y descuento que lleve el total a 0; la invariante Σ filas + descuento + recargo = total se comprueba con un solo escenario.
- MENOR — `visor_test.go`: el total esperado se arma con la fórmula `totalQR + 1_000_000 - 50_000 + 30_000`; mejor un literal.
- MENOR — `frontend/src/lib/visor.test.ts`: `capacidadFilas` sin borde exacto ni `basePx` inválido; `textoDescuento` solo con negativo; `detalleFila` sin fracción con importe 0.
- Verificado: RF-52, CP-16 y HU-13 citados en las cuatro suites; reloj falso en Vitest; sin `Sleep` ni `time.Now` en Go.

## Dinero (`pos:revisor-dinero`)

- BLOQUEANTE: ninguno.
- IMPORTANTE: ninguno.
- MENOR — `frontend/src/lib/visor.ts:94-108`: un pesable de kilos enteros (2,000 kg) se ve como unidades («2», «$12.000 c/u») y cuenta 2 artículos; el importe es correcto. Ya es decisión aprobada del Dueño («1,000 kg justo se ve como unidad», `FRONTEND-PENDIENTE.md`); si se quiere cambiar, `VisorItem` (`visor.go:21`) sumaría `pesable bool`.
- MENOR — `frontend/src/lib/visor.ts:48-50`: `entero` convierte un importe malformado en 0 sin avisar; comentar o descartar el mensaje.
- MENOR — `backend/internal/pos/servicio/visor.go:79-83`: descuento/recargo sumados sin control de desborde propio (solo con ajustes absurdos; `RecalcularTotales` ya controla la suma neta).
- Verificado: todo `Centavos`/`Milesimas` int64, sin float ni redondeo propio; el visor usa los mismos criterios que `RecalcularTotales` (`dominio/ticket.go:715`), así que Σ filas + descuento + recargo = total; formato con `formatearPantalla` (BigInt).

## Comparación con el diseño (`pos:disenador`)

Ver `comparacion.md`. B1 (interlineado: la raíz heredaba `line-height: 1.5`) → corregido con `leading-[normal]`; M1 → corregido; M2 (✓ más fino) y M3 (Inter frente a Adwaita en el dibujo) quedan como menores.

## Resolución (ronda 1, commit fb79af40)

- IMPORTANTE caja 1 (hex suelto en `FilaVisor.svelte`) → **corregido**: `border-superficie-2`.
- IMPORTANTE caja 2 («¡Gracias!» con un QR que paga solo una parte) → **corregido**: `stores/visor.svelte.ts` muestra «¡Gracias!» solo si el monto aprobado cubre el total o el ticket ya quedó vacío; si no, solo se quita el aviso del QR. Prueba nueva en `visor.svelte.test.ts` («Aprobado por una parte…»).
- IMPORTANTE pruebas 3 (mutación `<= 0` → `< 0` sobrevive en `visor.go:73`) → **sin cambio, con motivo**: `TicketEnCurso` lee los ítems con `iv.cantidad_milesimas > 0` (`pos/adaptadores/sqlite/repositorio.go:282`), así que una línea suprimida nunca llega al servicio; la guarda es defensiva y la prueba de integración ya afirma que el ítem suprimido no aparece (`visor_test.go:150`). Por eso la mutación es equivalente.
- MENORES: el flag encendido en `servidor.sh` queda anotado en `FRONTEND-PENDIENTE.md`; los demás (reintento del GET, bordes de Vitest, literal en Go, `pesable bool`, desborde teórico) quedan como están: no cambian lo que ve el cliente.
- Verificación tras la ronda: `make test-frontend` (Vitest 4103), e2e `visor-cliente.spec.ts` 3/3.

Revisores: alcance, caja, pruebas, dinero
