# Análisis — T-NUE-157 Oferta que se apaga sola bajo el costo

## Tarea (del plan, línea 446)
> RN-25 (propuesta 0192, decisión 2): si el costo de un producto sube y una oferta de precio queda por debajo del costo, deja de
> aplicarse sola a las unidades que se carguen desde ese momento y avisa «Sacá el cartel», también en las ofertas que ya existen;
> vuelve cuando el Dueño la corrige. *Acepta:* CP-150.

Marcas: ninguna. Etapa POST, ordenada el 2026-12-31. La lámina citada (`P-Oferta-escalera-bajo-margen`) **no muestra el apagado**:
el dibujo está en `project/P-Ofertas-tipos-nuevos-1920.dc.html` (aviso rojo «Sacá el cartel de Galletitas Oreo 118 g a $1.650.» +
«Subió el costo a $1.700: se apagó sola y la caja cobra el precio normal.» + «Ya lo saqué»; estado de fila «Apagada sola: bajo el costo»).

## En alcance
| ID | Qué pide | Parte de esta tarea |
| :--- | :--- | :--- |
| RN-25 | Bajo el costo: se apaga para unidades nuevas, avisa «Sacá el cartel», vuelve al corregirla. Forzada con PIN bajo el piso no se apaga. Entre costo y piso solo avisa | total, salvo categoría y monto |
| RN-06, RN-17 | Costo de pesables por gramos (por kilo: 1 kg); costo estimado | solo para el control |
| RF-14, RN-18 | La caja aplica ofertas y elige la más conveniente | la apagada no compite |
| RF-16, RF-84, RF-95 | Cartel, aviso de caja, copia del celular | que no ofrezcan una apagada |

RF-14 (tres tipos nuevos) y RN-31 no se programan acá.

### Escenarios de la etapa en curso
- No hay Gherkin `@POST` para esto. Los `@PC-5` «Aviso para sacar el cartel» y «Sin cartel no hay aviso» (ofertas terminadas) no cambian.

### Caso de prueba
- CP-150: oferta de precio a $1.650,00, costo $1.380,00; sube a $1.700,00 → deja de aplicarse sola y avisa «Sacá el cartel».

### Reglas de CLAUDE.md que aplican
- Centavos `int64`; el cálculo vive en el dominio. Migración nueva solo hacia adelante.
- Offline; lo ya cargado no cambia de precio; venta confirmada intocable. Aviso y «Ya lo saqué» con mouse; `docs/sistema/` y CHANGELOG.

## Hoy en el código (qué cambia)
- `ofertas/servicio/ofertas.go` `Alertas`: deriva al leer «bajo el piso» (CP-60); «no desactiva nada». Cambia solo para bajo costo.
- `ofertas/servicio/caja.go` `VigentesParaCaja` / `ParaCaja`: vigencia = estado, fechas y día; **no mira costo** (`ParaCaja` calcula `Vigente` aparte).
- `ofertas/dominio/piso.go` `Evaluar`: conjunto mínimo; en grupo, `ComoUno` toma **el costo de un solo producto**.
- `pos/dominio/ofertas*.go`: la oferta de precio pone el precio en la línea; combo/cantidad son `AJUSTE`; la cruzada terminada usa `soloConservados`.
- `ofertas/dominio/cartel_colgado.go`: «Sacá el cartel» hoy solo para terminadas con cartel impreso.
- `ofertas/adaptadores/http/copia.go` (`ParaCopia`): el celular recibe toda ACTIVA no vencida.
- `catalogo` no cambia de reglas: es el origen del cambio de costo (compras, edición, aumentos).

## Fuera de alcance
- Escalera (T-NUE-158), categoría (T-NUE-159), descuento por monto y devolución recalculada (T-NUE-160), sorteo (T-NUE-161).
- `OFERTA_PRODUCTO_ACEPTADO`, comisiones y productos que salen solos (RN-31) → T-NUE-159/160.

