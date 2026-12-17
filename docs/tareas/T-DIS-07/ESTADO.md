# Estado — T-DIS-07 Estilo «Almacén»: caja

| Campo | Valor |
| :--- | :--- |
| Fase actual | cerrada |
| Próximo paso | Ninguno: cerrada (aprobada por el Dueño, 2026-12-17) |
| Plan aprobado | sí (Dueño, 2026-12-16), con D1–D11 y las diferencias deliberadas |
| Commit base | 74af3394 |
| Etapa | DIS |
| Marcas | ninguna |
| Modo | frontend (cambiado por el Dueño el 2026-12-16 al pedir esta tarea) |
| Riesgo | normal |
| Diseño | aprobado (Dueño, 2026-12-16) — dibujos en ../pos-rediseno/almacen/project/ (Main, CajaVacia, Caja1920, CajaBusqueda, CajaError, CajaSinRed, CajaMas, CajaTeclas, Cobro…) |
| Revisores previstos | revisor-caja, revisor-alcance, revisor-rendimiento, disenador (comparación), verificador |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- 2026-12-16 (Dueño, F4): cantidad del ticket como el dibujo (número siempre: 1, 3, 0,250; sin «×»). Pie «Pagos que no pasaron por la caja» solo con una cuenta que ve cobros. «Oferta» azul por su rubro. Menú Más con Seña/Envase y Factura apagada con ticket vacío: se quedan.
- Diferencias deliberadas: íconos en vez de fotos (D4, hasta T-PC5-04); «Sin conexión con el sistema» en vez de «Sin internet» (necesita backend); Teclas 44 px (mínimo táctil); botones primarios de gestión también en `marca` (regla `.boton-primario` compartida, guía §1); «Cobrar $X» en el cobro (guía §3); ayuda del campo en tinta-3 (G4), «Crear producto» 44 px (E2), ícono de borrar relleno (C4).
- 2026-12-16 (Dueño): la programa esta sesión; las 29 pantallas de PC-4 a PC-6 quedan bloqueadas en la cola con «espera T-DIS-07» y se destraban solas al tildarla. Zona `pantalla-caja` tomada por T-DIS-07.

- 2026-12-16 (Dueño, F4 segunda vuelta): columna Cant. al ancho del dibujo, achicando solo lo que no entra; nota del Fiado «Sin cliente», sin paréntesis, igual que «Sin cuenta».

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-16 | Claude Code | F0 | Inicio; tarea sumada al plan a pedido del Dueño; modo frontend |
| 2026-12-16 | analista-requisitos | F1 | 01-analisis.md: sin preguntas bloqueantes; 10 decisiones con recomendación «como el dibujo»; no hace falta tocar Go |
| 2026-12-16 | arquitecto | F2 | 02-plan.md: 5 tandas, Inter con @fontsource-variable/inter 5.3.2 (48 KB), D1–D11, riesgo normal |
| 2026-12-16 | Dueño | F2 | Plan aprobado así, con D1–D11 |
| 2026-12-16 | dev-frontend | F3 | Tandas 0–4 commiteadas (a7e72823, 156bc6f8, 3bb8111f, 985064a1, tanda 4); e2e completo 479 verde |
| 2026-12-16 | revisores | F4 | caja, alcance, pruebas y comparación: sin bloqueantes; IMPORTANTE: modales sin Inter, tests de «sin rubro» e ícono, capturas a rehacer, anotar primario verde en gestión y «Cobrar $X» |
| 2026-12-16 | Dueño | F4 | Cantidad como el dibujo (número siempre, sin «×»); pie de pagos solo con cuenta que ve cobros; Oferta azul por su rubro; Más con Seña/Envase y Factura apagada con ticket vacío se quedan |
| 2026-12-16 | dev-frontend | F4 | Correcciones de la revisión y decisiones del Dueño; e2e completo 479 verde; capturas t5 |
| 2026-12-16 | verificador / disenador | F5 | test, lint, e2e 479 verde, pesos dentro del tope; segunda comparación: quedan detalles menores (M6, T1, capturas 06c–06f) |
| 2026-12-17 | Claude Code | F5-F6 | Detalles finales y chip «N sin facturar»; make test, lint y e2e verdes; 06-cierre.md escrito |
| 2026-12-17 | Dueño | F7 | Cerrada: tildada y commiteada |
