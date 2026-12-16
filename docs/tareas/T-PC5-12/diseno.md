# Diseño — T-PC5-12 Combos sugeridos y resultado de ofertas

Bocetos en `../pos-rediseno/bocetos/T-PC5-12/project/<Nombre>.dc.html`; PNG en `render/<Nombre>.png` (1366×768); generador `gen/gen.py` (`base_ofertas.py` = copia del de T-PC5-01). **Aprobado por el Dueño el 2026-12-16** con los ajustes de abajo.

## Artboards (16)
| Artboard | Estado |
| :--- | :--- |
| `OfertasCombos` | Ofertas con el botón «Combos sugeridos» en la cabecera |
| `CombosSugeridos` | Lista: aceptable, solapada, costo estimado, ya aceptada y sin margen |
| `CombosVacio`, `CombosCargando`, `CombosError` | Sin sugerencias, cargando, no cargó |
| `CombosBorradorCreado`, `CombosSolapada`, `CombosVencida` | 201 (aviso verde, la fila pasa a «Ver oferta»); 409 `oferta_solapada`; 409 `sugerencia_vencida` (con «Actualizar») |
| `OfertaResultadoParcial` | Venta cruzada vigente: parcial, con avisos y «Solo el producto ofrecido» |
| `OfertaResultadoFinal` | Terminada: «✓ Final», con costo estimado |
| `OfertaResultadoBajoPiso` | Parcial con `conjunto.cumple_piso` falso |
| `OfertaResultadoSinComision`, `OfertaResultadoSinVentas`, `OfertaResultadoError` | `avisos_comision`, sin ventas, 500 |
| `OfertaBorradorSugerida`, `OfertaBorradorSinResultado` | Borrador nacido de la sugerencia: pestaña Simulador y pestaña Resultado (409) |

## Base y patrones
- Base: `Ofertas`, `OfertaConVentas`, `OfertaTerminada`, `OfertaPrecioAlerta` (T-PC5-01) con casillas, «Lista de ofertas» y «Cartel» de T-PC5-03 (`OfertasSeleccion`, `OfertaGuardada`).
- Guía: §2.1 gestión, §3.1 botones 48 y 44 de fila, deshabilitado con el motivo, §3.2 segmentado, §3.4 tabla, §3.8 insignias, §3.9 avisos, §3.10 vacío, cargando y error. Combinación nueva: segmentado de dos pestañas arriba de la tarjeta derecha de la ficha; título de fila en dos renglones.

## Decisiones
1. Entrada: botón secundario «Combos sugeridos» en la cabecera de Ofertas; abre una pantalla propia con «Volver a la lista».
2. Lista como la tabla de Ofertas: Combo, «Tickets · 90 días» («35 de 120 · 29,2 %»), «Máximo seguro», «Propuesto» y el botón. Frecuencia con un decimal.
3. Costo real no lleva marca; el estimado lleva la insignia «Costo estimado» bajo el título Solapada: insignia «Ya está en otra oferta» y «Ver oferta». Ya aceptada: solo «Ver oferta». Sin margen: «$0», «—» y botón apagado «Sin margen».
4. «Crear borrador» no sale de la lista: aviso «Borrador creado.» con «Ver oferta». Los 409 y el 400 van en el aviso rojo con el texto del contrato.
5. Resultado: la tarjeta derecha de la ficha pasa a pestañas «Simulador | Resultado». Vigente y terminada abren en Resultado; el borrador, en Simulador.
6. La línea que resume: «Va dejando $X» (parcial) o «La oferta dejó $X» (final) con `conjunto.neta_centavos`; «! Bajo el piso» en ámbar; insignias «… Parcial» / «✓ Final» y «Costo estimado».
7. Renglones del conjunto: Ventas, Vendido, Costo real o estimado, Ganancia, Margen mínimo (`margen_requerido`), Comisiones. «Avisos aceptados» y «Solo el producto ofrecido» (`oferta.neta`) solo en venta cruzada Borrador: la pestaña Resultado muestra el mensaje del 409. Sin ventas: «Todavía no tuvo ventas.».

## Textos del maestro o del contrato (tal cual)
«Combos sugeridos», «Crear borrador», «Sin margen», «Ver oferta», «Ya está en otra oferta», título «D1 + D2 → C», los 409 de aceptar, «Esa oferta todavía es un borrador: no tiene resultado.», «Algo falló. Probá de nuevo.», aviso de comisión de T-PC5-06.

## Decisiones del Dueño (2026-12-16) — aprobado con ajustes, ya aplicados
1. «✓ Real» pasa a «✓ Final».
2. Costo estimado en la lista: insignia «Costo estimado» (la de Ofertas) bajo el título; la frase de `S.aviso` no se muestra.
3. Tras «Crear borrador» se queda en la lista.
4. El borrador conserva la pestaña «Resultado» con el mensaje del 409.
5. Solapada sin el título de la otra oferta. «Máximo seguro» y «Propuesto» quedan.
6. La cifra grande es la neta del conjunto.