## Dependencias
- Usa: ofertas y piso (T-PC5-01), grupos (RF-93), aviso de cartel (propuesta 0134), copia del celular. Todo está hecho.
- Deja preparado: estado «apagada sola» y aviso que reutiliza T-NUE-158 (depende de esta).

## Huecos (decididos por delegación; recomendación = la que se toma)
| # | Pregunta | Opciones | Recomendación | ¿Propuesta? |
| :--- | :--- | :--- | :--- | :--- |
| 1 | ¿Solo tipo «Precio» (plan, propuesta) o todas las de precio fijo? | a) solo PRECIO b) PRECIO, CANTIDAD, COMBO y CRUZADA | b: RN-25 dice «una oferta vigente» | no |
| 2 | ¿Vuelve sola si el costo baja? | a) sí b) queda apagada hasta que el Dueño la guarde | b (texto de RN-25); hay que persistir el apagado | sí: 7.2 (columna) |
| 3 | «La corrige» en una oferta con ventas (solo deja título y «hasta») | a) terminarla y repetirla b) además, «Guardar» la reactiva si ya no está bajo costo | b: cualquier guardado del Dueño que no quede bajo costo (o forzado con PIN) la prende; si sigue bajo costo pide PIN | no |
| 4 | «Forzada con PIN» bajo el piso pero sobre el costo, y después el costo la pasa | a) no se apaga (letra de RN-25) b) se apaga (solo exime la liquidación) | a, por fidelidad al maestro; b pierde menos plata: proponerla | sí, si se quiere b |
| 5 | ¿Cómo saber cuáles de las viejas se forzaron? | a) auditoría `OFERTA_BAJO_PISO` b) suponer ninguna | a; desde ahora, marca guardada en la oferta | no |
| 6 | Grupo con costos distintos | a) alcanza con uno bajo costo y se apaga toda b) sale solo ese producto | a (un grupo, un cartel); no usar el costo de `ComoUno` | no |
| 7 | Costo estimado (sin costo real) | a) apaga b) solo avisa | b: no hay costo cargado que «suba» | no |
| 8 | ¿Igual al costo apaga? ¿Cuenta comisión? | a) solo `precio < costo`, sin comisión b) otra cosa | a | no |
| 9 | Queda bajo costo porque bajó el precio normal (cruzada) o por un guardado anterior | a) apaga por cualquier causa b) solo si subió el costo | a | no |
| 10 | Aviso sin cartel impreso | a) aparece igual b) solo con cartel | a (CP-150); en Ofertas y en Hoy, solo Dueño | no |
| 11 | Qué hace «Ya lo saqué» | a) cierra el aviso, sigue apagada b) además termina la oferta | a; el estado de la fila queda | no |
| 12 | Celular sin sistema, carteles, publicar, aviso de caja | a) excluir la apagada de todo b) solo de la caja | a; una copia vieja del celular la sigue aplicando (aceptado) | no |
| 13 | ¿Auditoría del apagado? | a) sin acción nueva en RN-21 b) agregarla | a (RN-21 no la pide) | no |
| 14 | Varios avisos de apagadas | a) uno por oferta b) agrupado | a, como el de cartel; texto del motivo: «Subió el costo a $X» | no |

## Riesgos
- Ticket abierto o en espera: sumar unidades a una línea que ya tiene precio de oferta no debe extender la oferta (línea aparte a precio normal). Probar `+`, cantidad, escaneo repetido, retomar y deshacer.
- Combo/cantidad: un juego ya armado se conserva; uno incompleto al apagarse no se completa. `deseadoCantidadCombo` no usa `soloConservados`.
- El apagado debe valer desde el cambio de costo aunque nadie abra la pantalla, y también para las ofertas que ya estaban al actualizar.
- Si el costo sube y vuelve a bajar antes de la primera lectura, un apagado calculado «al leer» se pierde.
- El cartel del local puede seguir puesto: el cliente ve un precio que la caja no cobra (por eso el aviso).
