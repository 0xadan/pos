# Propuesta 0107 — Impuestos de las compras: sacar un IVA y un impuesto «a mano»

- Estado: aprobada por delegación (2026-12-23); pendiente de aplicar al maestro
- Detectada en: T-NUE-70 (lámina H-Fiado-precios-y-stock del lienzo «POS desde cero»)
- Sección del documento maestro: RF-92

## Motivo
La lámina dibuja «Quitar» en los renglones de IVA y un renglón «Impuestos internos · a mano», sin alícuota.

## Texto actual
> … el operador elige «Falta sumar impuestos» (IVA 21 %, 10,5 % o sin IVA, más un porcentaje de otros impuestos) o «Ya es el precio final».

## Texto propuesto
> … el operador elige «Falta sumar impuestos» (IVA 21 %, 10,5 % o sin IVA, más un porcentaje de otros impuestos) o «Ya es el precio final». En Configuración el Dueño puede sacar de la lista el IVA que no usa (y reponerlo) y anotar un impuesto sin alícuota («a mano»), que no suma nada solo: su importe lo pone el operador en el costo.

## Impacto
- Requisitos / CP: RF-92, RN-21 (el cambio pide PIN y se audita como hasta ahora). CP-75 no cambia.
- Tareas del plan: T-NUE-70.
- Código ya hecho: el costo de los productos no cambia. Los que tenían tildado un renglón sacado conservan su costo y pierden el desglose, como al dar de baja cualquier impuesto.

## Alternativas
- Que el IVA siga fijo (como hasta ahora) y la pantalla no ofrezca «Quitar».
- Que «a mano» pida el importe en cada compra: es una función nueva en la carga de compras; no se hizo.
