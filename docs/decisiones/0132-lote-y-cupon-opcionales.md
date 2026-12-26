# 0132 — Lote y cupón opcionales en la tarjeta a mano

- Estado: aceptada (2026-12-26, Dueño: propuesta 0140)
- Tarea: T-NUE-142
- Migración: ninguna
- Requisitos: RF-53, RF-75, RN-12, RN-22, CU-05
- Amplía: el 0024 y el 0130

## Contexto
El Dueño no controla los lotes: la terminal los cierra sola. Pedir lote y cupón en cada cobro era trabajo sin uso.

## Decisión
1. Llave `controlar_lotes` en `features.json`: apagada por defecto, rige al instante, con PIN y auditoría. Si falta en el archivo vale `false`.
2. Los dominios de venta y de cuenta corriente aceptan **los dos datos o ninguno**; uno solo se rechaza. Que sean obligatorios lo exige el servicio, según la llave. Un servicio sin la llave conectada los exige.
3. Si llegan con la llave apagada, se guardan y rige la unicidad de siempre.
4. Apagada, el turno abierto, la previa y el Cierre Z no traen lotes, `GET /api/lotes-tarjeta` responde vacío con `hubo_lotes: false` y Hoy no avisa. Un cierre ya hecho se reimprime igual, con sus lotes.
5. Si se apaga con la pantalla del cierre abierta, lo anotado por lote se ignora y el cierre no se traba.
6. La caja la lee de `GET /api/caja/features` (`controlar_lotes`).

## Consecuencias
- Sin lote ni cupón no se detecta un pago con tarjeta cargado dos veces ni se puede controlar por lote.
- Un turno cerrado con la llave apagada no entra en «Lotes de tarjeta» al prenderla.
