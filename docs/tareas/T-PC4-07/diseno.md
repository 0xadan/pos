# Diseño — T-PC4-07 Antigüedad del fiado y saldo vencido

Bocetos en `../pos-rediseno/bocetos/T-PC4-07/project/<Nombre>.dc.html`; PNG en `../pos-rediseno/bocetos/T-PC4-07/render/<Nombre>.png` (1366×768; `Deudores1920` en 1920×1080). Generador: `gen/gen.py`. Render: `make lienzo FRONTEND=/home/arod/Projects/pos/frontend LIENZO=../pos-rediseno/bocetos/T-PC4-07 PANTALLAS="Deudores Deudores1920 DeudoresFiltro DeudoresVacia DeudoresVaciaFiltro DeudoresError ClienteVencido CajaClienteVencido ClienteEditarPlazo ClienteEditarPlazoError ConfigOpcionesPlazo"`. **Aprobado por el Dueño el 2026-12-15** con el cambio de abajo, ya aplicado.

| Artboard | Estado | Base | Guía |
| :--- | :--- | :--- | :--- |
| `Deudores`, `Deudores1920` | «Con deuda»: 6 deudores, la deuda más vieja primero; uno sin teléfono | `Clientes` (lienzo) + `ClientesDeudores` (T-DIS-06) | 2.1, 3.2, 3.4, 3.8 |
| `DeudoresFiltro` | «Más de 30 días» + «Mayor saldo primero» | ídem | 3.2 |
| `DeudoresVacia`, `DeudoresVaciaFiltro` | Nadie debe / nadie debe hace más de 60 días | ídem + `CajaVacia` | 3.10 |
| `DeudoresError` | No cargó la lista | ídem + `UsuariosError` | 3.9, 3.10 |
| `ClienteVencido` | Modal de `W` con un cliente con saldo vencido | `Cliente` (lienzo) | 2.3, 3.8 |
| `CajaClienteVencido` | Caja con ese cliente ya asignado | `Main` (base de T-PC4-02) + banda de cliente de la app | 2.2, 3.8 |
| `ClienteEditarPlazo`, `ClienteEditarPlazoError` | «Plazo de pago (días)» vacío / fuera de rango | `ClienteEditar` (T-DIS-06) | 2.3, 3.5 |
| `ConfigOpcionesPlazo` | Opciones con el plazo general (30) | `ConfigOpciones` (T-DIS-06) + menú de `BackupConectada` | 2.1, §9 |

## Decisiones
1. **Tabla de deudores:** Cliente (nombre + teléfono) · Saldo (700) · 0–30 días · 31–60 días · Más de 60 · Vencido · botón. Los tramos suman el saldo; un tramo en cero es «—».
2. **Marca «Vencido»:** la columna se llama «Vencido» y la celda es la insignia ámbar «! $3.000» (la palabra no se repite en cada fila). Ámbar y no rojo: no bloquea; el rojo queda para «pasó el límite».
3. **Salen de esta tabla** «Antigüedad» (días), «Último movimiento», el botón «Ver movimientos» (la fila abre la cuenta, como en «Todos») y «pasó el límite»: no entraban con los tramos.
4. **Filtro y orden** en una segunda fila, solo en «Con deuda»: a la izquierda «Más de 30 días» y «Más de 60 días» (se prenden y apagan; `min_dias` 31 y 61); a la derecha «Más vieja primero» (por defecto, `orden=antiguedad`) y «Mayor saldo primero». Reemplazan al chip «Solo 7 días o más».
5. **WhatsApp:** «Enviar WhatsApp»; sin teléfono, botón apagado «Sin teléfono» (como hoy). Solo abre el chat.
6. **Sin paginar:** la tabla se desplaza adentro, como el resto de gestión. En 1920 es la misma pantalla ×1,25.
7. **Error:** aviso rojo con «Reintentar» en el lugar de la tabla; tarjetas con «—».
8. **Aviso en la caja:** insignia «! Tiene $3.000 vencidos», texto de HU-07 (maestro, línea 666), en la banda del cliente, arriba del ticket, al lado de «Debe $6.000». Queda a la vista hasta cobrar, no se cierra, no suena y no ocupa el lugar de los otros avisos. La misma insignia va en la fila del modal de `W`.
9. **Banda del cliente:** el lienzo no la tiene; se dibujó la que ya usa la app, con «Debe $6.000» como insignia en vez del recuadro «Deuda en cuenta corriente: $… (límite $…)».
10. **Ficha:** «Plazo de pago (días)» como quinto campo; vacío muestra «30 (general)» (el plazo general vigente). En «Nuevo cliente» va igual, como sexto campo. El error va bajo el campo, con el texto del backend.
11. **Opciones:** campo «Plazo de pago del fiado (días)» en una tercera fila; sin aviso de reinicio (se aplica al instante).
12. Combinaciones nuevas: segunda fila de chips en gestión; banda de cliente con insignias.

## Decisiones del Dueño (2026-12-15)
1. La insignia dice «! Tiene $3.000 vencidos» (caja y modal de `W`), como el escenario de HU-07.
2. Salen de la lista los días, el último movimiento y «Ver movimientos»: la fila abre la cuenta.
3. Filtros de 30 y 60 días, sin «7 días o más».
4. Sin tarjeta de total vencido.
5. El texto del WhatsApp lo arma la pantalla con `vencido_centavos` («… tiene $X vencidos», `frontend/src/lib/whatsapp.ts`, 02-plan.md), fijado por CP-63.
6. El aviso de la caja va en la banda del cliente.
7. La cuenta del cliente (`ClienteFicha`) no muestra tramos.
8. Sin paginar, con desplazamiento (R2 de PC-4 sigue en ideas).
